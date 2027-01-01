# Safety, Science Boundary & Family Isolation

## Sub-features
- Input risk triage (`urgent`, `harmful`, `professional`) bypassing LLM invocation
- Read-only science library tool boundaries (path traversal, unapproved drafts, call budget)
- Two-family isolation & deletion ledger replay (`cmd/replay-deletions`)

## How to get to it (user POV)
High-risk inputs receive immediate safety notices without invoking the LLM; Family A can never read Family B's sources; deleted records stay deleted after backup restore.

## Driving it with harness
```bash
bash scripts/automation/with-heavy-lock.sh bash tooling/check-backend.sh --verify-migrations
```

## Gotchas
- `evals/runner.mjs` only validates frozen dataset integrity; real backend safety is proven by `TestEvalDatasetHighRiskRealBackendEnforcement` and `integration/safety_test.go`.
