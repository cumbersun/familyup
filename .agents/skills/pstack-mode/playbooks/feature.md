### Feature

Read [runtime contract](../references/runtime.md) before execution. When a step calls for a commit, push, PR, merge, external write, or persistent loop, execute it only within explicit authorization; otherwise keep local artifacts and report the next step. For delegated steps use native workers or declare the serial fallback. Never weaken an independent verification gate.

**You own the design. Plan, review, verify.** Delegate implementation. Stay in the lead.

1. Trace the affected subsystem.
2. `pstack-architect` for the shape.
3. Write the throughput checkpoint as four todo items. A dimension that genuinely does not apply (single file, no fan-out) keeps its item with `n/a: <reason>` rather than being dropped:
   - **Blocking first steps.** Gates run before fan-out.
   - **Independent workstreams.** Disjoint files, services, or layers parallelize. Shared writes serialize.
   - **Shared mutable state.** Default to splitting the target (the **principle-separate-before-serializing-shared-state** skill). Serialize only for real invariants.
   - **Smallest safe decomposition.** If one worker is best, name why.
4. Delegate code-writing to a subagent with a specific scope (file paths, named data shape and its organizing structure per **principle-model-the-domain**, a state machine over scattered booleans, a table/registry over branching, a typed model over repeated shape assumptions, chosen before the delegate writes logic, and success criteria).  When the implementation admits multiple valid shapes (error handling, abstraction layer, test structure), delegate via the **pstack-arena** skill instead so the runners surface the alternatives and the cross-judge guards the pick. When native independent candidates cannot run, record the comparison as unavailable and continue local implementation if that satisfies the user scope; do not claim review separation. No "standing by" reply that waits on a nested agent. Surgical edits, re-ground against the source for upstream-derived files. Port shared-primitive improvements to all consumers and verify each. Commit only when authorized.
5. Verify on the matching surface. "Inconclusive" or wrong-surface is not a pass. Flag it.
6. Rebase into small, ordered commits. Stack follow-ups.
   Use the **principle-sequence-verifiable-units** skill, building, verifying, and committing each small unit before the next.
7. If the design is contested, `pstack-interrogate` before shipping.
8. Run **Opening a PR**.

Code-coupled work (one feature, one migration) goes to a single owner with the checkpoint inline. The parent fans out where native nesting is unavailable; the owner otherwise works within its assigned scope. Parent-level fan-out is for slices that produce independent artifacts (audits, cross-subsystem investigations, competing experiments). Rewrite the checkpoint at phase boundaries. Spawn a fresh owner rather than chaining interrupts.

**Reply:** what you built, what you chose and why, the throughput checkpoint, open decisions. Tables for design alternatives.
