#!/bin/bash
# container-smoke.sh <image>: start the image against the DB_* database and check it serves /health, the app and API auth.
set -euo pipefail
image=$1
name=geocoding-smoke-$$
port=${SMOKE_PORT:-18090}
url=${SMOKE_URL:-http://127.0.0.1:$port}
read -r -a args <<<"${SMOKE_DOCKER_ARGS:--p 127.0.0.1:$port:8080}"

docker run -d --name "$name" "${args[@]}" -e PORT=8080 -e RUN_MIGRATIONS_SYNC=true \
  -e DB_HOST -e DB_PORT -e DB_USER -e DB_PASSWORD -e DB_NAME -e DB_SSLMODE=disable \
  -e JWT_SECRET="$(openssl rand -hex 32)" "$image" >/dev/null
trap 'docker rm -f "$name" >/dev/null 2>&1 || true' EXIT

fail() {
  echo "FAIL: $1"
  docker logs "$name" 2>&1 | tail -30
  exit 1
}

status() { curl -s -o /dev/null -w "%{http_code}" "$url$1" || true; }

for _ in $(seq 1 120); do
  [ "$(status /health)" = 200 ] && break
  [ "$(docker inspect -f '{{.State.Running}}' "$name")" = true ] || fail "container exited"
  sleep 1
done
[ "$(status /health)" = 200 ] || fail "/health never returned 200"
echo "ok: /health"

page=$(curl -fsS "$url/")
grep -q '<div id="root">' <<<"$page" || fail "/ did not serve the app shell"
echo "ok: / serves the app shell"

js=$(grep -o '/assets/index-[^"]*\.js' <<<"$page" | head -1 || true)
[ -n "$js" ] || fail "no app bundle referenced from /"
[[ "$(curl -s -o /dev/null -w "%{http_code} %{content_type}" "$url$js")" == "200 text/javascript"* ]] || fail "$js did not load"
echo "ok: $js loads"

grep -q '<div id="root">' <<<"$(curl -fsS "$url/admin")" || fail "/admin did not fall back to the app shell"
echo "ok: /admin falls back to the app shell"

[ "$(status /api/v1/geocode/43215)" = 401 ] || fail "API answered without a key"
echo "ok: API rejects a missing key"
