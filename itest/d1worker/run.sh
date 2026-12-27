#!/usr/bin/env bash
# Runs main.go as a Worker on the D1 that comes with wrangler, on this machine only.
# It needs Go, Node and "npm ci --ignore-scripts" first.
set -euo pipefail
cd "$(dirname "$0")"
port=${PORT:-8797}
rm -rf .wrangler/state
go run github.com/syumai/workers-go/cmd/workers-assets-gen -mode=go
GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o build/app.wasm .
echo "gzipped: $(gzip -9c build/app.wasm | wc -c) bytes"
node node_modules/wrangler/bin/wrangler.js dev --local --ip 127.0.0.1 --port "$port" --show-interactive-dev-session=false > worker.log 2>&1 &
pid=$!
trap 'kill $pid 2>/dev/null || true' EXIT
answer=
for _ in $(seq 60); do
  if grep -q "Ready on" worker.log; then
    answer=$(curl -sS -m 90 "http://127.0.0.1:$port/") || true
    break
  fi
  kill -0 $pid 2>/dev/null || break
  sleep 1
done
echo "$answer"
if [ "$(tail -n 1 <<< "$answer")" != "all right" ]; then
  tail -n 40 worker.log
  exit 1
fi
