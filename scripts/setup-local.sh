#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

MIN_GO_VERSION="1.27.1"
AIR_VERSION="v1.64.5"
AIR_BIN="$ROOT_DIR/.bin/air"
AIR_VERSION_FILE="$ROOT_DIR/.bin/air.version"

fail() {
	echo "setup: $*" >&2
	exit 1
}

require_command() {
	command -v "$1" >/dev/null 2>&1 || fail "perintah '$1' tidak ditemukan."
}

version_at_least() {
	local current="$1"
	local minimum="$2"
	local current_parts minimum_parts

	IFS=. read -r -a current_parts <<<"$current"
	IFS=. read -r -a minimum_parts <<<"$minimum"

	for i in 0 1 2; do
		if ((10#${current_parts[$i]:-0} > 10#${minimum_parts[$i]:-0})); then
			return 0
		fi
		if ((10#${current_parts[$i]:-0} < 10#${minimum_parts[$i]:-0})); then
			return 1
		fi
	done
	return 0
}

require_command go
require_command bun
require_command make

go_version="$(go version | awk '{print $3}' | sed 's/^go//')"
version_at_least "$go_version" "$MIN_GO_VERSION" ||
	fail "Go $MIN_GO_VERSION atau lebih baru diperlukan; ditemukan $go_version."

bun_version="$(bun --version)"
version_at_least "$bun_version" "1.4.5" ||
	fail "Bun 1.4.5 atau lebih baru diperlukan; ditemukan $bun_version."

if [[ ! -f .env ]]; then
	cp .env.example .env
	echo "setup: membuat .env dari .env.example"
fi

echo "setup: memasang dependency frontend"
bun install --frozen-lockfile

echo "setup: mengunduh dependency Go"
go mod download

if [[ ! -x "$AIR_BIN" ]] || [[ ! -f "$AIR_VERSION_FILE" ]] || [[ "$(cat "$AIR_VERSION_FILE")" != "$AIR_VERSION" ]]; then
	echo "setup: memasang Air $AIR_VERSION"
	mkdir -p "$ROOT_DIR/.bin"
	GOBIN="$ROOT_DIR/.bin" go install "github.com/air-verse/air@$AIR_VERSION"
	printf '%s\n' "$AIR_VERSION" >"$AIR_VERSION_FILE"
fi

echo "setup: menyiapkan import modul"
bash scripts/generate-module-imports.sh

echo "setup: siap. Jalankan 'make dev' untuk memulai aplikasi."
