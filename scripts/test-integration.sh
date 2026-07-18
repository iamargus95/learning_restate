#!/usr/bin/env sh
set -eu

task_tmp="$(mktemp -d)"
service_pid=""

cleanup() {
  if [ -n "$service_pid" ]; then
    kill "$service_pid" 2>/dev/null || true
    wait "$service_pid" 2>/dev/null || true
  fi
  rm -rf "$task_tmp"
}
trap cleanup EXIT INT TERM

docker compose up -d --wait
docker compose exec -T redpanda rpk topic create orders.submitted.v1 --if-not-exists

go build -o "$task_tmp/local-service" ./cmd/local
"$task_tmp/local-service" >"$task_tmp/service.log" 2>&1 &
service_pid=$!

# local-setup retries discovery until the HTTP/2 service endpoint is ready.
if ! go run ./cmd/local-setup; then
  sed -n '1,200p' "$task_tmp/service.log" >&2
  exit 1
fi
go test -count=1 -tags=integration ./test/integration
