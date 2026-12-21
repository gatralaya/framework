#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

cat >"$TMP_DIR/prod.env" <<'EOF'
SESSION_SECRET=production-secret
JOBS_ENABLED=false
MAILER_FROM="Gatra Support <support@example.test>"
OTP_TTL=10m
WHATSAPP_DB_PATH=/opt/gatralaya/data/gatraframework/data/whatsapp.db
EOF

generated="$(awk \
  -v prod_file="$TMP_DIR/prod.env" \
  -v port=3000 \
  -v base_url=https://app.example.test \
  -v data_dir=/opt/gatralaya/data/gatraframework/data \
  -v config_file=/opt/gatraframework/site-config.json \
  -f "$ROOT_DIR/scripts/write-gce-env.awk")"

assert_has() {
  if ! grep -Fxq -- "$1" <<<"$generated"; then
    echo "Generated production env is missing expected setting: $1" >&2
    exit 1
  fi
}

assert_has "APP_ENV=production"
assert_has "PORT=3000"
assert_has "DATABASE_URL=/opt/gatralaya/data/gatraframework/data/app.db"
assert_has "USER_DATABASE_DIR=/opt/gatralaya/data/gatraframework/data/users"
assert_has "BASE_URL=https://app.example.test"
assert_has "CONFIG_FILE=/opt/gatraframework/site-config.json"
assert_has "SESSION_SECRET=production-secret"
assert_has "JOBS_ENABLED=false"
assert_has 'MAILER_FROM="Gatra Support <support@example.test>"'
assert_has "OTP_TTL=10m"
assert_has "WHATSAPP_DB_PATH=/opt/gatralaya/data/gatraframework/data/whatsapp.db"

printf '%s\n' 'SESSION_SECRET=rotated-secret' >"$TMP_DIR/secret.env"
rotated="$(awk \
  -v prod_file="$TMP_DIR/secret.env" \
  -v port=3000 \
  -v base_url=https://app.example.test \
  -v data_dir=/opt/gatralaya/data/gatraframework/data \
  -f "$ROOT_DIR/scripts/write-gce-env.awk")"
if ! grep -Fxq 'SESSION_SECRET=rotated-secret' <<<"$rotated"; then
  echo "Explicit SESSION_SECRET override was not applied." >&2
  exit 1
fi

printf '# no overrides\n' >"$TMP_DIR/empty.env"

for invalid_setting in "GCP_PROJECT=wrong-file" "PORT=4000" 'SESSION_SECRET=""' "USER_DATABASE_DIR=/tmp/users"; do
  printf '%s\n' "$invalid_setting" >"$TMP_DIR/invalid.env"
  {
    printf '%s\n' 'SESSION_SECRET=production-secret'
    cat "$TMP_DIR/invalid.env"
  } >"$TMP_DIR/invalid-with-secret.env"
  if awk -v prod_file="$TMP_DIR/invalid-with-secret.env" -v validate_only=1 \
    -f "$ROOT_DIR/scripts/write-gce-env.awk" >/dev/null 2>&1; then
    echo "Accepted invalid .env.prod setting." >&2
    exit 1
  fi
done

if awk -v prod_file="$TMP_DIR/empty.env" -v validate_only=1 \
  -f "$ROOT_DIR/scripts/write-gce-env.awk" >/dev/null 2>&1; then
  echo "Accepted .env.prod without a SESSION_SECRET." >&2
  exit 1
fi
