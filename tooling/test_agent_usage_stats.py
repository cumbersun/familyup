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
    def test_collects_codex_antigravity_opencode_and_merges_hosts(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            repo = make_fake_repo(root)
            catalog = MOD.discover_catalog(repo)
            patterns = MOD.build_mention_patterns(catalog)

            # 1. Codex fixture (one matching repo, one unrelated repo)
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
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:00:10Z",
                                "type": "response_item",
                                "payload": {
                                    "type": "function_call",
                                    "name": "spawn_agent",
                                    "arguments": "{}",
                                },
                            }
                        ),
                        json.dumps(
                            {
                                "timestamp": "2026-12-30T10:00:12Z",
                                "type": "response_item",
                                "payload": {
                                    "type": "message",
                                    "role": "assistant",
                                    "content": [{"text": "按 familyup-issue 流程继续"}],
                                },
                            }
                        ),
                    ]
                )
                + "\n"
            )
            (codex_dir / "other.jsonl").write_text(
                json.dumps(
                    {
                        "timestamp": "2026-12-30T10:00:00Z",
                        "type": "session_meta",
                        "payload": {"session_id": "other-1", "cwd": str(root / "other-project")},
                    }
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

            # 3. OpenCode SQLite fixture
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
                ("ses_other", str(root / "other"), None, 1798628400000),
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
                            "state": {"input": {"name": "familyup-issue"}},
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
            conn.commit()
            conn.close()

            codex_recs = MOD.collect_codex(catalog, patterns, "host-a", root / "codex_sessions", None)
            ag_recs = MOD.collect_antigravity(catalog, patterns, "host-a", [root / "ag_brain"], None)
            oc_recs = MOD.collect_opencode(catalog, patterns, "host-b", oc_db, None)

            self.assertEqual(len(codex_recs), 1)
            self.assertEqual(
                codex_recs[0].read_assets,
                {("skill", "familyup-verify"), ("rule", "backend-rule")},
            )
            self.assertIn(("skill", "familyup-issue"), codex_recs[0].mentioned_assets)
            self.assertTrue(codex_recs[0].used_subagent)

            self.assertEqual(len(ag_recs), 1)
            self.assertEqual(ag_recs[0].read_assets, {("skill", "familyup-issue")})
            self.assertTrue(ag_recs[0].used_subagent)

            self.assertEqual(len(oc_recs), 1)
            self.assertEqual(
                oc_recs[0].read_assets,
                {("skill", "familyup-issue"), ("workflow", "issue-lifecycle")},
            )

            # Write per-host isolated dirs and merge
            out_dir = root / "stats"
            MOD.write_host_outputs(out_dir, "host-a", codex_recs + ag_recs, catalog)
            MOD.write_host_outputs(out_dir, "host-b", oc_recs, catalog)

            merged = MOD.load_sessions_from_dir(out_dir)
            self.assertEqual(len(merged), 3)

            md = MOD.render_report(merged, catalog)
            self.assertIn("`host-a`", md)
            self.assertIn("`host-b`", md)
            self.assertIn("`familyup-issue` | 2 |", md)
            self.assertIn("`pstack-tdd`", md)  # listed under zero-hit

            # Ensure no prompt text leaks into events.jsonl
            events_text = (out_dir / "host-a" / "events.jsonl").read_text(encoding="utf-8")
            self.assertNotIn("处理 #12", events_text)
            self.assertNotIn("按 familyup-issue", events_text)


if __name__ == "__main__":
    unittest.main()
