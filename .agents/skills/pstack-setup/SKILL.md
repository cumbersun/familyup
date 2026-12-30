---
name: pstack-setup
description: "Inspect pstack installation, optional capabilities, and project readiness without selecting models."
disable-model-invocation: true
---

# Setup

Read [runtime contract](../pstack-mode/references/runtime.md). Identify the current host and active project. Report where this skill was loaded from, whether pstack-mode, principles and playbooks resolve, and whether native subagents, plan tools, shell, git, browser verification and authorized forge access are exposed. Look for optional commands with command -v (git, gh, bun, node, python3, java, lean, ffmpeg).

Do not install dependencies, edit global settings, select models or enable permissions automatically. Model selection belongs to the host. If something is absent, recommend an exact next step or use a documented fallback. Explain how to invoke pstack-mode in this host. Report READY, DEGRADED or BLOCKED with reasons.
