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
git -C "$TMP_DIR" tag -a v0.0.4 -m "Gatra Framework v0.0.4"
git -C "$TMP_DIR" commit -q --allow-empty -m "feat: add release notes sample"
SAMPLE_COMMIT="$(git -C "$TMP_DIR" rev-parse HEAD)"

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
if ! git -C "$TMP_DIR" log -1 --format=%B | grep -Fq "## Release notes"; then
  echo "Release commit does not contain release notes." >&2
  exit 1
fi
if ! git -C "$TMP_DIR" log -1 --format=%B | grep -Fq -- "feat: add release notes sample"; then
  echo "Release commit does not contain the feature commit." >&2
  exit 1
fi
if ! git -C "$TMP_DIR" log -1 --format=%B | grep -Fq -- "https://github.com/gatralaya/framework/commit/$SAMPLE_COMMIT"; then
  echo "Release commit does not contain the feature commit link." >&2
  exit 1
fi
if ! git -C "$TMP_DIR" for-each-ref --format='%(contents)' refs/tags/v0.0.5 | grep -Fq "## Release notes"; then
  echo "Release tag does not contain release notes." >&2
  exit 1
fi
