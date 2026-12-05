#!/usr/bin/env bash
set -euo pipefail

PROJECT="${GCP_PROJECT:-replix-394315}"
ZONE="${GCP_ZONE:-us-central1-a}"
INSTANCE="${GCP_INSTANCE:-replixflow}"
PORT=3000
HOSTNAME="${GATRA_HOSTNAME:-framework.gatralaya.com}"
CF_IPV6_RANGES="2400:cb00::/32,2606:4700::/32,2803:f800::/32,2405:b500::/32,2405:8100::/32,2a06:98c0::/29,2c0f:f248::/32"

usage() {
  cat <<'EOF'
Usage: scripts/deploy-gce.sh

Build and deploy GatraFramework to the configured GCE instance on port 3000.
The new firewall rule allows only Cloudflare IPv6 source ranges.

GCP_PROJECT, GCP_ZONE, and GCP_INSTANCE may override the target.
GATRA_HOSTNAME overrides the proxied hostname (default: framework.gatralaya.com).
The app's origin connection is HTTP; Cloudflare handles visitor HTTPS.
This installs a separate service and does not stop or reconfigure gatralaya.
EOF
}

while (($#)); do
  case "$1" in
    --help|-h)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if [[ ! "$HOSTNAME" =~ ^[A-Za-z0-9.-]+\.[A-Za-z]{2,}$ ]]; then
  echo "Invalid hostname: $HOSTNAME" >&2
  exit 2
fi

require_command() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "Required command not found: $1" >&2
    exit 1
  }
}

for command in go bun gcloud tar python3 curl; do
  require_command "$command"
done

ACTIVE_ACCOUNT="$(gcloud auth list --filter=status:ACTIVE --format='value(account)')"
if [[ -z "$ACTIVE_ACCOUNT" ]]; then
  echo "No active gcloud account. Run 'gcloud auth login' first." >&2
  exit 1
fi

INSTANCE_STATUS="$(gcloud compute instances describe "$INSTANCE" \
  --project="$PROJECT" --zone="$ZONE" --format='value(status)')"
if [[ "$INSTANCE_STATUS" != "RUNNING" ]]; then
  echo "GCE instance $INSTANCE is not RUNNING (status: $INSTANCE_STATUS)." >&2
  exit 1
fi

EXTERNAL_IPV6="$(gcloud compute instances describe "$INSTANCE" \
  --project="$PROJECT" --zone="$ZONE" \
  --format='value(networkInterfaces[0].ipv6AccessConfigs[0].externalIpv6)')"
if [[ -z "$EXTERNAL_IPV6" ]]; then
  echo "GCE instance $INSTANCE has no external IPv6 address." >&2
  exit 1
fi
if [[ ! "$EXTERNAL_IPV6" =~ ^[0-9A-Fa-f:]+$ ]]; then
  echo "Unexpected external IPv6 address: $EXTERNAL_IPV6" >&2
  exit 1
fi

BASE_URL="https://$HOSTNAME"
echo "Checking SSH-over-IAP access..."
if ! gcloud compute ssh "$INSTANCE" \
  --project="$PROJECT" --zone="$ZONE" --tunnel-through-iap --quiet \
  --command="true" >/dev/null 2>&1; then
  echo "IAP SSH is unavailable. Ensure the active account has IAP tunnel and VM SSH access; no service or firewall changes were made." >&2
  exit 1
fi

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if [[ -f "$ROOT_DIR/.env.cloudflare" ]]; then
  set -a
  # shellcheck disable=SC1090
  source "$ROOT_DIR/.env.cloudflare"
  set +a
fi
BUILD_DIR="$(mktemp -d)"
RELEASE_ID="$(date -u +%Y%m%d%H%M%S)-$$"
REMOTE_STAGE="/tmp/gatraframework-deploy-$RELEASE_ID"
trap 'rm -rf "$BUILD_DIR"' EXIT

echo "Building Linux/amd64 binary and web assets..."
(
  cd "$ROOT_DIR"
  bun run build
  ASSET_VERSION="$(python3 - "$ROOT_DIR/static/css/app.min.css" "$ROOT_DIR/static/js" <<'PY'
import hashlib
import pathlib
import sys

files = [pathlib.Path(sys.argv[1]), *sorted(pathlib.Path(sys.argv[2]).glob("*.js"))]
digest = hashlib.sha256()
for path in files:
    digest.update(path.as_posix().encode("utf-8"))
    digest.update(b"\0")
    digest.update(path.read_bytes())
    digest.update(b"\0")
print(digest.hexdigest()[:16])
PY
)"
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath \
      -ldflags "-X github.com/gatralaya/framework/internal/framework.assetVersion=$ASSET_VERSION" \
      -o "$BUILD_DIR/gatraframework" ./cmd/gatra
)
cp -a "$ROOT_DIR/static" "$ROOT_DIR/locales" "$BUILD_DIR/"
RELEASE_FILES=(gatraframework static locales)
if [[ -f "$ROOT_DIR/data/config.json" ]]; then
  python3 - "$ROOT_DIR/data/config.json" "$BUILD_DIR/site-config.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as source:
    config = json.load(source)
if not isinstance(config, dict):
    raise SystemExit("data/config.json must contain a JSON object.")
brand = config.get("brand", {})
if brand is None:
    brand = {}
if not isinstance(brand, dict):
    raise SystemExit("The brand value in data/config.json must be an object.")
selected = {}
for key in ("name", "icon"):
    value = brand.get(key, "")
    if not isinstance(value, str):
        raise SystemExit(f"The brand.{key} value in data/config.json must be a string.")
    if value:
        selected[key] = value
seo = config.get("seo", {})
if seo is None:
    seo = {}
if not isinstance(seo, dict):
    raise SystemExit("The seo value in data/config.json must be an object.")
seo_image = seo.get("image", "")
if not isinstance(seo_image, str):
    raise SystemExit("The seo.image value in data/config.json must be a string.")
with open(sys.argv[2], "w", encoding="utf-8") as target:
    json.dump(
        {"brand": selected, "seo": {"image": seo_image} if seo_image else {}},
        target,
        ensure_ascii=False,
        indent=2,
    )
    target.write("\n")
PY
  RELEASE_FILES+=(site-config.json)
fi
tar -czf "$BUILD_DIR/release.tar.gz" -C "$BUILD_DIR" "${RELEASE_FILES[@]}"

echo "Preparing upload to $INSTANCE ($PROJECT / $ZONE)..."
gcloud compute ssh "$INSTANCE" \
  --project="$PROJECT" --zone="$ZONE" --tunnel-through-iap \
  --command="mkdir -m 700 -p '$REMOTE_STAGE'"
gcloud compute scp \
  --project="$PROJECT" --zone="$ZONE" --tunnel-through-iap \
  "$BUILD_DIR/release.tar.gz" \
  "$ROOT_DIR/scripts/install-gce-release.sh" \
  "$INSTANCE:$REMOTE_STAGE/"

echo "Installing separate systemd service on port $PORT..."
gcloud compute ssh "$INSTANCE" \
  --project="$PROJECT" --zone="$ZONE" --tunnel-through-iap \
  --command="sudo bash '$REMOTE_STAGE/install-gce-release.sh' '$PORT' '$BASE_URL'"

TAG="gatraframework-$PORT"
RULE="allow-gatraframework-$PORT-cloudflare-v6"
echo "Adding a dedicated firewall rule for Cloudflare IPv6 only..."
gcloud compute instances add-tags "$INSTANCE" \
  --project="$PROJECT" --zone="$ZONE" --tags="$TAG"
if gcloud compute firewall-rules describe "$RULE" --project="$PROJECT" >/dev/null 2>&1; then
  gcloud compute firewall-rules update "$RULE" \
    --project="$PROJECT" \
    --rules="tcp:$PORT" --source-ranges="$CF_IPV6_RANGES" --target-tags="$TAG"
else
  gcloud compute firewall-rules create "$RULE" \
    --project="$PROJECT" --network=default --direction=INGRESS --action=ALLOW \
    --rules="tcp:$PORT" --source-ranges="$CF_IPV6_RANGES" --target-tags="$TAG"
fi

if [[ -z "${CF_API_TOKEN:-}" || -z "${CF_ZONE_ID:-}" ]]; then
  echo "CF_API_TOKEN and CF_ZONE_ID are required to purge the Cloudflare cache." >&2
  exit 1
fi

echo "Purging Cloudflare cache..."
if ! CF_RESPONSE="$(curl --silent --show-error --fail --request POST \
  "https://api.cloudflare.com/client/v4/zones/$CF_ZONE_ID/purge_cache" \
  --header "Authorization: Bearer $CF_API_TOKEN" \
  --header "Content-Type: application/json" \
  --data '{"purge_everything":true}')"; then
  echo "Cloudflare cache purge request failed." >&2
  exit 1
fi
if ! python3 -c 'import json, sys; raise SystemExit(0 if json.load(sys.stdin).get("success") is True else 1)' <<<"$CF_RESPONSE"; then
  echo "Cloudflare rejected the cache purge request." >&2
  exit 1
fi
echo "Cloudflare cache purge succeeded."

echo "Deployment complete. Configure Cloudflare:"
echo "  Proxied AAAA: $HOSTNAME -> $EXTERNAL_IPV6"
echo "  Origin Rule: match http.host eq \"$HOSTNAME\", override destination port to $PORT"
echo "  Origin protocol must be HTTP (for example, Cloudflare SSL mode Flexible)."
