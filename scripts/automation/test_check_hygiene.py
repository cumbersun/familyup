#!/usr/bin/env python3
"""Unit tests for scripts/automation/check-hygiene.py."""

from __future__ import annotations

import importlib.util
import pathlib
import subprocess
import tempfile
import unittest

SCRIPT_PATH = pathlib.Path(__file__).resolve().parent / "check-hygiene.py"
SPEC = importlib.util.spec_from_file_location("check_hygiene", SCRIPT_PATH)
assert SPEC and SPEC.loader
MOD = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MOD)


def git(repo: pathlib.Path, *args: str) -> None:
    subprocess.run(["git", "-C", str(repo), *args], check=True, capture_output=True, text=True)


class TestCheckHygiene(unittest.TestCase):
    def _init_repo(self) -> pathlib.Path:
        tmp = pathlib.Path(tempfile.mkdtemp(prefix="familyup-hygiene-"))
        self.addCleanup(lambda: subprocess.run(["rm", "-rf", str(tmp)], check=False))
        git(tmp, "init", "-q")
        git(tmp, "config", "user.email", "test@example.com")
        git(tmp, "config", "user.name", "Test")
        mig = tmp / "apps" / "backend" / "cmd" / "migrate" / "migrations"
        mig.mkdir(parents=True)
        (mig / "00001_init.sql").write_text("-- +goose Up\n", encoding="utf-8")
        (mig / "00002_auth.sql").write_text("-- +goose Up\n", encoding="utf-8")
        git(tmp, "add", ".")
        git(tmp, "commit", "-q", "-m", "init")
        return tmp

    def test_clean_repo_passes(self) -> None:
        repo = self._init_repo()
        self.assertEqual(MOD.check_migrations(repo), [])
        self.assertEqual(MOD.check_symlinks(repo, None, None), [])

    def test_duplicate_migration_detected(self) -> None:
        repo = self._init_repo()
        mig = repo / "apps" / "backend" / "cmd" / "migrate" / "migrations"
        (mig / "00002_dup.sql").write_text("-- +goose Up\n", encoding="utf-8")
        errs = MOD.check_migrations(repo)
        self.assertTrue(any("duplicate migration version 00002" in e for e in errs), errs)

    def test_gap_migration_detected(self) -> None:
        repo = self._init_repo()
        mig = repo / "apps" / "backend" / "cmd" / "migrate" / "migrations"
        (mig / "00004_skip.sql").write_text("-- +goose Up\n", encoding="utf-8")
        errs = MOD.check_migrations(repo)
        self.assertTrue(any("missing migration versions" in e for e in errs), errs)

    def test_symlink_in_diff_rejected(self) -> None:
        repo = self._init_repo()
        base = subprocess.check_output(["git", "-C", str(repo), "rev-parse", "HEAD"], text=True).strip()
        (repo / "link_nm").symlink_to("/tmp")
        git(repo, "add", "link_nm")
        git(repo, "commit", "-q", "-m", "add symlink")
        head = subprocess.check_output(["git", "-C", str(repo), "rev-parse", "HEAD"], text=True).strip()
        errs = MOD.check_symlinks(repo, base, head)
        self.assertTrue(any("symlink forbidden" in e for e in errs), errs)

    def test_secret_and_env_rejected(self) -> None:
        repo = self._init_repo()
        (repo / ".env").write_text("SECRET=1\n", encoding="utf-8")
        (repo / "leak.txt").write_text("token=" + "ghp_" + "a" * 36 + "\n", encoding="utf-8")
        errs = MOD.check_secrets_and_env(repo, [".env", "leak.txt"])
        self.assertEqual(len(errs), 2, errs)

    def test_broken_markdown_link_rejected(self) -> None:
        repo = self._init_repo()
        (repo / "README.md").write_text("See [missing](docs/nope.md)\n", encoding="utf-8")
        errs = MOD.check_markdown_links(repo, ["README.md"])
        self.assertEqual(len(errs), 1, errs)


if __name__ == "__main__":
    unittest.main()
