---
name: pstack-control-ui
description: "Verify real UI behavior with project drivers or available browser/device tools."
disable-model-invocation: true
---

# Control UI

Find the project-local verify-* skill and documented UI driver first; use the real development or test surface. Check permissions, launch command, base URL/device and test data. Exercise the relevant happy and failure paths, capture screenshot/trace or observable results, and compare to explicit expectations. Use an actual provided browser/device automation tool or documented project test harness; do not invent UI commands. If the required surface cannot be driven, run available tests and report live verification BLOCKED. Avoid production writes or exposing secrets.
