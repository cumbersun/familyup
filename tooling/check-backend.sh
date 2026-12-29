#!/usr/bin/env bash
set -euo pipefail

if (( $# > 1 )) || [[ "${1:-}" != '' && "$1" != '--demo-g0' ]]; then
  printf '%s\n' 'Usage: bash tooling/check-backend.sh [--demo-g0]' >&2
  exit 2
fi

repo_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_dir/apps/backend"

project="familyup-check-$(openssl rand -hex 8)"
POSTGRES_PASSWORD="$(openssl rand -hex 24)"
export POSTGRES_PASSWORD
export FAMILYUP_DB_PORT=0
compose=(docker compose --file "$PWD/compose.yaml" --project-name "$project")

scratch_dir=$(mktemp -d)
database_started=false
cleanup() {
  local result=$?
  trap - EXIT
  if [[ "$database_started" == true ]]; then
    "${compose[@]}" down --volumes || result=1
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

if [[ "${1:-}" == '--demo-g0' ]]; then
  python3 "$repo_dir/tooling/demo-g0.py" "$scratch_dir/bin/api"
else
  export FAMILYUP_TEST_DATABASE_URL="$DATABASE_URL"
  go test -count=1 ./...
fi
