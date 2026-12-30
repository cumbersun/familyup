---
name: pstack-recall
description: "Resume relevant decisions from authorized workspace history and evidence."
disable-model-invocation: true
---

Read [runtime contract](../pstack-mode/references/runtime.md) before using tools or changing state. Report missing dependencies or permissions; do not bypass them.

# Recall

Read the runtime contract. Establish scope and intent: one prior task routes to ../pstack-mode/playbooks/session-pickup.md; recurring user preferences route to pstack-automate-me. Use only conversation history available to this session, user-provided exports, repo-local decision logs and Git history authorized for this workspace. Do not search system-wide chat/session stores or access unrelated projects. For long authorized inputs, use an independent native worker if available, or summarize in chunks.

Extract relevant decisions, constraints, evidence paths, open work and contradictions. Separate user-confirmed facts from inferred preferences. Check current repo state against the trail; a prior report is not current proof. If a requested history is unavailable, ask for the export or proceed using clearly labeled repo evidence. Do not invent memories.
