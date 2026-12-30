### Worktree cleanup

Read [runtime contract](../references/runtime.md) before execution. When a step calls for a commit, push, PR, merge, external write, or persistent loop, execute it only within explicit authorization; otherwise keep local artifacts and report the next step. For delegated steps use native workers or declare the serial fallback. Never weaken an independent verification gate.

Read ../references/runtime.md. Audit first; do not delete any worktree automatically. Run the bundled scripts/worktree-audit.sh from a known repository; it lists registered worktrees without modifying them. Check each intended target's exact path, branch/head, git status (including untracked files), and whether its commits are reachable from the agreed base. Active-use status is unknown unless independently confirmed. A clean worktree is not proof it is unused.

Present candidates and reasons; keep unfamiliar, dirty, unmerged, locked or possibly active worktrees. Only remove an exact user-approved clean, inactive, redundant worktree via git worktree remove <path> without --force. Do not delete branches, simulators, caches, or unrelated files. Report before/after worktree lists and any skips. Never run git clean, reset --hard, rm -rf or prune as a shortcut.
