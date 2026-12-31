#!/usr/bin/env python3
"""FamilyUp CI hygiene, privacy, symlink, migration-sequence, and link guard."""

from __future__ import annotations

import argparse
import pathlib
import re
import subprocess
import sys

MIGRATION_RE = re.compile(r"^(\d{5})_[a-z0-9_]+\.sql$")
MD_LINK_RE = re.compile(r"\[[^\]]*\]\(([^)]+)\)")

SECRET_PATTERNS: list[tuple[str, re.Pattern[str]]] = [
    ("GitHub classic/fine-grained token", re.compile(r"\b(?:gh[pousr]_[A-Za-z0-9_]{20,}|github_pat_[A-Za-z0-9_]{20,})\b")),
    ("NVIDIA API key", re.compile(r"\bnvapi-[A-Za-z0-9_-]{20,}\b")),
    ("OpenAI-style secret key", re.compile(r"\bsk-(?:proj-)?[A-Za-z0-9_-]{24,}\b")),
    ("Private key PEM block", re.compile(r"-----BEGIN (?:RSA |EC |OPENSSH |DSA )?PRIVATE KEY-----")),
    ("Lark webhook URL", re.compile(r"https://open\.(?:larksuite|feishu)\.cn/open-apis/bot/v2/hook/[A-Za-z0-9-]+|https://open\.larksuite\.com/open-apis/bot/v2/hook/[A-Za-z0-9-]+")),
]

FORBIDDEN_ENV_RE = re.compile(r"(^|/)\.env(?:\..+)?$")
ALLOWED_ENV_SUFFIXES = (".example", ".sample", ".template")

SKIP_SCAN_SUFFIXES = {".png", ".jpg", ".jpeg", ".webp", ".gif", ".ico", ".pdf", ".woff", ".woff2"}

# Exact path + exact fictional test-fixture string allowlist (never weaken global secret patterns).
APPROVED_TEST_LITERALS: dict[str, set[str]] = {
    "apps/backend/internal/llm/llm_test.go": {
        "nvapi-fictional-secret-key",
        "nvapi-SUPER-SECRET-NEVER-LEAK-987654",
    },
}


def git_lines(repo: pathlib.Path, args: list[str]) -> list[str]:
    proc = subprocess.run(["git", "-C", str(repo), *args], capture_output=True, text=True)
    if proc.returncode != 0:
        raise RuntimeError(f"git {' '.join(args)} failed: {proc.stderr.strip()}")
    return [line for line in proc.stdout.splitlines() if line]


def check_symlinks(repo: pathlib.Path, base: str | None, head: str | None) -> list[str]:
    errors: list[str] = []
    if base and head:
        lines = git_lines(repo, ["diff", "--raw", "--no-renames", f"{base}..{head}"])
        for line in lines:
            # :oldmode newmode oldsha newsha status\tpath
            parts = line.split("\t", 1)
            if len(parts) != 2:
                continue
            meta, path = parts[0].split(), parts[1]
            if len(meta) >= 5 and meta[1] == "120000" and meta[4] != "D":
                errors.append(f"symlink forbidden in PR diff (mode 120000): {path}")
    else:
        for line in git_lines(repo, ["ls-files", "-s"]):
            parts = line.split("\t", 1)
            if len(parts) != 2:
                continue
            mode = parts[0].split()[0]
            if mode == "120000":
                errors.append(f"tracked symlink forbidden (mode 120000): {parts[1]}")
    return errors


def check_migrations(repo: pathlib.Path) -> list[str]:
    mig_dir = repo / "apps" / "backend" / "cmd" / "migrate" / "migrations"
    if not mig_dir.is_dir():
        return [f"missing migrations directory: {mig_dir}"]
    seen: dict[int, list[str]] = {}
    errors: list[str] = []
    for entry in sorted(mig_dir.iterdir()):
        if not entry.is_file() or entry.suffix != ".sql":
            continue
        m = MIGRATION_RE.match(entry.name)
        if not m:
            errors.append(f"invalid migration filename (expected NNNNN_desc.sql): {entry.name}")
            continue
        num = int(m.group(1))
        seen.setdefault(num, []).append(entry.name)
    for num, files in sorted(seen.items()):
        if len(files) > 1:
            errors.append(f"duplicate migration version {num:05d}: {', '.join(files)}")
    if seen:
        max_num = max(seen)
        expected = set(range(1, max_num + 1))
        missing = sorted(expected - set(seen))
        if missing:
            errors.append("missing migration versions in sequence: " + ", ".join(f"{n:05d}" for n in missing))
    return errors


def check_secrets_and_env(repo: pathlib.Path, paths: list[str]) -> list[str]:
    errors: list[str] = []
    for rel in paths:
        if FORBIDDEN_ENV_RE.search(rel) and not rel.endswith(ALLOWED_ENV_SUFFIXES):
            errors.append(f"environment secret file must not be committed: {rel}")
            continue
        full = repo / rel
        if not full.is_file() or full.is_symlink():
            continue
        if full.suffix.lower() in SKIP_SCAN_SUFFIXES:
            continue
        if rel in {"scripts/automation/check-hygiene.py", "scripts/automation/test_check_hygiene.py"}:
            continue
        try:
            text = full.read_text(encoding="utf-8", errors="ignore")
        except OSError:
            continue
        allowed_literals = APPROVED_TEST_LITERALS.get(rel, set())
        for lineno, line in enumerate(text.splitlines(), 1):
            for label, pattern in SECRET_PATTERNS:
                for match in pattern.finditer(line):
                    if match.group(0) in allowed_literals:
                        continue
                    errors.append(f"possible {label} in {rel}:{lineno}")
    return errors


def check_markdown_links(repo: pathlib.Path, paths: list[str]) -> list[str]:
    errors: list[str] = []
    for rel in paths:
        if not rel.endswith(".md"):
            continue
        full = repo / rel
        if not full.is_file():
            continue
        text = full.read_text(encoding="utf-8", errors="ignore")
        in_fence = False
        for lineno, line in enumerate(text.splitlines(), 1):
            if line.lstrip().startswith(("```", "~~~")):
                in_fence = not in_fence
                continue
            if in_fence:
                continue
            for match in MD_LINK_RE.finditer(line):
                target = match.group(1).strip()
                if not target or target.startswith(("#", "http://", "https://", "mailto:", "file://")):
                    continue
                target_path = target.split("#", 1)[0].split("?", 1)[0]
                if not target_path:
                    continue
                resolved = (full.parent / target_path).resolve()
                if not resolved.exists():
                    errors.append(f"broken relative link in {rel}:{lineno} -> {target}")
    return errors


def changed_files(repo: pathlib.Path, base: str | None, head: str | None) -> list[str]:
    if base and head:
        return git_lines(repo, ["diff", "--name-only", "--diff-filter=ACMR", f"{base}..{head}"])
    return git_lines(repo, ["ls-files"])


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", default=".", help="Path to git repository root")
    parser.add_argument("--base", default=None, help="Base commit SHA for PR diff checks")
    parser.add_argument("--head", default=None, help="Head commit SHA for PR diff checks")
    args = parser.parse_args()

    repo = pathlib.Path(args.repo).resolve()
    paths = changed_files(repo, args.base, args.head)

    errors: list[str] = []
    errors.extend(check_symlinks(repo, args.base, args.head))
    errors.extend(check_migrations(repo))
    errors.extend(check_secrets_and_env(repo, paths))
    errors.extend(check_markdown_links(repo, paths))

    if errors:
        for err in errors:
            print(f"HYGIENE FAIL: {err}", file=sys.stderr)
        return 1
    print(f"HYGIENE PASS: checked {len(paths)} files, migrations sequence, symlinks, and links.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
