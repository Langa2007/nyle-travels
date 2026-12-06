#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if ! command -v go >/dev/null || ! command -v npm >/dev/null; then
  echo "Go and Node.js/npm must be installed first." >&2; exit 1
fi
(cd "$ROOT/backend" && go mod download && go run ./cmd/api) &
API_PID=$!
cleanup(){ kill "$API_PID" 2>/dev/null || true; }
trap cleanup EXIT INT TERM
(cd "$ROOT/frontend" && npm install && npm run dev)
