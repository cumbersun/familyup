---
name: pstack-control-cli
description: "Verify real CLI behavior with shell or PTY tools exposed by the host."
disable-model-invocation: true
---

# Control CLI

Read project-specific verification instructions. Use the real binary/entrypoint in an isolated temp directory or test fixture. Run the exact command with bounded time, capture stdout/stderr/exit status, and exercise errors and expected side effects. For interactive CLI use an exposed PTY or documented test harness; do not claim interaction if unsupported. Compare against acceptance criteria and report evidence; never run destructive or external-write commands without authorization.
