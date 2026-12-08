#!/usr/bin/env bash
set -euo pipefail

PORT="${1:?port is required}"
BASE_URL="${2:?base URL is required}"
MAILER_ENV_FILE="${3:-}"
STAGE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BUNDLE="$STAGE_DIR/release.tar.gz"
WORK_DIR="$(mktemp -d)"

cleanup() {
  rm -rf "$WORK_DIR"
  if [[ "$MAILER_ENV_FILE" == "$STAGE_DIR/mailer.env" ]]; then
    rm -f -- "$MAILER_ENV_FILE"
  fi
}
trap cleanup EXIT

if [[ ! "$PORT" =~ ^[0-9]{1,5}$ ]] || ((PORT < 1024 || PORT > 65535)); then
  echo "Invalid application port: $PORT" >&2
  exit 2
fi
if [[ ! "$BASE_URL" =~ ^https://[A-Za-z0-9.-]+\.[A-Za-z]{2,}$ ]]; then
  echo "Expected an HTTPS URL for the proxied Cloudflare hostname." >&2
  exit 2
fi
if [[ ! -f "$BUNDLE" ]]; then
  echo "Release bundle not found: $BUNDLE" >&2
  exit 1
fi
if [[ -n "$MAILER_ENV_FILE" ]] &&
  [[ "$MAILER_ENV_FILE" != "$STAGE_DIR/mailer.env" || ! -f "$MAILER_ENV_FILE" ]]; then
  echo "Invalid staged mailer environment file." >&2
  exit 1
fi
if ! id www-data >/dev/null 2>&1; then
  echo "Expected the www-data service account to exist on the VM." >&2
  exit 1
fi
if ! command -v curl >/dev/null 2>&1; then
  echo "curl is required on the VM for the post-deploy health check." >&2
  exit 1
fi

tar -xzf "$BUNDLE" -C "$WORK_DIR"
for path in gatraframework static locales; do
  [[ -e "$WORK_DIR/$path" ]] || {
    echo "Release bundle is missing $path." >&2
    exit 1
  }
done

RELEASE_ID="$(date -u +%Y%m%d%H%M%S)-$$"
APP_ROOT=/opt/gatraframework
RELEASE_DIR="$APP_ROOT/releases/$RELEASE_ID"
DATA_DIR=/var/lib/gatraframework/data
ENV_DIR=/etc/gatraframework
ENV_FILE="$ENV_DIR/gatraframework.env"
SITE_CONFIG_FILE="$APP_ROOT/site-config.json"

install -d -o root -g root -m 0755 "$RELEASE_DIR"
cp -a "$WORK_DIR/." "$RELEASE_DIR/"
chown -R root:root "$RELEASE_DIR"
chmod 0755 "$RELEASE_DIR"
chmod 0755 "$RELEASE_DIR/gatraframework"

if [[ -f "$WORK_DIR/site-config.json" ]]; then
  install -o root -g root -m 0644 "$WORK_DIR/site-config.json" "$SITE_CONFIG_FILE"
fi

install -d -o www-data -g www-data -m 0750 "$DATA_DIR"
install -d -o root -g root -m 0750 "$ENV_DIR"
SESSION_SECRET=""
if [[ -f "$ENV_FILE" ]]; then
  SESSION_SECRET="$(sed -n 's/^SESSION_SECRET=//p' "$ENV_FILE" | head -n 1)"
fi
if [[ -z "$SESSION_SECRET" ]]; then
  SESSION_SECRET="$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')"
fi

ENV_TMP="$(mktemp "$ENV_DIR/gatraframework.env.XXXXXX")"
{
  printf 'APP_ENV=production\nPORT=%s\nDATABASE_URL=%s/app.db\nBASE_URL=%s\n' \
    "$PORT" "$DATA_DIR" "$BASE_URL"
  if [[ -f "$SITE_CONFIG_FILE" ]]; then
    printf 'CONFIG_FILE=%s\n' "$SITE_CONFIG_FILE"
  fi
  printf 'SESSION_SECRET=%s\n' "$SESSION_SECRET"
} >"$ENV_TMP"
if [[ -f "$ENV_FILE" ]]; then
  awk -v mailer_file="$MAILER_ENV_FILE" -v keys="
    SCHEDULER_ENABLED SCHEDULER_POLL_INTERVAL SCHEDULER_MAX_WORKERS
    JOBS_ENABLED JOBS_MAX_WORKERS JOBS_POLL_INTERVAL JOBS_DEFAULT_TIMEOUT JOBS_MAX_RETRIES JOBS_BACKOFF
    MAILER_ENABLED MAILER_PROVIDER MAILER_FROM MAILER_SMTP_HOST MAILER_SMTP_PORT MAILER_SMTP_USER
    MAILER_SMTP_PASS MAILER_SMTP_TLS_REQUIRED MAILER_MAX_WORKERS MAILER_RATE_PER_MIN
  " '
    BEGIN {
      gsub(/[[:space:]]+/, " ", keys)
      sub(/^ /, "", keys)
      sub(/ $/, "", keys)
      count = split(keys, key_list, " ")
      for (i = 1; i <= count; i++) allowed[key_list[i]] = 1
      if (mailer_file != "") {
        while ((getline line < mailer_file) > 0) {
          separator = index(line, "=")
          if (separator > 1) overridden[substr(line, 1, separator - 1)] = 1
        }
        close(mailer_file)
      }
    }
    {
      separator = index($0, "=")
      if (separator == 0) next
      name = substr($0, 1, separator - 1)
      if ((name in allowed) && !(name in overridden)) selected[name] = $0
    }
    END {
      for (i = 1; i <= count; i++) {
        if (key_list[i] in selected) print selected[key_list[i]]
      }
    }
  ' "$ENV_FILE" >>"$ENV_TMP"
fi
if [[ -n "$MAILER_ENV_FILE" ]]; then
  cat "$MAILER_ENV_FILE" >>"$ENV_TMP"
fi
chown root:root "$ENV_TMP"
chmod 0600 "$ENV_TMP"
mv -f "$ENV_TMP" "$ENV_FILE"

cat >/etc/systemd/system/gatraframework.service <<EOF
[Unit]
Description=GatraFramework server
After=network.target

[Service]
Type=simple
User=www-data
Group=www-data
WorkingDirectory=$APP_ROOT/current
EnvironmentFile=$ENV_FILE
ExecStart=$APP_ROOT/current/gatraframework
Restart=on-failure
RestartSec=3
TimeoutStopSec=15
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=$DATA_DIR

[Install]
WantedBy=multi-user.target
EOF

ln -sfn "$RELEASE_DIR" "$APP_ROOT/current.next"
mv -Tf "$APP_ROOT/current.next" "$APP_ROOT/current"
systemctl daemon-reload
systemctl enable gatraframework.service
systemctl restart gatraframework.service

HEALTH_URL="http://127.0.0.1:$PORT/health"
HEALTH_CHECK_PASSED=false
attempt=0
while ((attempt < 10)); do
  ((attempt += 1))
  if response_code="$(curl --silent --max-time 2 --output /dev/null \
    --write-out '%{http_code}' "$HEALTH_URL")" &&
    [[ "$response_code" == "200" ]]; then
    echo "Health check passed."
    HEALTH_CHECK_PASSED=true
    break
  fi
  sleep 1
done

if [[ "$HEALTH_CHECK_PASSED" != true ]]; then
  echo "Health check failed: $HEALTH_URL" >&2
  systemctl --no-pager --full status gatraframework.service || true
  journalctl -u gatraframework.service -n 30 --no-pager
  exit 1
fi

rm -f "$BUNDLE" "$STAGE_DIR/install-gce-release.sh"
if [[ "$MAILER_ENV_FILE" == "$STAGE_DIR/mailer.env" ]]; then
  rm -f "$MAILER_ENV_FILE"
fi
rmdir "$STAGE_DIR"
echo "GatraFramework is active on port $PORT."
