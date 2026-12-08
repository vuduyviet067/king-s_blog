#!/usr/bin/env bash
# Smoke-tests the web runtime image: starts it and probes a few routes.
# Usage: deploy/smoke-web.sh [image] [host-port]
set -euo pipefail

image="${1:-kings-blog-web:local}"
port="${2:-4390}"
name="kb-web-smoke"
base="http://127.0.0.1:${port}"

docker run -d --rm --name "$name" -p "127.0.0.1:${port}:4321" "$image" >/dev/null
trap 'docker stop "$name" >/dev/null' EXIT

for _ in $(seq 30); do
  curl -fs "$base/vi" >/dev/null && break
  sleep 1
done

failed=0
expect() {
  local want="$1"
  shift
  local got
  # Body goes to stdout (curl's -o /dev/null breaks under MSYS_NO_PATHCONV on Windows).
  got="$(curl -s -w '\n%{http_code}' "$@" | tail -n 1)"
  printf '%s (want %s)  %s\n' "$got" "$want" "$*"
  [[ "$got" == "$want" ]] || failed=1
}

expect 200 "$base/vi"
expect 200 "$base/en"
expect 200 "$base/"
expect 302 -H 'Accept-Language: en' "$base/"
expect 404 "$base/en/missing"

if [[ "$failed" -ne 0 ]]; then
  docker logs "$name"
  exit 1
fi
echo "smoke test passed: $image"
