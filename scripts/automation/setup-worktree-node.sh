#!/usr/bin/env bash
# Materialize root and apps/mobile node_modules into a git worktree using a
# content-addressed ext4 hardlink cache (zero extra disk blocks, file-only read-only
# inodes to prevent cross-worktree cache poisoning, writable dirs for clean rm/GC).
set -euo pipefail

CACHE_ROOT="${FAMILYUP_NM_CACHE_ROOT:-/data/tmp/familyup-nm-cache}"
MAX_KEEP="${FAMILYUP_NM_CACHE_KEEP:-2}"
LOCK_WRAPPER="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/with-heavy-lock.sh"

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

prune_layer_cache() {
  local layer_dir="$1"
  [[ -d "$layer_dir" ]] || return 0
  mapfile -t entries < <(find "$layer_dir" -mindepth 1 -maxdepth 1 -type d ! -name '.building-*' -printf '%T@ %p\n' 2>/dev/null | sort -rn | awk '{print $2}')
  if (( ${#entries[@]} <= MAX_KEEP )); then
    return 0
  fi
  for ((i = MAX_KEEP; i < ${#entries[@]}; i++)); do
    rm -rf -- "${entries[$i]}" || true
  done
}

build_cache_entry() {
  local layer="$1"
  local src_dir="$2"
  local lock_sha="$3"
  local layer_dir="${CACHE_ROOT}/${layer}"
  local target="${layer_dir}/${lock_sha}"
  local stage="${layer_dir}/.building-${lock_sha}-$$"

  mkdir -p "$layer_dir"
  if [[ -f "${target}/.complete" ]]; then
    if [[ -n "$(find "${target}/node_modules" -type f -writable -print -quit 2>/dev/null || true)" ]]; then
      printf '[node-cache] WARNING: writable file detected in %s; quarantining and rebuilding.\n' "$target" >&2
      rm -rf -- "$target"
    else
      touch "$target"
      return 0
    fi
  fi

  rm -rf -- "$stage"
  mkdir -p "$stage"
  cp "${src_dir}/package.json" "${src_dir}/package-lock.json" "$stage/"

  (
    cd "$stage"
    npm ci --prefer-offline --no-audit --no-fund
  )

  # Lock regular files read-only (prevents in-place inode mutation across worktrees)
  # while keeping directories user-writable so rm -rf and multica daemon gc always succeed.
  find "${stage}/node_modules" -type f -exec chmod a-w {} +
  find "${stage}/node_modules" -type d -exec chmod u+rwx {} +
  date -u +"%Y-%m-%dT%H:%M:%SZ" > "${stage}/.complete"

  rm -rf -- "$target"
  mv "$stage" "$target"
  prune_layer_cache "$layer_dir"
}

materialize_layer() {
  local layer="$1"
  local work_dir="$2"
  local lockfile="${work_dir}/package-lock.json"
  if [[ ! -f "$lockfile" ]]; then
    printf '[node-cache] ERROR: missing %s\n' "$lockfile" >&2
    exit 1
  fi
  local lock_sha
  lock_sha=$(sha256sum "$lockfile" | awk '{print $1}')
  local target="${CACHE_ROOT}/${layer}/${lock_sha}"

  if [[ ! -f "${target}/.complete" ]]; then
    "$LOCK_WRAPPER" bash -c '
      set -euo pipefail
      source_script="$1"
      shift
      FAMILYUP_NM_INTERNAL_BUILD=1 "$source_script" "$@"
    ' _ "${BASH_SOURCE[0]}" "$layer" "$work_dir" "$lock_sha"
  else
    touch "$target"
  fi

  rm -rf -- "${work_dir}/node_modules"
  cp -al "${target}/node_modules" "${work_dir}/node_modules"

  # Ensure writable private scratch dirs & unlinked package-lock metadata per worktree
  for rel in ".cache" ".expo" ".vite"; do
    rm -rf -- "${work_dir}/node_modules/${rel}"
    mkdir -p "${work_dir}/node_modules/${rel}"
  done
  if [[ -f "${work_dir}/node_modules/.package-lock.json" ]]; then
    cp --remove-destination "${target}/node_modules/.package-lock.json" "${work_dir}/node_modules/.package-lock.json"
    chmod u+w "${work_dir}/node_modules/.package-lock.json"
  fi
  printf '[node-cache] materialized %s (%s)\n' "$layer" "${lock_sha:0:12}"
}

if [[ "${FAMILYUP_NM_INTERNAL_BUILD:-0}" == "1" ]]; then
  build_cache_entry "$1" "$2" "$3"
  exit 0
fi

materialize_layer "root" "$repo_root"
materialize_layer "mobile" "${repo_root}/apps/mobile"
