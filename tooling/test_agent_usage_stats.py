#!/usr/bin/env python3
"""Unit tests for tooling/agent-usage-stats.py."""

from __future__ import annotations

import importlib.util
import json
import sqlite3
import sys
import tempfile
import unittest
from pathlib import Path

MODULE_PATH = Path(__file__).resolve().parent / "agent-usage-stats.py"
SPEC = importlib.util.spec_from_file_location("agent_usage_stats", MODULE_PATH)
assert SPEC and SPEC.loader
MOD = importlib.util.module_from_spec(SPEC)
sys.modules[SPEC.name] = MOD
SPEC.loader.exec_module(MOD)


def make_fake_repo(base: Path) -> Path:
    repo = base / "familyup"
    (repo / ".agents" / "skills" / "familyup-issue").mkdir(parents=True)
    (repo / ".agents" / "skills" / "familyup-issue" / "SKILL.md").write_text("# issue\n")
    (repo / ".agents" / "skills" / "familyup-verify").mkdir(parents=True)
    (repo / ".agents" / "skills" / "familyup-verify" / "SKILL.md").write_text("# verify\n")
    (repo / ".agents" / "skills" / "pstack-tdd").mkdir(parents=True)
    (repo / ".agents" / "skills" / "pstack-tdd" / "SKILL.md").write_text("# tdd\n")
    (repo / ".agents" / "rules").mkdir(parents=True)
    (repo / ".agents" / "rules" / "backend-rule.md").write_text("# backend\n")
    (repo / ".agents" / "workflows").mkdir(parents=True)
    (repo / ".agents" / "workflows" / "issue-lifecycle.md").write_text("# lifecycle\n")
    return repo


class AgentUsageStatsTests(unittest.TestCase):
    def test_sanitize_host_id_blocks_path_traversal(self) -> None:
        self.assertEqual(MOD.sanitize_host_id(".."), "unknown-host")
        self.assertEqual(MOD.sanitize_host_id("."), "unknown-host")
        self.assertEqual(MOD.sanitize_host_id("../escape"), "escape")
        self.assertEqual(MOD.sanitize_host_id("  ...  "), "unknown-host")
        self.assertEqual(MOD.sanitize_host_id("macbook-pro_01"), "macbook-pro_01")

    def test_since_parsing_handles_millis_timezones_and_empty_ts(self) -> None:
        since_dt = MOD.parse_since("2026-12-30")
        assert since_dt is not None
        # Fractional seconds and +00:00 at or after midnight UTC must pass
        self.assertTrue(MOD.passes_since_filter("2026-12-30T00:00:00.500Z", since_dt))
        self.assertTrue(MOD.passes_since_filter("2026-12-30T00:00:00+00:00", since_dt))
        # 2026-12-30T01:00:00+08:00 == 2026-12-29T17:00:00Z -> must be filtered out
        self.assertFalse(MOD.passes_since_filter("2026-12-30T01:00:00+08:00", since_dt))
        # Missing/empty timestamp must NOT bypass --since
        self.assertFalse(MOD.passes_since_filter("", since_dt))
        # Invalid --since must raise ValueError
        with self.assertRaises(ValueError):
            MOD.parse_since("2026/12/30")

    def test_shell_command_filtering_rejects_non_read_commands(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            repo = make_fake_repo(Path(tmp))
            catalog = MOD.discover_catalog(repo)

            self.assertEqual(
                MOD.extract_assets_from_shell_command(
                    "ls -la .agents/skills/familyup-issue", catalog
                ),
                set(),
            )
            self.assertEqual(
                MOD.extract_assets_from_shell_command(
                    "git add .agents/rules/backend-rule.md && git diff .agents/rules/backend-rule.md",
                    catalog,
                ),
                set(),
            )
            self.assertEqual(
                MOD.extract_assets_from_shell_command(
                    "rm -f .agents/skills/pstack-tdd/SKILL.md; echo .agents/workflows/issue-lifecycle.md",
                    catalog,
                ),
                set(),
            )
            self.assertEqual(
                MOD.extract_assets_from_shell_command(
                    "ls .agents/skills/familyup-issue && cat .agents/skills/familyup-verify/SKILL.md",
                    catalog,
                ),
                {("skill", "familyup-verify")},
            )

    def test_empty_catalog_enforces_strict_whitelist(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            empty_repo = Path(tmp) / "empty"
            empty_repo.mkdir()
            catalog = MOD.discover_catalog(empty_repo)
            self.assertTrue(catalog.is_empty())
            self.assertEqual(
                MOD.extract_assets_from_path_text(".agents/skills/secret-leak/SKILL.md", catalog),
                set(),
            )

    def test_path_matches_repo_avoids_parent_dir_false_positive(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            repo = make_fake_repo(Path(tmp))
            catalog = MOD.discover_catalog(repo)
            self.assertTrue(MOD.path_matches_repo(str(repo), catalog))
            self.assertTrue(MOD.path_matches_repo(str(repo / "apps" / "mobile"), catalog))
            self.assertTrue(MOD.path_matches_repo("/other/worktree/familyup", catalog))
            self.assertFalse(MOD.path_matches_repo("/home/familyup/other-repo", catalog))

    def test_path_matches_multica_uuid_worktree(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            repo = make_fake_repo(root)
            catalog = MOD.discover_catalog(repo)
            # Simulated MultiCA UUID worktree whose .git remote points to familyup
            wt_match = root / ".worktrees" / ".repos" / "daec01a1-786c-478d" / "issue-1"
            (wt_match / ".git").mkdir(parents=True)
            (wt_match / ".git" / "config").write_text(
                '[remote "origin"]\n\turl = https://github.com/cumbersun/familyup.git\n',
                encoding="utf-8",
            )
            # Simulated MultiCA UUID worktree belonging to shiphelm (must NOT match)
            wt_other = root / ".worktrees" / ".repos" / "5d847efc-f9f7-4c5d" / "issue-2"
            (wt_other / ".git").mkdir(parents=True)
            (wt_other / ".git" / "config").write_text(
                '[remote "origin"]\n\turl = https://github.com/cumbersun/shiphelm.git\n',
                encoding="utf-8",
            )
            self.assertTrue(MOD.path_matches_repo(str(wt_match), catalog))
            self.assertTrue(MOD._text_references_repo(f"working in {wt_match}/apps/backend", catalog))
            self.assertFalse(MOD.path_matches_repo(str(wt_other), catalog))
            self.assertFalse(MOD._text_references_repo(f"working in {wt_other}/apps/backend", catalog))

    def test_codex_tool_dispatch_and_injected_block_stripping(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            repo = make_fake_repo(root)
            catalog = MOD.discover_catalog(repo)
            matcher = MOD.build_mention_matcher(catalog)

            codex_dir = root / "codex_sessions"
            codex_dir.mkdir()
            (codex_dir / "s1.jsonl").write_text(
                "\n".join(
                    [
                        "null",
                        "not-json",
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:00:00.250Z",
                                "type": "session_meta",
                                "payload": {"session_id": "codex-neg", "cwd": str(repo)},
                            }
                        ),
                        # spawn_agent referencing a skill must NOT count as read_assets
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:00:05Z",
                                "type": "response_item",
                                "payload": {
                                    "type": "function_call",
                                    "name": "spawn_agent",
                                    "arguments": json.dumps(
                                        {"prompt": "禁止读取 .agents/skills/pstack-tdd/SKILL.md"}
                                    ),
                                },
                            }
                        ),
                        # apply_patch modifying a rule must NOT count as read_assets
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:00:06Z",
                                "type": "response_item",
                                "payload": {
                                    "type": "custom_tool_call",
                                    "name": "apply_patch",
                                    "input": "*** Update File: .agents/rules/backend-rule.md\n",
                                },
                            }
                        ),
                        # JSON-wrapped shell ls command must NOT count as read_assets
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:00:07Z",
                                "type": "response_item",
                                "payload": {
                                    "type": "function_call",
                                    "name": "exec_command",
                                    "arguments": json.dumps(
                                        {"cmd": "ls .agents/skills/familyup-issue"}
                                    ),
                                },
                            }
                        ),
                        # Actual cat read MUST count as read_assets
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:00:08Z",
                                "type": "response_item",
                                "payload": {
                                    "type": "function_call",
                                    "name": "exec_command",
                                    "arguments": json.dumps(
                                        {"cmd": "cat .agents/skills/familyup-verify/SKILL.md"}
                                    ),
                                },
                            }
                        ),
                        # Injected <skills> block in user message must NOT inflate mentions
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:00:09Z",
                                "type": "response_item",
                                "payload": {
                                    "type": "message",
                                    "role": "user",
                                    "content": [
                                        {
                                            "text": "<skills>familyup-issue backend-rule</skills>\n帮我跑一下测试"
                                        }
                                    ],
                                },
                            }
                        ),
                    ]
                )
                + "\n"
            )

            recs = MOD.collect_codex(
                catalog, matcher, "host-a", codex_dir, MOD.parse_since("2026-12-30")
            )
            self.assertEqual(len(recs), 1)
            self.assertEqual(recs[0].read_assets, {("skill", "familyup-verify")})
            self.assertEqual(recs[0].mentioned_assets, {("skill", "pstack-tdd")})
            self.assertTrue(recs[0].used_subagent)

    def test_codex_subagent_with_shared_session_id_stays_distinct(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            repo = make_fake_repo(root)
            catalog = MOD.discover_catalog(repo)
            matcher = MOD.build_mention_matcher(catalog)

            codex_dir = root / "codex_sessions"
            codex_dir.mkdir()
            (codex_dir / "parent.jsonl").write_text(
                json.dumps(
                    {
                        "timestamp": "2026-12-30T10:00:00Z",
                        "type": "session_meta",
                        "payload": {"session_id": "shared-sess", "id": "thread-parent", "cwd": str(repo)},
                    }
                )
                + "\n"
            )
            (codex_dir / "child.jsonl").write_text(
                "\n".join(
                    [
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:01:00Z",
                                "type": "session_meta",
                                "payload": {
                                    "session_id": "shared-sess",
                                    "id": "thread-child",
                                    "cwd": str(repo),
                                    "source": {"subagent": {"thread_spawn": {"depth": 1}}},
                                },
                            }
                        ),
                        # Second session_meta carrying parent thread id must NOT overwrite child id
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:01:00Z",
                                "type": "session_meta",
                                "payload": {
                                    "session_id": "shared-sess",
                                    "id": "thread-parent",
                                    "cwd": str(repo),
                                },
                            }
                        ),
                    ]
                )
                + "\n"
            )
            recs = MOD.collect_codex(catalog, matcher, "host-a", codex_dir, None)
            deduped = MOD.deduplicate_records(recs)
            self.assertEqual(len(deduped), 2)
            self.assertEqual(sum(1 for r in deduped if r.is_subagent), 1)

    def test_opencode_corrupt_db_degrades_gracefully(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            repo = make_fake_repo(root)
            catalog = MOD.discover_catalog(repo)
            matcher = MOD.build_mention_matcher(catalog)

            bad_db = root / "bad?db#1.db"
            bad_db.write_text("not a sqlite file")
            recs = MOD.collect_opencode(catalog, matcher, "host-a", bad_db, None)
            self.assertEqual(recs, [])

    def test_collects_all_clients_dedups_and_merges_hosts_via_cli(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            repo = make_fake_repo(root)

            # 1. Codex fixture
            codex_dir = root / "codex_sessions" / "2026" / "12"
            codex_dir.mkdir(parents=True)
            (codex_dir / "s1.jsonl").write_text(
                "\n".join(
                    [
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:00:00Z",
                                "type": "session_meta",
                                "payload": {"session_id": "codex-1", "cwd": str(repo)},
                            }
                        ),
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:00:05Z",
                                "type": "response_item",
                                "payload": {
                                    "type": "custom_tool_call",
                                    "name": "exec",
                                    "input": "cat .agents/skills/familyup-verify/SKILL.md && cat .agents/rules/backend-rule.md",
                                },
                            }
                        ),
                    ]
                )
                + "\n"
            )

            # 2. Antigravity fixture
            ag_logs = root / "ag_brain" / "conv-abc" / ".system_generated" / "logs"
            ag_logs.mkdir(parents=True)
            (ag_logs / "transcript.jsonl").write_text(
                "\n".join(
                    [
                        json.dumps(
                            {
                                "type": "USER_INPUT",
                                "created_at": "2026-12-30T11:00:00Z",
                                "content": "用 familyup-issue 处理 #12",
                            }
                        ),
                        json.dumps(
                            {
                                "type": "PLANNER_RESPONSE",
                                "created_at": "2026-12-30T11:00:02Z",
                                "tool_calls": [
                                    {
                                        "name": "read_file",
                                        "args": {
                                            "Path": json.dumps(
                                                str(repo / ".agents/skills/familyup-issue/SKILL.md")
                                            )
                                        },
                                    },
                                    {
                                        "name": "invoke_subagent",
                                        "args": {"Prompt": "verify"},
                                    },
                                ],
                            }
                        ),
                    ]
                )
                + "\n"
            )

            # 3. OpenCode SQLite fixture (with subagent parent_id and bash/skill/read/text parts)
            oc_db = root / "opencode.db"
            conn = sqlite3.connect(oc_db)
            conn.execute(
                "CREATE TABLE session (id TEXT PRIMARY KEY, directory TEXT, parent_id TEXT, time_created INTEGER)"
            )
            conn.execute(
                "CREATE TABLE part (id TEXT PRIMARY KEY, session_id TEXT, data TEXT)"
            )
            conn.execute(
                "INSERT INTO session VALUES (?, ?, ?, ?)",
                ("ses_1", str(repo), None, 1798628400000),
            )
            conn.execute(
                "INSERT INTO session VALUES (?, ?, ?, ?)",
                ("ses_sub", str(repo), "ses_1", 1798628410000),
            )
            conn.execute(
                "INSERT INTO part VALUES (?, ?, ?)",
                (
                    "p1",
                    "ses_1",
                    json.dumps(
                        {
                            "type": "tool",
                            "tool": "skill",
                            "state": {"input": {"name": "familyup-issue"}, "output": "HUGE" * 1000},
                        }
                    ),
                ),
            )
            conn.execute(
                "INSERT INTO part VALUES (?, ?, ?)",
                (
                    "p2",
                    "ses_1",
                    json.dumps(
                        {
                            "type": "tool",
                            "tool": "read",
                            "state": {
                                "input": {
                                    "filePath": str(repo / ".agents/workflows/issue-lifecycle.md")
                                }
                            },
                        }
                    ),
                ),
            )
            conn.execute(
                "INSERT INTO part VALUES (?, ?, ?)",
                (
                    "p3",
                    "ses_sub",
                    json.dumps(
                        {
                            "type": "tool",
                            "tool": "bash",
                            "state": {
                                "input": {"command": "cat .agents/rules/backend-rule.md"}
                            },
                        }
                    ),
                ),
            )
            conn.commit()
            conn.close()

            out_dir = root / "stats"
            # Host A: codex + antigravity (pass duplicate --antigravity-dir to test dedup)
            rc_a = MOD.main(
                [
                    "collect",
                    "--repo",
                    str(repo),
                    "--host",
                    "host-a",
                    "--out-dir",
                    str(out_dir),
                    "--clients",
                    "codex,antigravity",
                    "--codex-dir",
                    str(root / "codex_sessions"),
                    "--antigravity-dir",
                    str(root / "ag_brain"),
                    "--antigravity-dir",
                    str(root / "ag_brain"),
                ]
            )
            self.assertEqual(rc_a, 0)

            # Host B: opencode
            rc_b = MOD.main(
                [
                    "collect",
                    "--repo",
                    str(repo),
                    "--host",
                    "host-b",
                    "--out-dir",
                    str(out_dir),
                    "--clients",
                    "opencode",
                    "--opencode-db",
                    str(oc_db),
                ]
            )
            self.assertEqual(rc_b, 0)

            # Inject a corrupt line into host-b/sessions.jsonl to verify resilient loading
            with (out_dir / "host-b" / "sessions.jsonl").open("a", encoding="utf-8") as fh:
                fh.write("{corrupt-json\n")
                fh.write("[]\n")

            merged_out = root / "merged.md"
            rc_r = MOD.main(
                [
                    "report",
                    "--repo",
                    str(repo),
                    "--in-dir",
                    str(out_dir),
                    "--out",
                    str(merged_out),
                ]
            )
            self.assertEqual(rc_r, 0)

            md = merged_out.read_text(encoding="utf-8")
            self.assertIn("`host-a`", md)
            self.assertIn("`host-b`", md)
            self.assertIn("统计会话总数: **4**（主会话: **3**，子会话: **1**", md)
            self.assertIn("`familyup-issue` | 2 |", md)
            self.assertIn("`pstack-tdd`", md)

            # Ensure no prompt text leaks into events.jsonl
            events_text = (out_dir / "host-a" / "events.jsonl").read_text(encoding="utf-8")
            self.assertNotIn("处理 #12", events_text)

            # CLI validation rejects unknown clients and missing --in-dir
            self.assertEqual(MOD.main(["collect", "--repo", str(repo), "--clients", "codx"]), 2)
            self.assertEqual(
                MOD.main(["report", "--repo", str(repo), "--in-dir", str(root / "nope")]), 2
            )


if __name__ == "__main__":
    unittest.main()
