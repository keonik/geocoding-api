#!/bin/bash
# api-compare.sh <base-checkout> <new-checkout>
# Builds both checkouts, runs them against the database in DB_* (empty is
# fine: the first server migrates and loads data), and runs ./apicompare.
set -euo pipefail
base=$(cd "$1" && pwd) new=$(cd "$2" && pwd)
logs=$(mktemp -d)
pids=()
trap 'kill ${pids[@]+"${pids[@]}"} 2>/dev/null || true' EXIT

export JWT_SECRET=${JWT_SECRET:-api-compare-secret} RUN_MIGRATIONS_SYNC=true GO_ENV=test

start() { # dir port name
  (cd "$1" && go build -o "$logs/$3" .)
  [ -f "$1/georef-united-states-of-america-zc-point.csv" ] || gunzip -kf "$1/georef-united-states-of-america-zc-point.csv.gz"
  (cd "$1" && PORT=$2 exec "$logs/$3" >"$logs/$3.log" 2>&1) &
  pid=$!
  pids+=("$pid")
  for _ in $(seq 1 600); do
    grep -q "Background data initialization completed" "$logs/$3.log" && return
    kill -0 "$pid" 2>/dev/null || break
    sleep 1
  done
  cat "$logs/$3.log"
  exit 1
}

start "$base" "${BASE_PORT:-18081}" base
start "$new" "${NEW_PORT:-18082}" new

cd "$new"
BASE_URL=http://127.0.0.1:${BASE_PORT:-18081} NEW_URL=http://127.0.0.1:${NEW_PORT:-18082} \
  go test ./apicompare -count=1 -v
