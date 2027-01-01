#!/usr/bin/env bash
# Heartbeat-enabled exclusive heavy-task lock wrapper for Instabox.
# Prevents 15m agent_tool_watchdog kills while waiting on shared CPU/RAM/Docker work.
set -euo pipefail

LOCK_FILE="${FAMILYUP_HEAVY_LOCK:-/data/tmp/instabox-heavy.lock}"
MAX_WAIT_SECONDS="${FAMILYUP_HEAVY_LOCK_TIMEOUT:-600}"
HEARTBEAT_SECONDS="${FAMILYUP_HEAVY_LOCK_HEARTBEAT:-30}"
MIN_FREE_MIB="${FAMILYUP_MIN_DATA_FREE_MIB:-2048}"

if (( $# < 1 )); then
  printf 'Usage: %s <command> [args...]\n' "$0" >&2
  exit 2
fi

if [[ -d /data ]]; then
  avail_kib=$(df -Pk /data | awk 'NR==2 {print $4}')
  avail_mib=$(( avail_kib / 1024 ))
  if (( avail_mib < MIN_FREE_MIB )); then
    printf '[heavy-lock] ERROR: /data free space %d MiB < required %d MiB; aborting to protect host.\n' "$avail_mib" "$MIN_FREE_MIB" >&2
    exit 1
  fi
fi

mkdir -p "$(dirname "$LOCK_FILE")"
exec 9>"$LOCK_FILE"

waited=0
while ! flock -n 9; do
  if (( waited >= MAX_WAIT_SECONDS )); then
    printf '[heavy-lock] ERROR: timed out after %ds waiting for %s\n' "$waited" "$LOCK_FILE" >&2
    exit 124
  fi
  printf '[heavy-lock] waiting for %s (%ds/%ds)...\n' "$LOCK_FILE" "$waited" "$MAX_WAIT_SECONDS" >&2
  sleep "$HEARTBEAT_SECONDS"
  waited=$(( waited + HEARTBEAT_SECONDS ))
done

"$@"
