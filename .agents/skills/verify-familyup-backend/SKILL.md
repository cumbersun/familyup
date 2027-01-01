---
name: verify-familyup-backend
description: Headless end-to-end verification skill for FamilyUp Go backend (cmd/api, cmd/worker, cmd/migrate, PostgreSQL 16). Use when proving real backend HTTP journeys, migrations, family isolation, and safety enforcement without manual setup.
---

# Verify FamilyUp Backend (Headless E2E Harness)

Drives the real FamilyUp Go binaries (`cmd/api`, `cmd/migrate`) against a clean ephemeral PostgreSQL 16 container (`apps/backend/compose.test.yaml`, 256MiB `tmpfs`, dynamic loopback port) using strictly fictional family fixtures.

## Launch

Always wrap heavy runs with `scripts/automation/with-heavy-lock.sh` on Instabox to avoid host RAM/CPU contention:

```bash
# Full build + ephemeral PG16 (tmpfs) + empty-DB N-step migration round-trip + all Go unit & integration tests
bash scripts/automation/with-heavy-lock.sh bash tooling/check-backend.sh --verify-migrations

# Fast backend build + ephemeral PG16 + Go unit & integration tests (without full migration down-to-0 loop)
bash scripts/automation/with-heavy-lock.sh bash tooling/check-backend.sh
```

Ready criteria: `compose.test.yaml` allocates a free loopback port (`127.0.0.1:<port>`), `migrate up` prints `schema version: <N>`, and all Go packages (`integration`, `internal/family`, `internal/knowledge`, `internal/llm`, `internal/stt`) exit 0.

## Doctor

Read-only preflight before driving:
1. `docker info >/dev/null` (Docker daemon reachable)
2. `go version` (Go 1.25+)
3. `python3 scripts/automation/check-hygiene.py` (migration files `00001..N` unique & contiguous)
4. `/data` free space `>= 2048 MiB` (enforced automatically by `with-heavy-lock.sh`)

## Drive

Cover the mapped features in [features/README.md](features/README.md):
- **Full Backend E2E (PG16 + HTTP handlers + migrations + 20 high-risk evals)**: `bash scripts/automation/with-heavy-lock.sh bash tooling/check-backend.sh --verify-migrations`
- **Targeted Go package checks** (when iterating inside `apps/backend`): `GOMAXPROCS=2 go test -p 1 -count=1 ./internal/family -run TestEvalDatasetHighRiskRealBackendEnforcement`

> **Known Legacy Harness Drift**: `tooling/check-backend.sh --demo-g0` (`tooling/demo-g0.py:102`) still asserts `recovered["simulated"]` from pre-#47 mock LLM mode and currently fails until updated for real-provider degradation (`feature_coming_soon`). Use `check-backend.sh --verify-migrations` (which runs full HTTP integration tests against real PG16) as the authoritative harness.

## Evidence

Record exact command, commit SHA, schema version, exit code, and sanitized test summary. Preserve evidence in MultiCA handoff / PR description; never include real family data or API keys.

## Cleanup

`tooling/check-backend.sh` tears down its own ephemeral `familyup-check-<rand>` compose project and temp binary dir via `trap cleanup EXIT`, and reaps any orphaned `familyup.ephemeral=true` containers older than 60 minutes on startup. Never kill containers globally by image name.
