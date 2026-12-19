#!/usr/bin/env bash
# Regenerates the provider lock files Rubix ships, one per engine, with
# hashes for every platform in backend/versions (needs network). An engine
# that isn't installed is skipped.
#
#   scripts/lockfiles.sh           # write backend/versions/locks/*.hcl
#   scripts/lockfiles.sh --check   # CI: each shipped lock file inits read-only
set -euo pipefail
cd "$(dirname "$0")/.."
locks=backend/versions/locks
tf=$(cd backend && go run ./versions/genlock)
platforms=$(printf '%s\n' "$tf" | sed -n 's/^# platform //p')
mode=${1:-write}
for e in tofu terraform; do
  if ! command -v "$e" >/dev/null; then echo "skip $e: not installed"; continue; fi
  d=$(mktemp -d)
  printf '%s\n' "$tf" | grep -v '^# platform' > "$d/versions.tf"
  if [ "$mode" = "--check" ]; then
    [ -f "$locks/$e.terraform.lock.hcl" ] || { echo "::warning::no shipped lock file for $e yet (run make lockfiles)"; continue; }
    cp "$locks/$e.terraform.lock.hcl" "$d/.terraform.lock.hcl"
    (cd "$d" && "$e" init -backend=false -input=false -lockfile=readonly >/dev/null) \
      || { echo "::error::$locks/$e.terraform.lock.hcl doesn't match backend/versions: run make lockfiles"; exit 1; }
    echo "ok $e"
  else
    args=()
    for p in $platforms; do args+=("-platform=$p"); done
    (cd "$d" && "$e" providers lock "${args[@]}")
    cp "$d/.terraform.lock.hcl" "$locks/$e.terraform.lock.hcl"
    echo "wrote $locks/$e.terraform.lock.hcl"
  fi
  rm -rf "$d"
done
