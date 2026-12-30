#!/usr/bin/env bash
set -euo pipefail
repo="${1:-.}"
git -C "$repo" rev-parse --show-toplevel
git -C "$repo" worktree list --porcelain
printf '\nActive use: unknown; audit git status and reachability before any authorized removal.\n'
