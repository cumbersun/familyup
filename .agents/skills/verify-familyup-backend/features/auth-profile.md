# Auth & Family Profile

## Sub-features
- User registration & login (`POST /auth/register`, `POST /auth/login`, `POST /auth/logout`)
- Consent & child age precision (`GET/PUT /family/profile`)
- Liveness vs readiness (`GET /healthz`, `GET /readyz`)

## How to get to it (user POV)
Parent registers a fictional account, signs in to receive a 64-hex session token, accepts consent, and enters child age (3–6 years) before accessing Advisor/Diary.

## Driving it with harness
```bash
bash scripts/automation/with-heavy-lock.sh bash tooling/check-backend.sh --verify-migrations
```

## Gotchas
- Server enforces `decoder.DisallowUnknownFields()`; unknown JSON fields return HTTP 400.
- Non-empty DB cannot roll back past migration `00012` if correction rows exist; run `--verify-migrations` on a clean empty DB (handled automatically by `check-backend.sh`).
- Legacy `tooling/demo-g0.py` asserts pre-#47 `simulated` LLM mode and fails; do not use `--demo-g0` until updated.
