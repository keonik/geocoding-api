#!/bin/bash
# container-smoke.sh <image>
# Starts the image against the database in DB_* and checks that it serves
# /health, the frontend and an authenticated API route.
set -euo pipefail
image=$1
name=geocoding-smoke-$$
port=${SMOKE_PORT:-18090}
url=${SMOKE_URL:-http://127.0.0.1:$port}
read -r -a args <<<"${SMOKE_DOCKER_ARGS:--p 127.0.0.1:$port:8080}"

docker run -d --rm --name "$name" "${args[@]}" -e PORT=8080 -e RUN_MIGRATIONS_SYNC=true \
  -e DB_HOST -e DB_PORT -e DB_USER -e DB_PASSWORD -e DB_NAME -e DB_SSLMODE=disable \
  -e JWT_SECRET=smoke-secret "$image" >/dev/null
trap 'docker logs "$name" 2>&1 | tail -20; docker stop "$name" >/dev/null 2>&1 || true' EXIT

for _ in $(seq 1 120); do
  curl -fsS "$url/health" >/dev/null 2>&1 && break
  sleep 1
done

check() { # description, command
  if eval "$2"; then echo "ok: $1"; else echo "FAIL: $1"; exit 1; fi
}

health=$(curl -fsS "$url/health")
check "/health reports status" 'grep -q "\"status\"" <<<"$health"'
page=$(curl -fsS "$url/")
check "/ serves the app shell" 'grep -q "<div id=\"root\">" <<<"$page"'
js=$(grep -o '/assets/index-[^"]*\.js' <<<"$page" | head -1)
check "app bundle $js loads" '[[ "$(curl -s -o /dev/null -w "%{http_code} %{content_type}" "$url$js")" == "200 text/javascript"* ]]'
admin=$(curl -fsS "$url/admin")
check "/admin falls back to the app shell" 'grep -q "<div id=\"root\">" <<<"$admin"'
check "API rejects a missing key" '[ "$(curl -s -o /dev/null -w "%{http_code}" "$url/api/v1/geocode/43215")" = 401 ]'
trap 'docker stop "$name" >/dev/null 2>&1 || true' EXIT
