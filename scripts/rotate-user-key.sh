#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [ ! -x "$ROOT/rotate-user-key" ] || [ "$ROOT/cmd/rotate-user-key/main.go" -nt "$ROOT/rotate-user-key" ]; then
	go build -o "$ROOT/rotate-user-key" ./cmd/rotate-user-key
fi

exec "$ROOT/rotate-user-key" "$@"
