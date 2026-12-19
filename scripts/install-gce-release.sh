#!/usr/bin/env bash
set -euo pipefail

PORT="${1:?port is required}"
BASE_URL="${2:?base URL is required}"
PROD_ENV_FILE="${3:-}"
STAGE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BUNDLE="$STAGE_DIR/release.tar.gz"
WRITE_ENV_SCRIPT="$STAGE_DIR/write-gce-env.awk"
WORK_DIR="$(mktemp -d)"

cleanup() {
  rm -rf "$WORK_DIR"
  if [[ "$PROD_ENV_FILE" == "$STAGE_DIR/prod.env" ]]; then
    rm -f -- "$PROD_ENV_FILE"
  fi
}
trap cleanup EXIT

prune_old_releases() {
  local active_release active_name name
  local kept_previous=false
  local removed=0
  local -a releases=()

  active_release="$(readlink -f "$APP_ROOT/current")"
  case "$active_release" in
    "$RELEASES_DIR"/*) ;;
    *)
      echo "Active release is outside the releases directory; refusing cleanup." >&2
      return 1
      ;;
  esac
  if [[ ! -d "$active_release" ]]; then
    echo "Active release directory is missing; refusing cleanup." >&2
    return 1
  fi
  active_name="${active_release##*/}"

  mapfile -t releases < <(
    find "$RELEASES_DIR" -mindepth 1 -maxdepth 1 -type d -printf '%f\n' | sort -r
  )
  for name in "${releases[@]}"; do
    [[ "$name" =~ ^[0-9]{14}-[0-9]+$ ]] || continue
    [[ "$name" == "$active_name" ]] && continue
    if [[ "$kept_previous" == false ]]; then
      kept_previous=true
      continue
    fi
    rm -rf -- "$RELEASES_DIR/$name"
    ((removed += 1))
  done

  echo "Release cleanup complete; kept the active release and its newest predecessor, removed $removed old releases."
}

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
if [[ ! -f "$WRITE_ENV_SCRIPT" ]]; then
  echo "Runtime environment writer is missing." >&2
  exit 1
fi
if [[ "$PROD_ENV_FILE" != "$STAGE_DIR/prod.env" || ! -f "$PROD_ENV_FILE" ]]; then
  echo "Invalid staged production environment file." >&2
  exit 1
fi
if ! awk -v prod_file="$PROD_ENV_FILE" -v validate_only=1 \
  -f "$WRITE_ENV_SCRIPT" >/dev/null; then
  echo "Invalid production runtime settings." >&2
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
RELEASE_DISK=/opt/gatralaya/data
RELEASES_DIR="$RELEASE_DISK/gatraframework/releases"
DATA_DIR="$RELEASE_DISK/gatraframework/data"
ENV_DIR=/etc/gatraframework
ENV_FILE="$ENV_DIR/gatraframework.env"
SITE_CONFIG_FILE="$APP_ROOT/site-config.json"

if ! mountpoint -q "$RELEASE_DISK"; then
  echo "Release disk is not mounted at $RELEASE_DISK; refusing installation." >&2
  exit 1
fi

RELEASE_DIR="$RELEASES_DIR/$RELEASE_ID"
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
CONFIG_FILE_ARG=""
if [[ -f "$SITE_CONFIG_FILE" ]]; then
  CONFIG_FILE_ARG="$SITE_CONFIG_FILE"
fi
ENV_TMP="$(mktemp "$ENV_DIR/gatraframework.env.XXXXXX")"
if ! awk \
  -v prod_file="$PROD_ENV_FILE" \
  -v port="$PORT" \
  -v base_url="$BASE_URL" \
  -v data_dir="$DATA_DIR" \
  -v config_file="$CONFIG_FILE_ARG" \
  -f "$WRITE_ENV_SCRIPT" >"$ENV_TMP"; then
  rm -f "$ENV_TMP"
  echo "Failed to merge production runtime settings." >&2
  exit 1
fi
chown root:root "$ENV_TMP"
chmod 0600 "$ENV_TMP"
mv -f "$ENV_TMP" "$ENV_FILE"

cat >/etc/systemd/system/gatraframework.service <<EOF
[Unit]
Description=GatraFramework server
After=network.target
RequiresMountsFor=$RELEASE_DISK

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

prune_old_releases

rm -f "$BUNDLE" "$STAGE_DIR/install-gce-release.sh" "$WRITE_ENV_SCRIPT"
if [[ "$PROD_ENV_FILE" == "$STAGE_DIR/prod.env" ]]; then
  rm -f "$PROD_ENV_FILE"
fi
rmdir "$STAGE_DIR"
echo "GatraFramework is active on port $PORT."
