---
name: pstack-deslop
description: "Remove AI code slop in the scoped diff without broad rewrites."
disable-model-invocation: true
---

# Deslop

Inspect the scoped diff against the agreed base. Remove unnecessary narration, defensive layers that do not protect a real boundary, needless any casts, duplicated branches and style inconsistencies. Preserve behavior, legal/public API comments and runtime/security protections. Use the smallest edit and run relevant checks. Report specific changes and evidence.
