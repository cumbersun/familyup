#!/usr/bin/env bash
set -euo pipefail

mode="test"
verify_migrations=false

for arg in "$@"; do
  case "$arg" in
    --demo-g0)
      mode="demo-g0"
      ;;
    --verify-migrations)
      verify_migrations=true
      ;;
    *)
      printf '%s\n' 'Usage: bash tooling/check-backend.sh [--demo-g0] [--verify-migrations]' >&2
      exit 2
      ;;
  esac
done

repo_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_dir/apps/backend"

# Reap orphaned ephemeral test containers older than 60m (e.g. after SIGKILL/watchdog)
if command -v docker >/dev/null 2>&1; then
  now_epoch=$(date +%s)
  while IFS=$'\t' read -r cid created_at; do
    [[ -z "${cid:-}" ]] && continue
    created_epoch=$(date -d "$created_at" +%s 2>/dev/null || echo "$now_epoch")
    if (( now_epoch - created_epoch > 3600 )); then
      docker rm -f "$cid" >/dev/null 2>&1 || true
    fi
  done < <(docker ps -a --filter "label=familyup.ephemeral=true" --format '{{.ID}}\t{{.CreatedAt}}' 2>/dev/null || true)
fi

project="familyup-check-$(openssl rand -hex 8)"
POSTGRES_PASSWORD="$(openssl rand -hex 24)"
export POSTGRES_PASSWORD
export FAMILYUP_DB_PORT=0
compose=(docker compose --file "$PWD/compose.test.yaml" --project-name "$project")

scratch_dir=$(mktemp -d)
database_started=false
cleanup() {
  local result=$?
  trap - EXIT
  if [[ "$database_started" == true ]]; then
    "${compose[@]}" down --remove-orphans >/dev/null 2>&1 || result=1
  fi
  rm -rf -- "$scratch_dir" || result=1
  exit "$result"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

mkdir "$scratch_dir/bin"
go build -o "$scratch_dir/bin/" ./cmd/...

database_started=true
"${compose[@]}" up -d postgres
database_address=$("${compose[@]}" port postgres 5432)
if [[ ! "$database_address" =~ ^127\.0\.0\.1:[0-9]+$ ]]; then
  printf '%s\n' 'Expected a dynamically allocated loopback PostgreSQL port.' >&2
  exit 1
fi
export DATABASE_URL="postgres://familyup:${POSTGRES_PASSWORD}@${database_address}/familyup?sslmode=disable"

for ((attempt = 1; attempt <= 30; attempt++)); do
  if migration_result=$("$scratch_dir/bin/migrate" up 2>&1); then
    printf '%s\n' "$migration_result"
    break
  fi
  if [[ "$migration_result" != 'could not connect to PostgreSQL' || "$attempt" == 30 ]]; then
    printf '%s\n' "$migration_result" >&2
    exit 1
  fi
  sleep 1
done

if [[ "$verify_migrations" == true ]]; then
  migration_count=$(find "$PWD/cmd/migrate/migrations" -maxdepth 1 -name '*.sql' | wc -l | tr -d ' ')
  if (( migration_count < 1 )); then
    printf '%s\n' 'No migration files found.' >&2
    exit 1
  fi
  status_up=$("$scratch_dir/bin/migrate" status)
  if [[ "$status_up" != "schema version: ${migration_count}" ]]; then
    printf 'Expected schema version %s after up, got: %s\n' "$migration_count" "$status_up" >&2
    exit 1
  fi
  for ((step = 1; step <= migration_count; step++)); do
    "$scratch_dir/bin/migrate" down >/dev/null
  done
  status_zero=$("$scratch_dir/bin/migrate" status)
  if [[ "$status_zero" != "schema version: 0" ]]; then
    printf 'Expected schema version 0 after %s downs, got: %s\n' "$migration_count" "$status_zero" >&2
    exit 1
  fi
  "$scratch_dir/bin/migrate" up >/dev/null
  status_reup=$("$scratch_dir/bin/migrate" status)
  if [[ "$status_reup" != "schema version: ${migration_count}" ]]; then
    printf 'Expected schema version %s after re-up, got: %s\n' "$migration_count" "$status_reup" >&2
    exit 1
  fi
  printf 'Migration round-trip verified cleanly: 0 -> %s -> 0 -> %s\n' "$migration_count" "$migration_count"
fi

if [[ "$mode" == "demo-g0" ]]; then
  python3 "$repo_dir/tooling/demo-g0.py" "$scratch_dir/bin/api"
else
  export FAMILYUP_TEST_DATABASE_URL="$DATABASE_URL"
  GOMAXPROCS="${GOMAXPROCS:-2}" go test -p "${GO_TEST_P:-1}" -count=1 ./...
fi
