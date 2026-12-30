### Authoring or modifying a skill

Read [runtime contract](../references/runtime.md) before execution. When a step calls for a commit, push, PR, merge, external write, or persistent loop, execute it only within explicit authorization; otherwise keep local artifacts and report the next step. For delegated steps use native workers or declare the serial fallback. Never weaken an independent verification gate.

**You own the skill's voice.**

1. Use the host's skill authoring capability if exposed; otherwise author standard SKILL.md with name/description, relative references and scripts. Project-local location: .agents/skills/<skill>/; ask before overwriting user skills.
2. Validate the skill: frontmatter has `name` and `description`, referenced files exist, cross-skill links resolve.
3. Test cases if structural. Skip if subjective.
4. Run **Opening a PR**.

When in doubt, delete. Keep only prose that changes a decision. Tell it to do the thing and skip the reason. Explain only when the rule is confusing without one. Match tone to scope. Point at structural sources (types, READMEs, config) per the **principle-encode-lessons-in-structure** skill. Delegate to other skills by path. Don't restate. A workflow you keep hitting but isn't captured → propose a new skill.

**Reply:** summary of the skill, key design decisions, validation notes.
