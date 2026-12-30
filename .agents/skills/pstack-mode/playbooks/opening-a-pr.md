### Opening a PR

Read [runtime contract](../references/runtime.md) before execution. When a step calls for a commit, push, PR, merge, external write, or persistent loop, execute it only within explicit authorization; otherwise keep local artifacts and report the next step. For delegated steps use native workers or declare the serial fallback. Never weaken an independent verification gate.

Use only for an explicitly authorized PR workflow. Otherwise finish with verified local changes and a report; do not commit, push or open a PR automatically.

If authorized and appropriate, work from an isolated git worktree off the agreed base, and keep unrelated work out of it. Rebase into small, landable commits. Read pstack-deslop before an authorized commit.

Title: `type(scope): subject`, naming a real symbol when one carries the change. Body: a one-minute briefing under 40 lines with these `##` headings in order, dropping empty ones: `## Why`, `## What changed`, `## Scope`, `## Tradeoffs` (only rejected alternatives a reviewer would otherwise ask about), `## Blast Radius`, `## Verification`.

Stack follow-ups by base branch. Open PRs in the user-requested state (ready only if authorized), through the exposed forge tool with the appropriate draft setting if supported. Otherwise use gh pr create (add --draft if requested), or the supported Origin CLI equivalent. Opening a PR does not start a babysit.
