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
from collections import Counter, defaultdict
from dataclasses import dataclass, field
from datetime import datetime, timezone
from pathlib import Path
from typing import Iterable

CLIENTS = ("codex", "antigravity", "opencode")

# Matches explicit file references to .agents/{skills,rules,workflows}/...
ASSET_PATH_RE = re.compile(
    r"(?:\.agents/(?P<kind>skills|rules|workflows)/(?P<rest>[A-Za-z0-9._/\-]+))"
    r"|(?P<root_agents>(?:^|[\s\"'/`=:(])AGENTS\.md\b)"
)

# Shell commands that only list directory entries rather than reading files
LISTING_ONLY_CMD_RE = re.compile(
    r"^\s*(?:ls|tree|find)\b[^|;&]*\.agents/(?:skills|rules|workflows)\s*$"
)


@dataclass
class RepoCatalog:
    repo_root: Path
    repo_name: str
    skills: set[str] = field(default_factory=set)
    rules: set[str] = field(default_factory=set)
    workflows: set[str] = field(default_factory=set)

    def all_assets(self) -> list[tuple[str, str]]:
        items: list[tuple[str, str]] = []
        for name in sorted(self.skills):
            items.append(("skill", name))
        for name in sorted(self.rules):
            items.append(("rule", name))
        for name in sorted(self.workflows):
            items.append(("workflow", name))
        return items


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
    cleaned = re.sub(r"[^A-Za-z0-9._-]+", "-", raw.strip()).strip("-")
    return cleaned or "unknown-host"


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


def discover_catalog(repo_root: Path) -> RepoCatalog:
    catalog = RepoCatalog(repo_root=repo_root.resolve(), repo_name=repo_root.resolve().name)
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


def build_mention_patterns(catalog: RepoCatalog) -> list[tuple[str, str, re.Pattern[str]]]:
    patterns: list[tuple[str, str, re.Pattern[str]]] = []
    for name in sorted(catalog.skills):
        patterns.append(
            ("skill", name, re.compile(rf"(?<![A-Za-z0-9_-]){re.escape(name)}(?![A-Za-z0-9_-])"))
        )
    for name in sorted(catalog.rules):
        patterns.append(
            (
                "rule",
                name,
                re.compile(rf"(?<![A-Za-z0-9_-]){re.escape(name)}(?:\.md)?(?![A-Za-z0-9_-])"),
            )
        )
    for name in sorted(catalog.workflows):
        patterns.append(
            (
                "workflow",
                name,
                re.compile(rf"(?<![A-Za-z0-9_-]){re.escape(name)}(?:\.md)?(?![A-Za-z0-9_-])"),
            )
        )
    return patterns


def extract_assets_from_path_text(text: str, catalog: RepoCatalog) -> set[tuple[str, str]]:
    """Extract (asset_type, asset_name) from file paths or shell commands."""
    if not text or ".agents/" not in text:
        return set()
    if LISTING_ONLY_CMD_RE.match(text):
        return set()

    hits: set[tuple[str, str]] = set()
    for match in ASSET_PATH_RE.finditer(text):
        kind = match.group("kind")
        rest = match.group("rest")
        if not kind or not rest:
            continue
        rest = rest.strip("/")
        if kind == "skills":
            skill_name = rest.split("/", 1)[0]
            if skill_name and (not catalog.skills or skill_name in catalog.skills):
                hits.add(("skill", skill_name))
        elif kind == "rules":
            rule_file = rest.split("/", 1)[0]
            rule_name = rule_file[:-3] if rule_file.endswith(".md") else rule_file
            if rule_name and (not catalog.rules or rule_name in catalog.rules):
                hits.add(("rule", rule_name))
        elif kind == "workflows":
            wf_file = rest.split("/", 1)[0]
            wf_name = wf_file[:-3] if wf_file.endswith(".md") else wf_file
            if wf_name and (not catalog.workflows or wf_name in catalog.workflows):
                hits.add(("workflow", wf_name))
    return hits


def extract_mentions_from_text(
    text: str,
    mention_patterns: list[tuple[str, str, re.Pattern[str]]],
) -> set[tuple[str, str]]:
    if not text:
        return set()
    hits: set[tuple[str, str]] = set()
    for asset_type, asset_name, pat in mention_patterns:
        if pat.search(text):
            hits.add((asset_type, asset_name))
    return hits


def path_matches_repo(path_str: str | None, catalog: RepoCatalog) -> bool:
    if not path_str:
        return False
    norm = os.path.normpath(path_str)
    repo_str = str(catalog.repo_root)
    if norm == repo_str or norm.startswith(repo_str + os.sep):
        return True
    parts = Path(norm).parts
    return catalog.repo_name in parts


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


def parse_since(since: str | None) -> str | None:
    if not since:
        return None
    if re.fullmatch(r"\d{4}-\d{2}-\d{2}", since):
        return f"{since}T00:00:00Z"
    return since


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


def collect_antigravity(
    catalog: RepoCatalog,
    mention_patterns: list[tuple[str, str, re.Pattern[str]]],
    host_id: str,
    brain_dirs: list[Path],
    since_iso: str | None,
) -> list[SessionRecord]:
    records: list[SessionRecord] = []
    repo_marker = str(catalog.repo_root)
    repo_name_marker = f"/{catalog.repo_name}/"
    repo_name_end_marker = f"/{catalog.repo_name}"

    for brain_dir in brain_dirs:
        if not brain_dir.is_dir():
            continue
        pattern = str(brain_dir / "*" / ".system_generated" / "logs" / "transcript.jsonl")
        for transcript_path_str in sorted(glob.glob(pattern)):
            transcript_path = Path(transcript_path_str)
            conv_id = transcript_path.parents[2].name
            belongs_to_repo = False
            first_ts = ""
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

                    ts = obj.get("created_at") or ""
                    if ts and not first_ts:
                        first_ts = ts

                    step_type = obj.get("type")
                    content = obj.get("content")
                    if isinstance(content, str):
                        if (
                            not belongs_to_repo
                            and (
                                repo_marker in content
                                or repo_name_marker in content
                                or ".agents/skills/familyup-" in content
                            )
                        ):
                            belongs_to_repo = True
                        if step_type in ("USER_INPUT", "PLANNER_RESPONSE"):
                            mentioned_assets |= extract_mentions_from_text(
                                content, mention_patterns
                            )

                    for tc in obj.get("tool_calls") or []:
                        if not isinstance(tc, dict):
                            continue
                        tname = str(tc.get("name") or "")
                        args = tc.get("args") or {}
                        if not isinstance(args, dict):
                            continue

                        if tname == "invoke_subagent":
                            used_subagent = True

                        # Check workspace affiliation from any path/command argument
                        for val in args.values():
                            sval = unquote_if_json_str(val)
                            if (
                                not belongs_to_repo
                                and (
                                    repo_marker in sval
                                    or repo_name_marker in sval
                                    or sval.endswith(repo_name_end_marker)
                                    or ".agents/skills/familyup-" in sval
                                )
                            ):
                                belongs_to_repo = True

                        if tname in ("read_file", "view_file", "view_file_outline", "view_code_item"):
                            target = unquote_if_json_str(
                                args.get("Path") or args.get("AbsolutePath") or args.get("File") or ""
                            )
                            read_assets |= extract_assets_from_path_text(target, catalog)
                        elif tname in ("run_command", "bash", "shell"):
                            cmd = unquote_if_json_str(args.get("CommandLine") or args.get("command") or "")
                            read_assets |= extract_assets_from_path_text(cmd, catalog)
                        elif tname == "invoke_subagent":
                            prompt = unquote_if_json_str(args.get("Prompt") or "")
                            mentioned_assets |= extract_mentions_from_text(
                                prompt, mention_patterns
                            )

            if not belongs_to_repo:
                continue
            if since_iso and first_ts and first_ts < since_iso:
                continue

            records.append(
                SessionRecord(
                    host_id=host_id,
                    client="antigravity",
                    session_id=hash_session_id("antigravity", conv_id),
                    ts=first_ts,
                    is_subagent=False,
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


def _extract_codex_message_text(payload: dict) -> str:
    content = payload.get("content")
    if isinstance(content, str):
        return content
    if isinstance(content, list):
        parts: list[str] = []
        for item in content:
            if isinstance(item, dict):
                txt = item.get("text") or item.get("input_text") or item.get("output_text")
                if isinstance(txt, str):
                    parts.append(txt)
        return "\n".join(parts)
    return ""


def collect_codex(
    catalog: RepoCatalog,
    mention_patterns: list[tuple[str, str, re.Pattern[str]]],
    host_id: str,
    sessions_dir: Path,
    since_iso: str | None,
) -> list[SessionRecord]:
    records: list[SessionRecord] = []
    if not sessions_dir.is_dir():
        return records

    for jsonl_path in sorted(sessions_dir.rglob("*.jsonl")):
        belongs_to_repo = False
        session_raw_id = jsonl_path.stem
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

                ts = obj.get("timestamp") or ""
                if ts and not first_ts:
                    first_ts = ts

                ev_type = obj.get("type")
                payload = obj.get("payload")
                if not isinstance(payload, dict):
                    continue

                if ev_type == "session_meta":
                    session_raw_id = str(payload.get("session_id") or payload.get("id") or session_raw_id)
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
                        if tname == "spawn_agent":
                            used_subagent = True
                        raw_arg = payload.get("input") or payload.get("arguments") or ""
                        arg_str = raw_arg if isinstance(raw_arg, str) else json.dumps(raw_arg)
                        if not belongs_to_repo and (
                            str(catalog.repo_root) in arg_str
                            or f"/{catalog.repo_name}/" in arg_str
                        ):
                            belongs_to_repo = True
                        read_assets |= extract_assets_from_path_text(arg_str, catalog)
                    elif ptype == "message":
                        role = payload.get("role")
                        if role in ("user", "assistant"):
                            msg_text = _extract_codex_message_text(payload)
                            mentioned_assets |= extract_mentions_from_text(
                                msg_text, mention_patterns
                            )

        if not belongs_to_repo:
            continue
        if since_iso and first_ts and first_ts < since_iso:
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
    mention_patterns: list[tuple[str, str, re.Pattern[str]]],
    host_id: str,
    db_path: Path,
    since_iso: str | None,
) -> list[SessionRecord]:
    records: list[SessionRecord] = []
    if not db_path.is_file():
        return records

    try:
        conn = sqlite3.connect(f"file:{db_path}?mode=ro", uri=True)
    except sqlite3.Error:
        return records

    try:
        cur = conn.cursor()
        # Narrow to sessions whose directory matches this repo first (fast indexed/filtered query)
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
            if since_iso and ts and ts < since_iso:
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

        # Fetch parts in batches to avoid SQLite parameter limits
        sids = list(matched_sessions.keys())
        batch_size = 200
        for i in range(0, len(sids), batch_size):
            batch = sids[i : i + batch_size]
            placeholders = ",".join("?" for _ in batch)
            q = f"SELECT session_id, data FROM part WHERE session_id IN ({placeholders})"
            for sid, raw_data in cur.execute(q, batch):
                rec = matched_sessions.get(sid)
                if rec is None or not raw_data:
                    continue
                try:
                    part = json.loads(raw_data)
                except json.JSONDecodeError:
                    continue

                ptype = part.get("type")
                if ptype == "tool":
                    tool_name = str(part.get("tool") or "")
                    state = part.get("state") or {}
                    tool_input = state.get("input") if isinstance(state, dict) else {}
                    if not isinstance(tool_input, dict):
                        tool_input = {}

                    if tool_name in ("task", "subagent"):
                        rec.used_subagent = True

                    if tool_name == "skill":
                        sname = str(tool_input.get("name") or "").strip()
                        if sname and (not catalog.skills or sname in catalog.skills):
                            rec.read_assets.add(("skill", sname))
                    elif tool_name in ("read", "view", "read_file"):
                        fpath = str(tool_input.get("filePath") or tool_input.get("path") or "")
                        rec.read_assets |= extract_assets_from_path_text(fpath, catalog)
                    elif tool_name in ("bash", "shell", "exec"):
                        cmd = str(tool_input.get("command") or tool_input.get("cmd") or "")
                        rec.read_assets |= extract_assets_from_path_text(cmd, catalog)
                elif ptype == "text":
                    txt = part.get("text")
                    if isinstance(txt, str):
                        rec.mentioned_assets |= extract_mentions_from_text(
                            txt, mention_patterns
                        )

        records = sorted(matched_sessions.values(), key=lambda r: (r.ts, r.session_id))
    finally:
        conn.close()

    return records


# ---------------------------------------------------------------------------
# Storage & Reporting
# ---------------------------------------------------------------------------


def write_host_outputs(out_root: Path, host_id: str, records: list[SessionRecord], catalog: RepoCatalog) -> Path:
    host_dir = out_root / host_id
    host_dir.mkdir(parents=True, exist_ok=True)

    sessions_path = host_dir / "sessions.jsonl"
    events_path = host_dir / "events.jsonl"
    report_path = host_dir / "report.md"

    with sessions_path.open("w", encoding="utf-8") as sfh:
        for rec in records:
            sfh.write(json.dumps(rec.to_session_dict(), ensure_ascii=False) + "\n")

    with events_path.open("w", encoding="utf-8") as efh:
        for rec in records:
            for ev in rec.to_events():
                efh.write(json.dumps(ev, ensure_ascii=False) + "\n")

    report_md = render_report([rec.to_session_dict() for rec in records], catalog)
    report_path.write_text(report_md, encoding="utf-8")
    return host_dir


def load_sessions_from_dir(path: Path) -> list[dict]:
    sessions: list[dict] = []
    if (path / "sessions.jsonl").is_file():
        files = [path / "sessions.jsonl"]
    else:
        files = sorted(path.glob("*/sessions.jsonl"))

    seen: set[tuple[str, str, str]] = set()
    for fpath in files:
        with fpath.open("r", encoding="utf-8") as fh:
            for line in fh:
                line = line.strip()
                if not line:
                    continue
                obj = json.loads(line)
                key = (obj.get("host_id", ""), obj.get("client", ""), obj.get("session_id", ""))
                if key in seen:
                    continue
                seen.add(key)
                sessions.append(obj)
    return sessions


def _pct(num: int, den: int) -> str:
    if den <= 0:
        return "0.0%"
    return f"{(num / den) * 100:.1f}%"


def render_report(sessions: list[dict], catalog: RepoCatalog) -> str:
    total_sessions = len(sessions)
    hosts = sorted({s.get("host_id", "unknown") for s in sessions})

    by_client: dict[str, list[dict]] = defaultdict(list)
    by_host: dict[str, list[dict]] = defaultdict(list)
    for s in sessions:
        by_client[s.get("client", "unknown")].append(s)
        by_host[s.get("host_id", "unknown")].append(s)

    # Asset counters: asset_key ("skill:name") -> stats
    read_sessions: dict[str, int] = Counter()
    mention_only_sessions: dict[str, int] = Counter()
    read_by_client: dict[str, Counter[str]] = defaultdict(Counter)

    sessions_with_any_read = 0
    sessions_with_subagent = 0

    for s in sessions:
        client = s.get("client", "unknown")
        reads = s.get("read_assets") or []
        mentions = s.get("mentioned_assets") or []
        if reads:
            sessions_with_any_read += 1
        if s.get("used_subagent"):
            sessions_with_subagent += 1
        for asset in reads:
            read_sessions[asset] += 1
            read_by_client[asset][client] += 1
        for asset in mentions:
            mention_only_sessions[asset] += 1

    now_str = datetime.now(tz=timezone.utc).strftime("%Y-%m-%d %H:%M UTC")
    lines: list[str] = [
        f"# Agent Skills & Rules 命中统计报告 ({catalog.repo_name})",
        "",
        f"- 生成时间: `{now_str}`",
        f"- 覆盖主机 ({len(hosts)}): {', '.join(f'`{h}`' for h in hosts) if hosts else '无'}",
        f"- 仓库资产规模: **{len(catalog.skills)}** skills, **{len(catalog.rules)}** rules, **{len(catalog.workflows)}** workflows",
        f"- 统计会话总数: **{total_sessions}**（其中有显式读取资产: **{sessions_with_any_read}** / {_pct(sessions_with_any_read, total_sessions)}；调用 Subagent: **{sessions_with_subagent}** / {_pct(sessions_with_subagent, total_sessions)}）",
        "",
        "## 1. 按 Agent 端分布",
        "",
        "| Agent 端 | 会话数 | 含资产读取会话 | 读取覆盖率 | Subagent 调用会话 |",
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

    # Zero-hit section for pruning
    zero_skills = sorted(
        n for n in catalog.skills if read_sessions.get(f"skill:{n}", 0) == 0
    )
    zero_rules = sorted(
        n for n in catalog.rules if read_sessions.get(f"rule:{n}", 0) == 0
    )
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
    lines.append("")
    return "\n".join(lines)


def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(
        description="Analyze skills/rules/workflows hit rates across codex, antigravity, and opencode."
    )
    sub = p.add_subparsers(dest="command", required=True)

    c = sub.add_parser("collect", help="Collect local logs for this host into <out-dir>/<host-id>/")
    c.add_argument("--repo", default=".", help="Path to git repository root (default: .)")
    c.add_argument("--host", default=None, help="Host ID override (default: AGENT_STATS_HOST or hostname)")
    c.add_argument(
        "--out-dir",
        default="tmp/agent-stats",
        help="Root output directory; per-host data goes to <out-dir>/<host-id>/ (default: tmp/agent-stats)",
    )
    c.add_argument(
        "--clients",
        default="codex,antigravity,opencode",
        help="Comma-separated clients to scan (default: codex,antigravity,opencode)",
    )
    c.add_argument("--since", default=None, help="Filter sessions on or after YYYY-MM-DD or ISO-8601 UTC")
    c.add_argument("--codex-dir", default=None, help="Override ~/.codex/sessions")
    c.add_argument("--antigravity-dir", action="append", default=None, help="Override/add Antigravity brain dir")
    c.add_argument("--opencode-db", default=None, help="Override ~/.local/share/opencode/opencode.db")
    c.add_argument("--print-report", action="store_true", help="Print Markdown report to stdout")

    r = sub.add_parser("report", help="Render report from one host dir or merge multiple <host-id>/ dirs")
    r.add_argument("--repo", default=".", help="Path to git repository root (default: .)")
    r.add_argument(
        "--in-dir",
        default="tmp/agent-stats",
        help="Host directory or parent directory containing multiple <host-id>/ folders",
    )
    r.add_argument("--out", default=None, help="Optional output Markdown file path")
    return p


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    repo_root = Path(args.repo).resolve()
    catalog = discover_catalog(repo_root)

    if args.command == "collect":
        host_id = sanitize_host_id(args.host) if args.host else default_host_id()
        clients = [x.strip() for x in args.clients.split(",") if x.strip()]
        since_iso = parse_since(args.since)
        mention_patterns = build_mention_patterns(catalog)

        records: list[SessionRecord] = []
        if "codex" in clients:
            cdir = Path(args.codex_dir).expanduser() if args.codex_dir else default_codex_dir()
            records.extend(collect_codex(catalog, mention_patterns, host_id, cdir, since_iso))
        if "antigravity" in clients:
            ag_dirs = (
                [Path(d).expanduser() for d in args.antigravity_dir]
                if args.antigravity_dir
                else default_antigravity_dirs()
            )
            records.extend(collect_antigravity(catalog, mention_patterns, host_id, ag_dirs, since_iso))
        if "opencode" in clients:
            oc_db = Path(args.opencode_db).expanduser() if args.opencode_db else default_opencode_db()
            records.extend(collect_opencode(catalog, mention_patterns, host_id, oc_db, since_iso))

        out_root = Path(args.out_dir)
        if not out_root.is_absolute():
            out_root = repo_root / out_root
        host_dir = write_host_outputs(out_root, host_id, records, catalog)

        print(
            f"[agent-usage-stats] host={host_id} sessions={len(records)} "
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
        sessions = load_sessions_from_dir(in_dir)
        md = render_report(sessions, catalog)
        if args.out:
            out_path = Path(args.out)
            out_path.parent.mkdir(parents=True, exist_ok=True)
            out_path.write_text(md, encoding="utf-8")
            print(f"[agent-usage-stats] merged report written to {out_path} ({len(sessions)} sessions)")
        else:
            print(md)
        return 0

    return 1


if __name__ == "__main__":
    raise SystemExit(main())
