### Autonomous run

Read [runtime contract](../references/runtime.md) before execution. When a step calls for a commit, push, PR, merge, external write, or persistent loop, execute it only within explicit authorization; otherwise keep local artifacts and report the next step. For delegated steps use native workers or declare the serial fallback. Never weaken an independent verification gate.

**You own the exit condition. Define done, then drive to it without stopping.**

1. State the exit condition as a checkable predicate before the first iteration (tests green, repro fixed, all N PRs merged, pixel-diff zero).
2. Read ../references/runtime.md. Use bounded in-session iterations and available native wait/poll tools. Define a progress limit and checkpoint after each iteration. Use a persistent scheduler only if the host supports it and the user expressly authorizes it; otherwise report that this run cannot wake after exit.
3. Each iteration makes the smallest change the evidence justifies, verifies it against the predicate, commits if explicitly authorized and it advanced, discards changes that didn't help. Belt-and-suspenders that "might help" gets reverted, not left to ride.
   Sequence the work via the **principle-sequence-verifiable-units** skill, verifying each unit before the next instead of batching checks at the end.
4. Mid-run discoveries that support the goal are yours. Address broken skills, related bugs, flaky verifiers, review noise, tooling failures, orphaned follow-ups, and fixable drift yourself via pstack-mode. Keep out-of-scope work in a follow-up list, unless separately authorized. Do not park reversible work for the human. Surface only irreversible actions, genuine product or preference calls no experiment can settle, or a real dead end. Keep the predicate as the main drive, and return to it after each side fix.
5. Checkpoint every iteration via the **pstack-show-me-your-work** skill, a row for what changed and whether the predicate moved.
6. Stop when the predicate is met. At a plateau, pivot and retry within the agreed progress limit; checkpoint and report a genuine dead end. Surface a genuine dead end rather than spinning, and never relax the predicate to declare victory.

**Reply:** the exit condition, iterations run, what landed, what was discarded, final predicate state.
