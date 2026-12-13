#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

source "$ROOT_DIR/scripts/deploy-gce.sh"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT
printf '0.0.4\n' >"$TMP_DIR/VERSION"
ROOT_DIR="$TMP_DIR"

git -C "$TMP_DIR" init -q
git -C "$TMP_DIR" config user.name "Gatra Test"
git -C "$TMP_DIR" config user.email "test@gatra.local"
git -C "$TMP_DIR" add VERSION
git -C "$TMP_DIR" commit -q -m "test: initial version"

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

RELEASE_VERSION="0.0.5"
persist_release_version

if [[ "$(git -C "$TMP_DIR" log -1 --format=%s)" != "chore: release v0.0.5" ]]; then
  echo "Release version was not committed to the current branch." >&2
  exit 1
fi
if ! git -C "$TMP_DIR" rev-parse "refs/tags/v0.0.5" >/dev/null 2>&1; then
  echo "Release tag v0.0.5 was not created." >&2
  exit 1
fi
