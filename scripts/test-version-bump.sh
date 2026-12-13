#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

source "$ROOT_DIR/scripts/deploy-gce.sh"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT
printf '0.0.4\n' >"$TMP_DIR/VERSION"
ROOT_DIR="$TMP_DIR"

assert_bump() {
  local kind="$1"
  local expected="$2"
  BUMP_KIND="$kind"
  calculate_release_version >/dev/null
  if [[ "$RELEASE_VERSION" != "$expected" ]]; then
    echo "Bump $kind: expected $expected, got $RELEASE_VERSION" >&2
    exit 1
  fi
}

assert_bump patch 0.0.5
assert_bump minor 0.1.0
assert_bump major 1.0.0
