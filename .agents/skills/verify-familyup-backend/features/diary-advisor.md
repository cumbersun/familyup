# Diary, Advisor & Durable Queue

## Sub-features
- Raw source immutability & revisions (`POST/PUT /sources`)
- Same-transaction job enqueue + short lease claim/reclaim (`familyup.jobs`)
- Immediate invalidation propagation (`invalidation_epoch` + `CommitWithCheck`)

## How to get to it (user POV)
Parent writes a diary entry or asks the advisor; original text is always saved even when external LLM is unavailable; edits/corrections invalidate stale outputs immediately.

## Driving it with harness
```bash
bash scripts/automation/with-heavy-lock.sh bash tooling/check-backend.sh
```

## Gotchas
- External LLM/STT keys are never required for deterministic PG16 tests; unconfigured providers degrade cleanly to `feature_coming_soon`.
