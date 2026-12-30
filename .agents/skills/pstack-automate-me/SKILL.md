---
name: pstack-automate-me
description: "Convert repeated user-authorized workflows into a durable project skill; preserve user control."
disable-model-invocation: true
---

Read [runtime contract](../pstack-mode/references/runtime.md) before using tools or changing state. Report missing dependencies or permissions; do not bypass them.

# Automate a recurring workflow

Read the runtime contract. Locate the existing user-selected mode or skill in .agents/skills, if any. Mine repeated decisions from this conversation, user-provided history and authorized project logs only. Group recurring triggers, actions, evidence, exceptions and failure behaviors. Distinguish user-confirmed habits from guesses.

Propose a compact skill with the trigger in description, explicit inputs/outputs, rules, phases, validation and safe fallbacks. Confirm important inferred preferences, target location and whether to change an existing skill. Use the host's skill-authoring capability if available, otherwise write standard SKILL.md with name/description, optional references/scripts, and real relative paths. Preserve existing user work; never edit plugin caches. Run structural checks and a representative scenario; use pstack-unslop on prose. Report the change, tests and unvalidated assumptions. Do not automatically commit or install globally.
