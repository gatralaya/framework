#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if [ ! -x "$ROOT/rotate-master-key" ]; then
	go build -o "$ROOT/rotate-master-key" ./cmd/rotate-master-key
fi

exec "$ROOT/rotate-master-key" "$@"