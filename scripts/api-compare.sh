#!/bin/bash
# api-compare.sh <base checkout> <new checkout>: run each build on its own empty database (BASE_DB_NAME, NEW_DB_NAME) and compare responses.
set -euo pipefail
base=$(cd "$1" && pwd) new=$(cd "$2" && pwd)
logs=$(mktemp -d)
pids=()
trap 'kill ${pids[@]+"${pids[@]}"} 2>/dev/null || true' EXIT

export JWT_SECRET=${JWT_SECRET:-$(openssl rand -hex 32)} RUN_MIGRATIONS_SYNC=true GO_ENV=test

launch() { # dir port name database
  (cd "$1" && go build -o "$logs/$3" .)
  [ -f "$1/georef-united-states-of-america-zc-point.csv" ] || gunzip -kf "$1/georef-united-states-of-america-zc-point.csv.gz"
  (cd "$1" && PORT=$2 DB_NAME=$4 exec "$logs/$3" >"$logs/$3.log" 2>&1) &
  pids+=("$!")
}

ready() { # name pid
  for _ in $(seq 1 600); do
    grep -q "Background data initialization completed" "$logs/$1.log" && return
    kill -0 "$2" 2>/dev/null || break
    sleep 1
  done
  echo "$1 server did not finish loading data:"
  cat "$logs/$1.log"
  exit 1
}

launch "$base" "${BASE_PORT:-18081}" base "${BASE_DB_NAME:?}"
launch "$new" "${NEW_PORT:-18082}" new "${NEW_DB_NAME:?}"
ready base "${pids[0]}"
ready new "${pids[1]}"

cd "$new"
BASE_URL=http://127.0.0.1:${BASE_PORT:-18081} NEW_URL=http://127.0.0.1:${NEW_PORT:-18082} \
  go test ./apicompare -count=1 -v
