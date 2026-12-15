#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_DIR="$(mktemp -d "$ROOT_DIR/.module-imports-test.XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

GENERATED="$TMP_DIR/internal/framework/builtins/private_modules_gen.go"

bash "$ROOT_DIR/scripts/generate-module-imports.sh" "$TMP_DIR" >/dev/null
if [[ -e "$GENERATED" ]]; then
	echo "Generated imports for an empty checkout." >&2
	exit 1
fi

for module in index billing admin usage; do
	module_dir="$TMP_DIR/internal/private/$module"
	mkdir -p "$module_dir"
	printf 'package %s\n' "$module" >"$module_dir/module.go"
done

bash "$ROOT_DIR/scripts/generate-module-imports.sh" "$TMP_DIR" >/dev/null
expected_imports=$(printf '%s\n' \
	"github.com/gatralaya/framework/internal/private/index" \
	"github.com/gatralaya/framework/internal/private/billing" \
	"github.com/gatralaya/framework/internal/private/admin" \
	"github.com/gatralaya/framework/internal/private/usage")
actual_imports=$(grep -E '^[[:space:]]*_ "github\.com/gatralaya/framework/internal/private/' "$GENERATED" |
	sed -E 's/^[[:space:]]*_ "([^"]+)"/\1/')
if [[ "$actual_imports" != "$expected_imports" ]]; then
	echo "Generated imports are not in dependency-safe order." >&2
	exit 1
fi

for module in index billing admin usage; do
	import_path="github.com/gatralaya/framework/internal/private/$module"
	if ! grep -Fq "\"$import_path\"" "$GENERATED"; then
		echo "Generated imports omit available module $module." >&2
		exit 1
	fi
done
cp "$GENERATED" "$TMP_DIR/first-generation.go"
bash "$ROOT_DIR/scripts/generate-module-imports.sh" "$TMP_DIR" >/dev/null
if ! cmp -s "$GENERATED" "$TMP_DIR/first-generation.go"; then
	echo "Repeated generation is not deterministic." >&2
	exit 1
fi

rm "$TMP_DIR/internal/private/billing/module.go"
if bash "$ROOT_DIR/scripts/generate-module-imports.sh" "$TMP_DIR" >"$TMP_DIR/stdout" 2>"$TMP_DIR/stderr"; then
	echo "Generation succeeded without the billing dependency." >&2
	exit 1
fi
if ! grep -Fq "require internal/private/billing/module.go" "$TMP_DIR/stderr"; then
	echo "Missing billing dependency error is not actionable." >&2
	exit 1
fi
if [[ -e "$GENERATED" ]]; then
	echo "Invalid partial checkout left stale generated imports." >&2
	exit 1
fi
