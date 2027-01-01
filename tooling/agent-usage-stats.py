#!/usr/bin/env python3
"""Collect and aggregate FamilyUp skills/rules/workflows hit statistics.

Supported agent clients:
  - codex:       ~/.codex/sessions/**/*.jsonl
  - antigravity: ~/.gemini/antigravity{,-cli,-ide}/brain/*/.system_generated/logs/transcript.jsonl
  - opencode:    ~/.local/share/opencode/opencode.db (read-only SQLite)

Multi-host design:
  - Each host writes desensitized metadata only into its own isolated directory:
      <out-dir>/<host-id>/events.jsonl
      <out-dir>/<host-id>/sessions.jsonl
      <out-dir>/<host-id>/report.md
  - `report` subcommand can summarize a single host or merge multiple <host-id>/ folders.
  - Zero prompt text, zero code snippets, and zero secrets are stored in outputs.
  - When sharing across hosts, prefer passing an anonymous alias via `--host`
    or `AGENT_STATS_HOST` instead of raw machine hostnames.
"""

from __future__ import annotations

import argparse
import glob
import hashlib
import json
import os
import re
import socket
import sqlite3
import sys
import urllib.parse
from collections import Counter, defaultdict
from dataclasses import dataclass, field
from datetime import datetime, timezone
from pathlib import Path
from typing import Iterable

CLIENTS = ("codex", "antigravity", "opencode")

# Tool name classifications per client
ANTIGRAVITY_READ_TOOLS = frozenset(
    {"read_file", "view_file", "view_file_outline", "view_code_item"}
)
ANTIGRAVITY_SHELL_TOOLS = frozenset({"run_command", "bash", "shell"})
ANTIGRAVITY_SUBAGENT_TOOLS = frozenset({"invoke_subagent"})

CODEX_READ_TOOLS = frozenset({"read_file", "view_file", "open_file"})
CODEX_SHELL_TOOLS = frozenset(
    {"exec", "exec_command", "shell_command", "shell", "bash", "container.exec"}
)
CODEX_SUBAGENT_TOOLS = frozenset({"spawn_agent"})

OPENCODE_READ_TOOLS = frozenset({"read", "view", "read_file"})
OPENCODE_SHELL_TOOLS = frozenset({"bash", "shell", "exec"})
OPENCODE_SUBAGENT_TOOLS = frozenset({"task", "subagent"})

# Matches explicit file references to .agents/{skills,rules,workflows}/...
ASSET_PATH_RE = re.compile(
    r"\.agents/(?P<kind>skills|rules|workflows)/(?P<rest>[A-Za-z0-9._/\-]+)"
)

# Shell command separators for segment-level read vs. non-read filtering
SHELL_SEGMENT_SPLIT_RE = re.compile(r"(?:&&|\|\||[;|\n])+")

# Leading command verbs that do NOT read file contents
NON_READ_SHELL_VERBS = frozenset(
    {"ls", "tree", "find", "rm", "mv", "cp", "mkdir", "touch", "chmod", "chown", "echo", "printf"}
)
NON_READ_GIT_SUBCOMMANDS = frozenset(
    {"add", "rm", "mv", "status", "diff", "checkout", "restore", "reset", "commit", "log", "ls-files"}
)

# Injected harness blocks in Codex user messages that should not count as mentions
CODEX_INJECTED_BLOCK_RE = re.compile(
    r"<(?:INSTRUCTIONS|environment_context|skills|user_instructions|system_instruction)\b[^>]*>.*?"
    r"</(?:INSTRUCTIONS|environment_context|skills|user_instructions|system_instruction)>",
    re.DOTALL | re.IGNORECASE,
)


@dataclass
class RepoCatalog:
    repo_root: Path
    repo_name: str
    skills: set[str] = field(default_factory=set)
    rules: set[str] = field(default_factory=set)
    workflows: set[str] = field(default_factory=set)

    def is_empty(self) -> bool:
        return not (self.skills or self.rules or self.workflows)


@dataclass
class MentionMatcher:
    pattern: re.Pattern[str] | None
    lookup: dict[str, tuple[str, str]]

    def find_all(self, text: str) -> set[tuple[str, str]]:
        if not text or self.pattern is None:
            return set()
        hits: set[tuple[str, str]] = set()
        for match in self.pattern.finditer(text):
            token = match.group(1)
            key = token[:-3] if token.endswith(".md") else token
            asset = self.lookup.get(key)
            if asset is not None:
                hits.add(asset)
        return hits


@dataclass
class SessionRecord:
    host_id: str
    client: str
    session_id: str
    ts: str
    is_subagent: bool = False
    used_subagent: bool = False
    read_assets: set[tuple[str, str]] = field(default_factory=set)
    mentioned_assets: set[tuple[str, str]] = field(default_factory=set)

    def to_session_dict(self) -> dict:
        return {
            "ts": self.ts,
            "host_id": self.host_id,
            "client": self.client,
            "session_id": self.session_id,
            "is_subagent": self.is_subagent,
            "used_subagent": self.used_subagent,
            "read_assets": sorted(f"{t}:{n}" for t, n in self.read_assets),
            "mentioned_assets": sorted(
                f"{t}:{n}" for t, n in (self.mentioned_assets - self.read_assets)
            ),
        }

    def to_events(self) -> list[dict]:
        events: list[dict] = []
        for asset_type, asset_name in sorted(self.read_assets):
            events.append(
                {
                    "ts": self.ts,
                    "host_id": self.host_id,
                    "client": self.client,
                    "session_id": self.session_id,
                    "asset_type": asset_type,
                    "asset_name": asset_name,
                    "hit_kind": "read",
                    "is_subagent": self.is_subagent,
                }
            )
        for asset_type, asset_name in sorted(self.mentioned_assets - self.read_assets):
            events.append(
                {
                    "ts": self.ts,
                    "host_id": self.host_id,
                    "client": self.client,
                    "session_id": self.session_id,
                    "asset_type": asset_type,
                    "asset_name": asset_name,
                    "hit_kind": "mention",
                    "is_subagent": self.is_subagent,
                }
            )
        return events


def sanitize_host_id(raw: str) -> str:
    cleaned = re.sub(r"[^A-Za-z0-9._-]+", "-", raw.strip()).strip(".-")
    if not cleaned or cleaned in (".", "..") or "/" in cleaned or "\\" in cleaned:
        return "unknown-host"
    return cleaned


def default_host_id() -> str:
    env_host = os.environ.get("AGENT_STATS_HOST")
    if env_host:
        return sanitize_host_id(env_host)
    return sanitize_host_id(socket.gethostname())


def hash_session_id(client: str, raw_id: str) -> str:
    return hashlib.sha256(f"{client}:{raw_id}".encode("utf-8")).hexdigest()[:16]


def iso_from_epoch_ms(ms: int | float | None) -> str:
    if not ms:
        return ""
    val = float(ms)
    if val > 1e12:
        val /= 1000.0
    return datetime.fromtimestamp(val, tz=timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def parse_iso_datetime(raw: str | None) -> datetime | None:
    if not raw or not isinstance(raw, str):
        return None
    s = raw.strip()
    if not s:
        return None
    if re.fullmatch(r"\d{4}-\d{2}-\d{2}", s):
        s = f"{s}T00:00:00+00:00"
    elif s.endswith(("Z", "z")):
        s = s[:-1] + "+00:00"
    try:
        dt = datetime.fromisoformat(s)
    except ValueError:
        return None
    if dt.tzinfo is None:
        return dt.replace(tzinfo=timezone.utc)
    return dt.astimezone(timezone.utc)


def parse_since(since: str | None) -> datetime | None:
    if not since:
        return None
    dt = parse_iso_datetime(since)
    if dt is None:
        raise ValueError(
            f"Invalid --since value: {since!r} (expected YYYY-MM-DD or ISO-8601 timestamp)"
        )
    return dt


def passes_since_filter(ts_str: str, since_dt: datetime | None) -> bool:
    if since_dt is None:
        return True
    session_dt = parse_iso_datetime(ts_str)
    if session_dt is None:
        return False
    return session_dt >= since_dt


def discover_catalog(repo_root: Path) -> RepoCatalog:
    resolved = repo_root.resolve()
    catalog = RepoCatalog(repo_root=resolved, repo_name=resolved.name)
    agents_dir = catalog.repo_root / ".agents"

    skills_dir = agents_dir / "skills"
    if skills_dir.is_dir():
        for entry in skills_dir.iterdir():
            if entry.is_dir() and (entry / "SKILL.md").is_file():
                catalog.skills.add(entry.name)

    rules_dir = agents_dir / "rules"
    if rules_dir.is_dir():
        for entry in rules_dir.glob("*.md"):
            catalog.rules.add(entry.stem)

    workflows_dir = agents_dir / "workflows"
    if workflows_dir.is_dir():
        for entry in workflows_dir.glob("*.md"):
            catalog.workflows.add(entry.stem)

    return catalog


def build_mention_matcher(catalog: RepoCatalog) -> MentionMatcher:
    lookup: dict[str, tuple[str, str]] = {}
    tokens: list[str] = []

    for name in sorted(catalog.skills):
        lookup[name] = ("skill", name)
        tokens.append(re.escape(name))
    for name in sorted(catalog.rules):
        lookup.setdefault(name, ("rule", name))
        tokens.append(rf"{re.escape(name)}(?:\.md)?")
    for name in sorted(catalog.workflows):
        lookup.setdefault(name, ("workflow", name))
        tokens.append(rf"{re.escape(name)}(?:\.md)?")

    if not tokens:
        return MentionMatcher(pattern=None, lookup=lookup)

    # Sort longest first so overlapping prefixes match greedily
    tokens.sort(key=len, reverse=True)
    combined = re.compile(
        rf"(?<![A-Za-z0-9_-])({'|'.join(tokens)})(?![A-Za-z0-9_-])"
    )
    return MentionMatcher(pattern=combined, lookup=lookup)


def extract_assets_from_path_text(text: str, catalog: RepoCatalog) -> set[tuple[str, str]]:
    """Extract whitelisted (asset_type, asset_name) from file path text."""
    if not text or ".agents/" not in text:
        return set()

    hits: set[tuple[str, str]] = set()
    for match in ASSET_PATH_RE.finditer(text):
        kind = match.group("kind")
        rest = (match.group("rest") or "").strip("/")
        if not rest:
            continue
        if kind == "skills":
            skill_name = rest.split("/", 1)[0]
            if skill_name in catalog.skills:
                hits.add(("skill", skill_name))
        elif kind == "rules":
            rule_file = rest.split("/", 1)[0]
            rule_name = rule_file[:-3] if rule_file.endswith(".md") else rule_file
            if rule_name in catalog.rules:
                hits.add(("rule", rule_name))
        elif kind == "workflows":
            wf_file = rest.split("/", 1)[0]
            wf_name = wf_file[:-3] if wf_file.endswith(".md") else wf_file
            if wf_name in catalog.workflows:
                hits.add(("workflow", wf_name))
    return hits


def _is_non_read_shell_segment(segment: str) -> bool:
    s = segment.strip()
    if not s:
        return True
    # Strip common JS/wrapper prefixes like cmd:"...", ["..."], etc.
    s = re.sub(r'^(?:cmd|command)\s*:\s*', "", s)
    s = s.lstrip("\"'([{\t ")
    # Strip leading KEY=VAL env assignments
    while True:
        m = re.match(r"^[A-Za-z_][A-Za-z0-9_]*=\S+\s+(.*)$", s)
        if not m:
            break
        s = m.group(1).lstrip()

    parts = s.split()
    if not parts:
        return True
    verb = os.path.basename(parts[0].strip("\"'"))
    if verb in NON_READ_SHELL_VERBS:
        return True
    if verb == "git" and len(parts) >= 2:
        subcmd = parts[1].strip("\"'")
        if subcmd in NON_READ_GIT_SUBCOMMANDS:
            return True
    return False


def extract_assets_from_shell_command(cmd_text: str, catalog: RepoCatalog) -> set[tuple[str, str]]:
    """Extract assets from shell commands while filtering non-read verbs (ls/find/git add/rm/etc.)."""
    if not cmd_text or ".agents/" not in cmd_text:
        return set()

    # For Codex JS-wrapped Promise.allSettled(["cmd1", "cmd2"]) style strings, split quoted entries too
    chunks: list[str] = []
    for seg in SHELL_SEGMENT_SPLIT_RE.split(cmd_text):
        for sub in re.split(r'",\s*"|\', \s*\'', seg):
            chunks.append(sub)

    hits: set[tuple[str, str]] = set()
    for seg in chunks:
        if ".agents/" not in seg:
            continue
        if _is_non_read_shell_segment(seg):
            continue
        hits |= extract_assets_from_path_text(seg, catalog)
    return hits


_GIT_WORKTREE_MATCH_CACHE: dict[tuple[str, str], bool] = {}
_MULTICA_WORKTREE_SEG_RE = re.compile(r"(/(?:[^/\s\"']*/)*\.worktrees/\.repos/[0-9a-fA-F-]+(?:/[^/\s\"']+)*)")


def _git_dir_belongs_to_repo(candidate: Path, catalog: RepoCatalog) -> bool:
    """Resolve git worktree .git pointer or origin remote to support MultiCA UUID worktrees."""
    cache_key = (str(candidate), str(catalog.repo_root))
    if cache_key in _GIT_WORKTREE_MATCH_CACHE:
        return _GIT_WORKTREE_MATCH_CACHE[cache_key]

    matched = False
    cur = candidate
    # Walk up at most 6 levels to locate a .git file or directory
    for _ in range(7):
        dot_git = cur / ".git"
        if dot_git.exists():
            try:
                if dot_git.is_file():
                    raw = dot_git.read_text(encoding="utf-8", errors="ignore")
                    m = re.search(r"gitdir:\s*(.+)", raw)
                    if m:
                        gitdir = Path(m.group(1).strip())
                        if not gitdir.is_absolute():
                            gitdir = (cur / gitdir).resolve()
                        commondir_file = gitdir / "commondir"
                        if commondir_file.is_file():
                            common = (gitdir / commondir_file.read_text(encoding="utf-8").strip()).resolve()
                            if common.parent == catalog.repo_root or common.parent.name == catalog.repo_name:
                                matched = True
                                break
                        cfg = gitdir / "config"
                        if not cfg.is_file() and commondir_file.is_file():
                            cfg = (gitdir / commondir_file.read_text(encoding="utf-8").strip()).resolve() / "config"
                        if cfg.is_file():
                            cfg_text = cfg.read_text(encoding="utf-8", errors="ignore")
                            if re.search(rf"[:/]{re.escape(catalog.repo_name)}(?:\.git)?\s*$", cfg_text, re.M):
                                matched = True
                                break
                elif dot_git.is_dir():
                    cfg = dot_git / "config"
                    if cfg.is_file():
                        cfg_text = cfg.read_text(encoding="utf-8", errors="ignore")
                        if re.search(rf"[:/]{re.escape(catalog.repo_name)}(?:\.git)?\s*$", cfg_text, re.M):
                            matched = True
                            break
            except OSError:
                pass
            break
        if cur.parent == cur:
            break
        cur = cur.parent

    _GIT_WORKTREE_MATCH_CACHE[cache_key] = matched
    return matched


def path_matches_repo(path_str: str | None, catalog: RepoCatalog) -> bool:
    if not path_str:
        return False
    norm = os.path.normpath(path_str)
    repo_str = str(catalog.repo_root)
    if norm == repo_str or norm.startswith(repo_str + os.sep):
        return True
    # Allow matching a clone/worktree on the same host whose terminal directory is repo_name,
    # without matching unrelated repos under a parent directory/user named repo_name.
    if Path(norm).name == catalog.repo_name:
        return True
    # Support MultiCA UUID worktrees (e.g. .worktrees/.repos/<uuid>/...) via git commondir / remote
    p = Path(norm)
    if p.exists():
        return _git_dir_belongs_to_repo(p if p.is_dir() else p.parent, catalog)
    return False


def unquote_if_json_str(value: object) -> str:
    if not isinstance(value, str):
        return str(value) if value is not None else ""
    s = value.strip()
    if len(s) >= 2 and s[0] == '"' and s[-1] == '"':
        try:
            decoded = json.loads(s)
            if isinstance(decoded, str):
                return decoded
        except Exception:
            pass
    return s


# ---------------------------------------------------------------------------
# Client 1: Antigravity
# ---------------------------------------------------------------------------


def default_antigravity_dirs() -> list[Path]:
    candidates = [
        Path.home() / ".gemini" / "antigravity-cli" / "brain",
        Path.home() / ".gemini" / "antigravity" / "brain",
        Path.home() / ".gemini" / "antigravity-ide" / "brain",
    ]
    return [p for p in candidates if p.is_dir()]


def _nearest_existing_dir(path: Path) -> Path | None:
    cur = path
    for _ in range(8):
        if cur.exists():
            return cur if cur.is_dir() else cur.parent
        if cur.parent == cur:
            break
        cur = cur.parent
    return None


def _text_references_repo(text: str, catalog: RepoCatalog) -> bool:
    if not text:
        return False
    repo_str = str(catalog.repo_root)
    if repo_str in text:
        return True
    # Match /<repo_name>/ only when not preceded by /home or /Users as a username segment
    if re.search(rf"(?<!/home)(?<!/Users)/{re.escape(catalog.repo_name)}(?:/|\b)", text):
        return True
    # Match MultiCA UUID worktree paths whose git metadata points to this repo
    for m in _MULTICA_WORKTREE_SEG_RE.finditer(text):
        existing = _nearest_existing_dir(Path(m.group(1)))
        if existing is not None and _git_dir_belongs_to_repo(existing, catalog):
            return True
    return False


def collect_antigravity(
    catalog: RepoCatalog,
    mention_matcher: MentionMatcher,
    host_id: str,
    brain_dirs: list[Path],
    since_dt: datetime | None,
) -> list[SessionRecord]:
    records: list[SessionRecord] = []
    seen_real_files: set[Path] = set()

    for brain_dir in brain_dirs:
        if not brain_dir.is_dir():
            continue
        pattern = str(brain_dir / "*" / ".system_generated" / "logs" / "transcript.jsonl")
        for transcript_path_str in sorted(glob.glob(pattern)):
            transcript_path = Path(transcript_path_str)
            real_path = transcript_path.resolve()
            if real_path in seen_real_files:
                continue
            seen_real_files.add(real_path)

            conv_id = transcript_path.parents[2].name
            belongs_to_repo = False
            first_ts = ""
            first_user_seen = False
            is_subagent = False
            read_assets: set[tuple[str, str]] = set()
            mentioned_assets: set[tuple[str, str]] = set()
            used_subagent = False

            try:
                fh = transcript_path.open("r", encoding="utf-8", errors="replace")
            except OSError:
                continue

            with fh:
                for line in fh:
                    line = line.strip()
                    if not line:
                        continue
                    try:
                        obj = json.loads(line)
                    except json.JSONDecodeError:
                        continue
                    if not isinstance(obj, dict):
                        continue

                    ts = obj.get("created_at") or ""
                    if isinstance(ts, str) and ts and not first_ts:
                        first_ts = ts

                    step_type = obj.get("type")
                    content = obj.get("content")
                    if isinstance(content, str):
                        if not belongs_to_repo and _text_references_repo(content, catalog):
                            belongs_to_repo = True
                        if step_type == "USER_INPUT" and not first_user_seen:
                            first_user_seen = True
                            if (
                                "Base Worker Contract" in content
                                or "<SYSTEM_MESSAGE>" in content
                                or "sender=" in content
                            ):
                                is_subagent = True
                        if step_type in ("USER_INPUT", "PLANNER_RESPONSE"):
                            mentioned_assets |= mention_matcher.find_all(content)

                    tool_calls = obj.get("tool_calls")
                    if not isinstance(tool_calls, list):
                        continue
                    for tc in tool_calls:
                        if not isinstance(tc, dict):
                            continue
                        tname = str(tc.get("name") or "")
                        args = tc.get("args")
                        if not isinstance(args, dict):
                            continue

                        if tname in ANTIGRAVITY_SUBAGENT_TOOLS:
                            used_subagent = True

                        for val in args.values():
                            sval = unquote_if_json_str(val)
                            if not belongs_to_repo and _text_references_repo(sval, catalog):
                                belongs_to_repo = True

                        if tname in ANTIGRAVITY_READ_TOOLS:
                            target = unquote_if_json_str(
                                args.get("Path") or args.get("AbsolutePath") or args.get("File") or ""
                            )
                            read_assets |= extract_assets_from_path_text(target, catalog)
                        elif tname in ANTIGRAVITY_SHELL_TOOLS:
                            cmd = unquote_if_json_str(
                                args.get("CommandLine") or args.get("command") or ""
                            )
                            read_assets |= extract_assets_from_shell_command(cmd, catalog)
                        elif tname in ANTIGRAVITY_SUBAGENT_TOOLS:
                            prompt = unquote_if_json_str(args.get("Prompt") or "")
                            mentioned_assets |= mention_matcher.find_all(prompt)

            if not belongs_to_repo:
                continue
            if not passes_since_filter(first_ts, since_dt):
                continue

            records.append(
                SessionRecord(
                    host_id=host_id,
                    client="antigravity",
                    session_id=hash_session_id("antigravity", conv_id),
                    ts=first_ts,
                    is_subagent=is_subagent,
                    used_subagent=used_subagent,
                    read_assets=read_assets,
                    mentioned_assets=mentioned_assets,
                )
            )
    return records


# ---------------------------------------------------------------------------
# Client 2: Codex
# ---------------------------------------------------------------------------


def default_codex_dir() -> Path:
    return Path.home() / ".codex" / "sessions"


def _extract_codex_message_text(payload: dict, role: str) -> str:
    content = payload.get("content")
    if isinstance(content, str):
        text = content
    elif isinstance(content, list):
        parts: list[str] = []
        for item in content:
            if isinstance(item, dict):
                txt = item.get("text") or item.get("input_text") or item.get("output_text")
                if isinstance(txt, str):
                    parts.append(txt)
        text = "\n".join(parts)
    else:
        return ""

    if role == "user":
        text = CODEX_INJECTED_BLOCK_RE.sub("", text)
    return text


def _parse_codex_tool_arg(raw_arg: object) -> tuple[str, dict | None]:
    if isinstance(raw_arg, dict):
        return json.dumps(raw_arg, ensure_ascii=False), raw_arg
    if isinstance(raw_arg, str):
        stripped = raw_arg.strip()
        if stripped.startswith("{") and stripped.endswith("}"):
            try:
                parsed = json.loads(stripped)
                if isinstance(parsed, dict):
                    return raw_arg, parsed
            except json.JSONDecodeError:
                pass
        return raw_arg, None
    return "", None


def collect_codex(
    catalog: RepoCatalog,
    mention_matcher: MentionMatcher,
    host_id: str,
    sessions_dir: Path,
    since_dt: datetime | None,
) -> list[SessionRecord]:
    records: list[SessionRecord] = []
    if not sessions_dir.is_dir():
        return records

    for jsonl_path in sorted(sessions_dir.rglob("*.jsonl")):
        belongs_to_repo = False
        session_raw_id = jsonl_path.stem
        seen_session_meta = False
        first_ts = ""
        read_assets: set[tuple[str, str]] = set()
        mentioned_assets: set[tuple[str, str]] = set()
        used_subagent = False
        is_subagent = False

        try:
            fh = jsonl_path.open("r", encoding="utf-8", errors="replace")
        except OSError:
            continue

        with fh:
            for line in fh:
                line = line.strip()
                if not line:
                    continue
                try:
                    obj = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if not isinstance(obj, dict):
                    continue

                ts = obj.get("timestamp") or ""
                if isinstance(ts, str) and ts and not first_ts:
                    first_ts = ts

                ev_type = obj.get("type")
                payload = obj.get("payload")
                if not isinstance(payload, dict):
                    continue

                if ev_type == "session_meta":
                    # Subagent rollouts contain a second session_meta for the parent thread;
                    # keep the first session_meta's thread-specific `id` so subagents stay distinct.
                    if not seen_session_meta:
                        seen_session_meta = True
                        session_raw_id = str(
                            payload.get("id") or payload.get("session_id") or session_raw_id
                        )
                    cwd = payload.get("cwd")
                    roots = payload.get("runtime_workspace_roots") or []
                    if path_matches_repo(cwd, catalog) or any(
                        path_matches_repo(r, catalog) for r in roots if isinstance(r, str)
                    ):
                        belongs_to_repo = True
                    source = payload.get("source")
                    if isinstance(source, dict) and source.get("subagent"):
                        is_subagent = True
                    elif isinstance(source, str) and "subagent" in source.lower():
                        is_subagent = True

                elif ev_type == "turn_context":
                    if not belongs_to_repo and path_matches_repo(payload.get("cwd"), catalog):
                        belongs_to_repo = True

                elif ev_type == "response_item":
                    ptype = payload.get("type")
                    if ptype in ("custom_tool_call", "function_call"):
                        tname = str(payload.get("name") or "")
                        raw_arg = payload.get("input")
                        if raw_arg is None:
                            raw_arg = payload.get("arguments")
                        arg_str, arg_dict = _parse_codex_tool_arg(raw_arg)

                        if not belongs_to_repo and _text_references_repo(arg_str, catalog):
                            belongs_to_repo = True

                        if tname in CODEX_SUBAGENT_TOOLS:
                            used_subagent = True
                            mentioned_assets |= mention_matcher.find_all(arg_str)
                        elif tname in CODEX_READ_TOOLS:
                            target = ""
                            if arg_dict:
                                target = str(
                                    arg_dict.get("path")
                                    or arg_dict.get("file_path")
                                    or arg_dict.get("filePath")
                                    or ""
                                )
                            else:
                                target = arg_str
                            read_assets |= extract_assets_from_path_text(target, catalog)
                        elif tname in CODEX_SHELL_TOOLS:
                            cmd = ""
                            if arg_dict:
                                cmd = str(
                                    arg_dict.get("cmd")
                                    or arg_dict.get("command")
                                    or arg_dict.get("script")
                                    or ""
                                )
                            else:
                                cmd = arg_str
                            read_assets |= extract_assets_from_shell_command(cmd, catalog)
                        # Write/edit/patch/other tools intentionally do NOT count as read_assets

                    elif ptype == "message":
                        role = payload.get("role")
                        if role in ("user", "assistant"):
                            msg_text = _extract_codex_message_text(payload, role)
                            mentioned_assets |= mention_matcher.find_all(msg_text)

        if not belongs_to_repo:
            continue
        if not passes_since_filter(first_ts, since_dt):
            continue

        records.append(
            SessionRecord(
                host_id=host_id,
                client="codex",
                session_id=hash_session_id("codex", session_raw_id),
                ts=first_ts,
                is_subagent=is_subagent,
                used_subagent=used_subagent,
                read_assets=read_assets,
                mentioned_assets=mentioned_assets,
            )
        )
    return records


# ---------------------------------------------------------------------------
# Client 3: OpenCode
# ---------------------------------------------------------------------------


def default_opencode_db() -> Path:
    return Path.home() / ".local" / "share" / "opencode" / "opencode.db"


def collect_opencode(
    catalog: RepoCatalog,
    mention_matcher: MentionMatcher,
    host_id: str,
    db_path: Path,
    since_dt: datetime | None,
) -> list[SessionRecord]:
    records: list[SessionRecord] = []
    if not db_path.is_file():
        return records

    quoted_path = urllib.parse.quote(str(db_path.resolve()), safe="/:")
    uri = f"file:{quoted_path}?mode=ro"
    conn: sqlite3.Connection | None = None

    try:
        conn = sqlite3.connect(uri, uri=True, timeout=5.0)
        cur = conn.cursor()
        rows = cur.execute(
            "SELECT id, directory, parent_id, time_created FROM session "
            "WHERE directory = ? OR directory LIKE ? OR directory LIKE ?",
            (
                str(catalog.repo_root),
                f"%/{catalog.repo_name}",
                f"%/{catalog.repo_name}/%",
            ),
        ).fetchall()

        matched_sessions: dict[str, SessionRecord] = {}
        for sid, directory, parent_id, time_created in rows:
            if not path_matches_repo(directory, catalog):
                continue
            ts = iso_from_epoch_ms(time_created)
            if not passes_since_filter(ts, since_dt):
                continue
            matched_sessions[sid] = SessionRecord(
                host_id=host_id,
                client="opencode",
                session_id=hash_session_id("opencode", sid),
                ts=ts,
                is_subagent=bool(parent_id),
            )

        if not matched_sessions:
            return records

        # Extract only needed JSON fields in SQLite so large state.output blobs are not loaded into Python
        sids = list(matched_sessions.keys())
        batch_size = 200
        for i in range(0, len(sids), batch_size):
            batch = sids[i : i + batch_size]
            placeholders = ",".join("?" for _ in batch)
            q = (
                "SELECT session_id, "
                "json_extract(data, '$.type'), "
                "json_extract(data, '$.tool'), "
                "json_extract(data, '$.state.input'), "
                "json_extract(data, '$.text') "
                f"FROM part WHERE session_id IN ({placeholders}) "
                "AND json_extract(data, '$.type') IN ('tool', 'text')"
            )
            for sid, ptype, tool_name, raw_input, text_val in cur.execute(q, batch):
                rec = matched_sessions.get(sid)
                if rec is None:
                    continue

                if ptype == "tool":
                    tname = str(tool_name or "")
                    tool_input: dict = {}
                    if isinstance(raw_input, str) and raw_input:
                        try:
                            parsed = json.loads(raw_input)
                            if isinstance(parsed, dict):
                                tool_input = parsed
                        except json.JSONDecodeError:
                            tool_input = {}
                    elif isinstance(raw_input, dict):
                        tool_input = raw_input

                    if tname in OPENCODE_SUBAGENT_TOOLS:
                        rec.used_subagent = True
                        prompt_str = str(
                            tool_input.get("prompt") or tool_input.get("description") or ""
                        )
                        rec.mentioned_assets |= mention_matcher.find_all(prompt_str)
                    elif tname == "skill":
                        sname = str(tool_input.get("name") or "").strip()
                        if sname in catalog.skills:
                            rec.read_assets.add(("skill", sname))
                    elif tname in OPENCODE_READ_TOOLS:
                        fpath = str(tool_input.get("filePath") or tool_input.get("path") or "")
                        rec.read_assets |= extract_assets_from_path_text(fpath, catalog)
                    elif tname in OPENCODE_SHELL_TOOLS:
                        cmd = str(tool_input.get("command") or tool_input.get("cmd") or "")
                        rec.read_assets |= extract_assets_from_shell_command(cmd, catalog)
                elif ptype == "text" and isinstance(text_val, str):
                    rec.mentioned_assets |= mention_matcher.find_all(text_val)

        records = sorted(matched_sessions.values(), key=lambda r: (r.ts, r.session_id))
    except sqlite3.Error as exc:
        print(
            f"[agent-usage-stats] warning: failed reading opencode db {db_path}: {exc}",
            file=sys.stderr,
        )
        return []
    finally:
        if conn is not None:
            conn.close()

    return records


# ---------------------------------------------------------------------------
# Storage & Reporting
# ---------------------------------------------------------------------------


def deduplicate_records(records: list[SessionRecord]) -> list[SessionRecord]:
    merged: dict[tuple[str, str, str], SessionRecord] = {}
    for rec in records:
        key = (rec.host_id, rec.client, rec.session_id)
        existing = merged.get(key)
        if existing is None:
            merged[key] = SessionRecord(
                host_id=rec.host_id,
                client=rec.client,
                session_id=rec.session_id,
                ts=rec.ts,
                is_subagent=rec.is_subagent,
                used_subagent=rec.used_subagent,
                read_assets=set(rec.read_assets),
                mentioned_assets=set(rec.mentioned_assets),
            )
        else:
            if not existing.ts or (rec.ts and rec.ts < existing.ts):
                existing.ts = rec.ts
            existing.is_subagent = existing.is_subagent or rec.is_subagent
            existing.used_subagent = existing.used_subagent or rec.used_subagent
            existing.read_assets |= rec.read_assets
            existing.mentioned_assets |= rec.mentioned_assets
    return sorted(merged.values(), key=lambda r: (r.ts, r.client, r.session_id))


def write_host_outputs(
    out_root: Path, host_id: str, records: list[SessionRecord], catalog: RepoCatalog
) -> Path:
    safe_host = sanitize_host_id(host_id)
    out_root_resolved = out_root.resolve()
    host_dir = (out_root_resolved / safe_host).resolve()
    if host_dir.parent != out_root_resolved:
        raise ValueError(f"Unsafe host output directory: {host_dir}")

    host_dir.mkdir(parents=True, exist_ok=True)
    deduped = deduplicate_records(records)

    sessions_path = host_dir / "sessions.jsonl"
    events_path = host_dir / "events.jsonl"
    report_path = host_dir / "report.md"

    with sessions_path.open("w", encoding="utf-8") as sfh:
        for rec in deduped:
            sfh.write(json.dumps(rec.to_session_dict(), ensure_ascii=False) + "\n")

    with events_path.open("w", encoding="utf-8") as efh:
        for rec in deduped:
            for ev in rec.to_events():
                efh.write(json.dumps(ev, ensure_ascii=False) + "\n")

    report_md = render_report([rec.to_session_dict() for rec in deduped], catalog)
    report_path.write_text(report_md, encoding="utf-8")
    return host_dir


def load_sessions_from_dir(path: Path) -> list[dict]:
    files: list[Path] = []
    top_file = path / "sessions.jsonl"
    sub_files = sorted(path.glob("*/sessions.jsonl"))

    if top_file.is_file():
        files.append(top_file)
    if sub_files:
        if top_file.is_file():
            print(
                f"[agent-usage-stats] warning: both {top_file} and host subdirectories exist; merging all",
                file=sys.stderr,
            )
        files.extend(sub_files)

    sessions: list[dict] = []
    seen: set[tuple[str, str, str]] = set()
    corrupt_lines = 0

    for fpath in files:
        with fpath.open("r", encoding="utf-8", errors="replace") as fh:
            for line in fh:
                line = line.strip()
                if not line:
                    continue
                try:
                    obj = json.loads(line)
                except json.JSONDecodeError:
                    corrupt_lines += 1
                    continue
                if not isinstance(obj, dict):
                    corrupt_lines += 1
                    continue
                key = (
                    str(obj.get("host_id") or ""),
                    str(obj.get("client") or ""),
                    str(obj.get("session_id") or ""),
                )
                if key in seen:
                    continue
                seen.add(key)
                sessions.append(obj)

    if corrupt_lines:
        print(
            f"[agent-usage-stats] warning: skipped {corrupt_lines} malformed line(s) while loading {path}",
            file=sys.stderr,
        )
    return sessions


def _pct(num: int, den: int) -> str:
    if den <= 0:
        return "0.0%"
    return f"{(num / den) * 100:.1f}%"


def render_report(sessions: list[dict], catalog: RepoCatalog) -> str:
    total_sessions = len(sessions)
    subagent_sessions = sum(1 for s in sessions if s.get("is_subagent"))
    hosts = sorted({str(s.get("host_id") or "unknown") for s in sessions})

    by_client: dict[str, list[dict]] = defaultdict(list)
    by_host: dict[str, list[dict]] = defaultdict(list)
    for s in sessions:
        by_client[str(s.get("client") or "unknown")].append(s)
        by_host[str(s.get("host_id") or "unknown")].append(s)

    read_sessions: Counter[str] = Counter()
    mention_only_sessions: Counter[str] = Counter()
    read_by_client: dict[str, Counter[str]] = defaultdict(Counter)

    sessions_with_any_read = 0
    sessions_with_subagent = 0

    known_keys = (
        {f"skill:{n}" for n in catalog.skills}
        | {f"rule:{n}" for n in catalog.rules}
        | {f"workflow:{n}" for n in catalog.workflows}
    )
    archived_keys: set[str] = set()

    for s in sessions:
        client = str(s.get("client") or "unknown")
        reads = s.get("read_assets") or []
        mentions = s.get("mentioned_assets") or []
        if reads:
            sessions_with_any_read += 1
        if s.get("used_subagent"):
            sessions_with_subagent += 1
        for asset in reads:
            read_sessions[asset] += 1
            read_by_client[asset][client] += 1
            if asset not in known_keys:
                archived_keys.add(asset)
        for asset in mentions:
            mention_only_sessions[asset] += 1

    now_str = datetime.now(tz=timezone.utc).strftime("%Y-%m-%d %H:%M UTC")
    lines: list[str] = [
        f"# Agent Skills & Rules 命中统计报告 ({catalog.repo_name})",
        "",
        f"- 生成时间: `{now_str}`",
        f"- 覆盖主机 ({len(hosts)}): {', '.join(f'`{h}`' for h in hosts) if hosts else '无'}",
        f"- 仓库资产规模: **{len(catalog.skills)}** skills, **{len(catalog.rules)}** rules, **{len(catalog.workflows)}** workflows",
        f"- 统计会话总数: **{total_sessions}**（主会话: **{total_sessions - subagent_sessions}**，子会话: **{subagent_sessions}**；含显式读取资产: **{sessions_with_any_read}** / {_pct(sessions_with_any_read, total_sessions)}；发起 Subagent: **{sessions_with_subagent}** / {_pct(sessions_with_subagent, total_sessions)}）",
        "",
        "## 1. 按 Agent 端分布",
        "",
        "| Agent 端 | 会话数 | 含资产读取会话 | 读取覆盖率 | 发起 Subagent 会话 |",
        "| --- | ---: | ---: | ---: | ---: |",
    ]

    for client in CLIENTS:
        cs = by_client.get(client, [])
        c_read = sum(1 for s in cs if s.get("read_assets"))
        c_sub = sum(1 for s in cs if s.get("used_subagent"))
        lines.append(
            f"| `{client}` | {len(cs)} | {c_read} | {_pct(c_read, len(cs))} | {c_sub} |"
        )

    if len(hosts) > 1:
        lines.extend(
            [
                "",
                "## 2. 按主机分布",
                "",
                "| Host ID | 总会话 | codex | antigravity | opencode | 含资产读取 |",
                "| --- | ---: | ---: | ---: | ---: | ---: |",
            ]
        )
        for h in hosts:
            hs = by_host[h]
            c_codex = sum(1 for s in hs if s.get("client") == "codex")
            c_ag = sum(1 for s in hs if s.get("client") == "antigravity")
            c_oc = sum(1 for s in hs if s.get("client") == "opencode")
            h_read = sum(1 for s in hs if s.get("read_assets"))
            lines.append(
                f"| `{h}` | {len(hs)} | {c_codex} | {c_ag} | {c_oc} | {h_read} |"
            )

    def _render_asset_table(title: str, asset_type: str, names: Iterable[str]) -> None:
        rows_data = []
        for name in names:
            key = f"{asset_type}:{name}"
            r_cnt = read_sessions.get(key, 0)
            m_cnt = mention_only_sessions.get(key, 0)
            if r_cnt > 0 or m_cnt > 0:
                rows_data.append((r_cnt, m_cnt, name, key))
        rows_data.sort(key=lambda x: (-x[0], -x[1], x[2]))

        lines.extend(["", f"## {title}", ""])
        if not rows_data:
            lines.append("_暂无命中记录_")
            return
        lines.extend(
            [
                "| 名称 | 读取会话数 | 会话覆盖率 | codex | antigravity | opencode | 仅提及未读取 |",
                "| --- | ---: | ---: | ---: | ---: | ---: | ---: |",
            ]
        )
        for r_cnt, m_cnt, name, key in rows_data:
            bc = read_by_client[key]
            lines.append(
                f"| `{name}` | {r_cnt} | {_pct(r_cnt, total_sessions)} "
                f"| {bc.get('codex', 0)} | {bc.get('antigravity', 0)} | {bc.get('opencode', 0)} | {m_cnt} |"
            )

    sec_offset = 3 if len(hosts) > 1 else 2
    _render_asset_table(f"{sec_offset}. Skills 命中排行（已命中）", "skill", catalog.skills)
    _render_asset_table(f"{sec_offset + 1}. Rules 命中排行", "rule", catalog.rules)
    _render_asset_table(f"{sec_offset + 2}. Workflows 命中排行", "workflow", catalog.workflows)

    zero_skills = sorted(n for n in catalog.skills if read_sessions.get(f"skill:{n}", 0) == 0)
    zero_rules = sorted(n for n in catalog.rules if read_sessions.get(f"rule:{n}", 0) == 0)
    zero_workflows = sorted(
        n for n in catalog.workflows if read_sessions.get(f"workflow:{n}", 0) == 0
    )

    lines.extend(
        [
            "",
            f"## {sec_offset + 3}. 零读取清单（候选精简 / 路由检查）",
            "",
            f"- **Skills 零读取 ({len(zero_skills)} / {len(catalog.skills)})**:",
        ]
    )
    groups = {
        "familyup / ui": [n for n in zero_skills if n.startswith(("familyup-", "family-"))],
        "principle-*": [n for n in zero_skills if n.startswith("principle-")],
        "pstack-*": [n for n in zero_skills if n.startswith("pstack-")],
        "other": [
            n
            for n in zero_skills
            if not n.startswith(("familyup-", "family-", "principle-", "pstack-"))
        ],
    }
    for gname, items in groups.items():
        if items:
            lines.append(f"  - **{gname} ({len(items)})**: " + ", ".join(f"`{x}`" for x in items))

    lines.append(
        f"- **Rules 零读取 ({len(zero_rules)} / {len(catalog.rules)})**: "
        + (", ".join(f"`{x}`" for x in zero_rules) if zero_rules else "无")
    )
    lines.append(
        f"- **Workflows 零读取 ({len(zero_workflows)} / {len(catalog.workflows)})**: "
        + (", ".join(f"`{x}`" for x in zero_workflows) if zero_workflows else "无")
    )
    if archived_keys:
        lines.append(
            f"- **历史/已移出当前目录资产 ({len(archived_keys)})**: "
            + ", ".join(f"`{k}` ({read_sessions[k]})" for k in sorted(archived_keys))
        )
    lines.append("")
    return "\n".join(lines)


def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(
        description=(
            "Analyze skills/rules/workflows hit rates across codex, antigravity, and opencode. "
            "Prefer an anonymous alias via --host / AGENT_STATS_HOST when sharing stats across hosts."
        )
    )
    sub = p.add_subparsers(dest="command", required=True)

    c = sub.add_parser("collect", help="Collect local logs for this host into <out-dir>/<host-id>/")
    c.add_argument("--repo", default=".", help="Path to git repository root (default: .)")
    c.add_argument(
        "--host",
        default=None,
        help="Host ID override (default: AGENT_STATS_HOST or hostname; use anonymous alias if sharing)",
    )
    c.add_argument(
        "--out-dir",
        default="tmp/agent-stats",
        help="Root output directory (relative to --repo if relative; default: tmp/agent-stats)",
    )
    c.add_argument(
        "--clients",
        default="codex,antigravity,opencode",
        help="Comma-separated clients to scan: codex,antigravity,opencode",
    )
    c.add_argument(
        "--since",
        default=None,
        help="Filter sessions on or after YYYY-MM-DD or ISO-8601 timestamp (UTC)",
    )
    c.add_argument("--codex-dir", default=None, help="Override ~/.codex/sessions")
    c.add_argument(
        "--antigravity-dir", action="append", default=None, help="Override/add Antigravity brain dir"
    )
    c.add_argument("--opencode-db", default=None, help="Override ~/.local/share/opencode/opencode.db")
    c.add_argument("--print-report", action="store_true", help="Print Markdown report to stdout")

    r = sub.add_parser("report", help="Render report from one host dir or merge multiple <host-id>/ dirs")
    r.add_argument("--repo", default=".", help="Path to git repository root (default: .)")
    r.add_argument(
        "--in-dir",
        default="tmp/agent-stats",
        help="Host dir or parent dir containing <host-id>/ folders (relative to --repo if relative)",
    )
    r.add_argument(
        "--out",
        default=None,
        help="Optional output Markdown file path (relative to current working directory if relative)",
    )
    return p


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    repo_root = Path(args.repo).resolve()
    catalog = discover_catalog(repo_root)
    if catalog.is_empty():
        print(
            f"[agent-usage-stats] warning: no skills/rules/workflows found under {repo_root / '.agents'}",
            file=sys.stderr,
        )

    if args.command == "collect":
        clients = [x.strip() for x in args.clients.split(",") if x.strip()]
        unknown_clients = [c for c in clients if c not in CLIENTS]
        if not clients or unknown_clients:
            print(
                f"[agent-usage-stats] error: unknown client(s): {', '.join(unknown_clients) or '(empty)'} "
                f"(valid: {', '.join(CLIENTS)})",
                file=sys.stderr,
            )
            return 2

        try:
            since_dt = parse_since(args.since)
        except ValueError as exc:
            print(f"[agent-usage-stats] error: {exc}", file=sys.stderr)
            return 2

        host_id = sanitize_host_id(args.host) if args.host else default_host_id()
        mention_matcher = build_mention_matcher(catalog)

        records: list[SessionRecord] = []
        if "codex" in clients:
            cdir = Path(args.codex_dir).expanduser() if args.codex_dir else default_codex_dir()
            records.extend(collect_codex(catalog, mention_matcher, host_id, cdir, since_dt))
        if "antigravity" in clients:
            ag_dirs = (
                [Path(d).expanduser() for d in args.antigravity_dir]
                if args.antigravity_dir
                else default_antigravity_dirs()
            )
            records.extend(collect_antigravity(catalog, mention_matcher, host_id, ag_dirs, since_dt))
        if "opencode" in clients:
            oc_db = Path(args.opencode_db).expanduser() if args.opencode_db else default_opencode_db()
            records.extend(collect_opencode(catalog, mention_matcher, host_id, oc_db, since_dt))

        out_root = Path(args.out_dir)
        if not out_root.is_absolute():
            out_root = repo_root / out_root
        host_dir = write_host_outputs(out_root, host_id, records, catalog)
        deduped_count = len(deduplicate_records(records))

        print(
            f"[agent-usage-stats] host={host_id} sessions={deduped_count} "
            f"written={host_dir}"
        )
        if args.print_report:
            print()
            print((host_dir / "report.md").read_text(encoding="utf-8"))
        return 0

    if args.command == "report":
        in_dir = Path(args.in_dir)
        if not in_dir.is_absolute():
            in_dir = repo_root / in_dir
        if not in_dir.exists():
            print(
                f"[agent-usage-stats] error: input directory does not exist: {in_dir}",
                file=sys.stderr,
            )
            return 2

        sessions = load_sessions_from_dir(in_dir)
        md = render_report(sessions, catalog)
        if args.out:
            out_path = Path(args.out)
            out_path.parent.mkdir(parents=True, exist_ok=True)
            out_path.write_text(md, encoding="utf-8")
            print(
                f"[agent-usage-stats] merged report written to {out_path} ({len(sessions)} sessions)"
            )
        else:
            print(md)
        return 0

    return 1


if __name__ == "__main__":
    raise SystemExit(main())
