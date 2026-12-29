#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# Target settings are populated from .env.gcp, .env.cloudflare, or the environment.
PROJECT=""
ZONE=""
INSTANCE=""
PORT=""
HOSTNAME=""
CLOUDFLARE_IPV6_RANGES=""

# Per-run state shared by the deployment stages.
BASE_URL=""
ACTIVE_ACCOUNT=""
INSTANCE_STATUS=""
EXTERNAL_IPV6=""
BUILD_DIR=""
RELEASE_ID=""
REMOTE_STAGE=""
PROD_ENV_FILE=""
BUMP_KIND="patch"
RELEASE_VERSION=""

usage() {
  cat <<'EOF'
Usage: scripts/deploy-gce.sh [--bump major|minor|patch]

Build and deploy GatraFramework to the configured GCE instance and port.
The release version is read from VERSION and defaults to patch when --bump is omitted.
The new firewall rule allows only Cloudflare IPv6 source ranges.

Copy .env.gcp.example to .env.gcp, .env.cloudflare.example to
.env.cloudflare, and .env.prod.example to .env.prod. Keep GCP/GATRA settings
in .env.gcp, CF_* settings in .env.cloudflare, and the complete production
runtime configuration in .env.prod.
The app's origin connection is HTTP; Cloudflare handles visitor HTTPS.
The deployment writes the runtime settings from .env.prod to
/etc/gatraframework/gatraframework.env; .env is not used for deployment.
This installs a separate service and does not stop or reconfigure gatralaya.
EOF
}

# Parse supported CLI options before loading deployment configuration.
parse_args() {
  while (($#)); do
    case "$1" in
      --help|-h)
        usage
        exit 0
        ;;
      --bump)
        if (($# < 2)); then
          echo "Missing value for --bump: expected major, minor, or patch." >&2
          exit 2
        fi
        BUMP_KIND="$2"
        shift 2
        ;;
      major|minor|patch)
        BUMP_KIND="$1"
        shift
        ;;
      *)
        echo "Unknown option: $1" >&2
        usage >&2
        exit 2
        ;;
    esac
  done
}

# Calculate the next semantic version without changing the working tree.
calculate_release_version() {
  case "$BUMP_KIND" in
    major|minor|patch) ;;
    *)
      echo "Invalid bump kind: $BUMP_KIND (expected major, minor, or patch)." >&2
      exit 2
      ;;
  esac

  local version_file="$ROOT_DIR/VERSION"
  local current
  if [[ -f "$version_file" ]]; then
    current="$(tr -d '[:space:]' <"$version_file")"
  else
    current="0.0.0"
  fi
  if [[ ! "$current" =~ ^([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
    echo "Invalid semantic version in $version_file: $current" >&2
    exit 2
  fi

  local major="${BASH_REMATCH[1]}"
  local minor="${BASH_REMATCH[2]}"
  local patch="${BASH_REMATCH[3]}"
  case "$BUMP_KIND" in
    major)
      major=$((major + 1))
      minor=0
      patch=0
      ;;
    minor)
      minor=$((minor + 1))
      patch=0
      ;;
    patch)
      patch=$((patch + 1))
      ;;
  esac
  RELEASE_VERSION="$major.$minor.$patch"
  if git -C "$ROOT_DIR" rev-parse "refs/tags/v$RELEASE_VERSION" >/dev/null 2>&1; then
    echo "Next release tag already exists: v$RELEASE_VERSION" >&2
    exit 2
  fi
  echo "Release version: $RELEASE_VERSION ($BUMP_KIND)."
}

# Persist and tag a release only after the uploaded app has been installed.
generate_release_notes() {
  local previous_tag
  previous_tag="$(git -C "$ROOT_DIR" describe --tags --abbrev=0 --match 'v[0-9]*' HEAD 2>/dev/null || true)"

  local commits
  local commit_format='- [`%h`](https://github.com/gatralaya/framework/commit/%H) — %s'
  if [[ -n "$previous_tag" ]]; then
    commits="$(git -C "$ROOT_DIR" log --reverse --pretty=format:"$commit_format" \
      --invert-grep --regexp-ignore-case --grep='^chore: release ' \
      "$previous_tag..HEAD")"
  else
    commits="$(git -C "$ROOT_DIR" log --reverse --pretty=format:"$commit_format" \
      --invert-grep --regexp-ignore-case --grep='^chore: release ' \
      HEAD)"
  fi

  if [[ -z "$commits" ]]; then
    commits="- Tidak ada perubahan tambahan."
  fi
  printf '## Release notes\n\n%s' "$commits"
}

persist_release_version() {
  printf '%s\n' "$RELEASE_VERSION" >"$ROOT_DIR/VERSION"

  if git -C "$ROOT_DIR" rev-parse --git-dir >/dev/null 2>&1; then
    local tag="v$RELEASE_VERSION"
    local branch
    if git -C "$ROOT_DIR" rev-parse "refs/tags/$tag" >/dev/null 2>&1; then
      echo "Release tag already exists: $tag" >&2
      exit 1
    fi

    branch="$(git -C "$ROOT_DIR" symbolic-ref --short HEAD 2>/dev/null || true)"
    if [[ -z "$branch" ]]; then
      echo "Cannot commit release version in detached HEAD state." >&2
      exit 1
    fi

    local release_notes
    release_notes="$(generate_release_notes)"
    local tag_message
    tag_message="Gatra Framework $tag"$'\n\n'"$release_notes"

    git -C "$ROOT_DIR" add -- VERSION
    if git -C "$ROOT_DIR" diff --cached --quiet -- VERSION; then
      echo "VERSION already contains $RELEASE_VERSION; no release commit needed."
    else
      git -C "$ROOT_DIR" commit \
        -m "chore: release $tag" \
        -m "$release_notes" \
        -m "Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>"
      echo "Committed release version $RELEASE_VERSION on branch $branch."
    fi

    if git -C "$ROOT_DIR" remote get-url origin >/dev/null 2>&1; then
      git -C "$ROOT_DIR" push origin "HEAD:$branch"
      echo "Pushed branch $branch to GitHub."
    else
      echo "No git origin configured; release commit remains local on branch $branch." >&2
    fi

    git -C "$ROOT_DIR" tag -a "$tag" --cleanup=verbatim -m "$tag_message"
    echo "Created annotated release tag: $tag"
    if git -C "$ROOT_DIR" remote get-url origin >/dev/null 2>&1; then
      git -C "$ROOT_DIR" push origin "refs/tags/$tag"
      echo "Pushed release tag to GitHub: $tag"
      gh release create "$tag" \
        --repo gatralaya/framework \
        --title "Gatra Framework $tag" \
        --notes "$release_notes"
      echo "Created GitHub release: $tag"
    else
      echo "No git origin configured; release tag remains local: $tag" >&2
    fi
  fi
}

# Fail early on missing settings and values that would make deploy unsafe.
validate_config() {
  local name
  for name in GCP_PROJECT GCP_ZONE GCP_INSTANCE GATRA_PORT GATRA_HOSTNAME CF_IPV6_RANGES; do
    if [[ -z "${!name:-}" ]]; then
      echo "Missing required deployment setting: $name (set it in .env.gcp or the environment)." >&2
      exit 2
    fi
  done

  if [[ ! "$HOSTNAME" =~ ^[A-Za-z0-9.-]+\.[A-Za-z]{2,}$ ]]; then
    echo "Invalid hostname: $HOSTNAME" >&2
    exit 2
  fi
  if [[ ! "$PORT" =~ ^[0-9]+$ ]] || (( PORT < 1024 || PORT > 65535 )); then
    echo "Invalid GATRA_PORT: $PORT (must be between 1024 and 65535)." >&2
    exit 2
  fi
}

# Report missing local tools with the command name required by deployment.
require_command() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "Required command not found: $1" >&2
    exit 1
  }
}

# Check for all local tools used to build and deploy a release.
check_dependencies() {
  local command
  for command in go bun gcloud tar python3 curl gh; do
    require_command "$command"
  done
}

check_gcloud_auth() {
  ACTIVE_ACCOUNT="$(gcloud auth list --filter=status:ACTIVE --format='value(account)')"
  if [[ -z "$ACTIVE_ACCOUNT" ]]; then
    echo "No active gcloud account. Run 'gcloud auth login' first." >&2
    exit 1
  fi
}

check_github_auth() {
  if ! gh auth status >/dev/null 2>&1; then
    echo "GitHub CLI is not authenticated. Run 'gh auth login' first." >&2
    exit 1
  fi
}

check_instance() {
  INSTANCE_STATUS="$(gcloud compute instances describe "$INSTANCE" \
    --project="$PROJECT" --zone="$ZONE" --format='value(status)')"
  if [[ "$INSTANCE_STATUS" != "RUNNING" ]]; then
    echo "GCE instance $INSTANCE is not RUNNING (status: $INSTANCE_STATUS)." >&2
    exit 1
  fi
}

get_instance_ipv6() {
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
}

check_iap_ssh() {
  echo "Checking SSH-over-IAP access..."
  if ! gcloud compute ssh "$INSTANCE" \
    --project="$PROJECT" --zone="$ZONE" --tunnel-through-iap --quiet \
    --command="true" >/dev/null 2>&1; then
    echo "IAP SSH is unavailable. Ensure the active account has IAP tunnel and VM SSH access; no service or firewall changes were made." >&2
    exit 1
  fi
}

# Collect target details and confirm the VM is reachable before deployment.
preflight() {
  check_dependencies
  check_gcloud_auth
  check_github_auth
  check_instance
  get_instance_ipv6
  BASE_URL="https://$HOSTNAME"
  check_iap_ssh
}

# Reject settings belonging to another provider before sourcing the config file.
validate_config_file() {
  local file="$1"
  shift
  local line name allowed

  [[ -f "$file" ]] || return 0
  while IFS= read -r line || [[ -n "$line" ]]; do
    line="${line#"${line%%[![:space:]]*}"}"
    [[ -z "$line" || "$line" == \#* ]] && continue
    if [[ ! "$line" =~ ^(export[[:space:]]+)?([A-Za-z_][A-Za-z0-9_]*)= ]]; then
      echo "Invalid setting in $file; expected KEY=value." >&2
      return 2
    fi
    name="${BASH_REMATCH[2]}"
    for allowed in "$@"; do
      [[ "$name" == "$allowed" ]] && break
    done
    if [[ "$allowed" != "$name" ]]; then
      echo "Setting $name does not belong in $file." >&2
      return 2
    fi
  done <"$file"
}

# Validate the full production runtime file without sourcing secrets or executing shell code.
validate_prod_env() {
  if [[ ! -f "$ROOT_DIR/.env.prod" ]]; then
    echo "Missing .env.prod; copy .env.prod.example and set the required runtime values." >&2
    return 2
  fi
  if ! awk -v prod_file="$ROOT_DIR/.env.prod" -v validate_only=1 \
    -f "$ROOT_DIR/scripts/write-gce-env.awk" >/dev/null; then
    echo "Invalid production runtime settings in .env.prod." >&2
    return 2
  fi
}

# Preserve shell-provided values while loading the local configs; environment
# variables intentionally take precedence over values in either file.
load_deploy_config() {
  local name
  local -a variables=(GCP_PROJECT GCP_ZONE GCP_INSTANCE GATRA_PORT GATRA_HOSTNAME CF_IPV6_RANGES CF_API_TOKEN CF_ZONE_ID)
  local -a was_set=()
  local -a values=()

  for name in "${variables[@]}"; do
    if [[ -v "$name" ]]; then
      was_set+=(true)
      values+=("${!name}")
    else
      was_set+=(false)
      values+=("")
    fi
  done

  if [[ -f "$ROOT_DIR/.env.gcp" ]]; then
    validate_config_file "$ROOT_DIR/.env.gcp" \
      GCP_PROJECT GCP_ZONE GCP_INSTANCE GATRA_PORT GATRA_HOSTNAME || return
    set -a
    # shellcheck disable=SC1090
    source "$ROOT_DIR/.env.gcp"
    set +a
  fi

  if [[ -f "$ROOT_DIR/.env.cloudflare" ]]; then
    validate_config_file "$ROOT_DIR/.env.cloudflare" \
      CF_IPV6_RANGES CF_API_TOKEN CF_ZONE_ID || return
    set -a
    # shellcheck disable=SC1090
    source "$ROOT_DIR/.env.cloudflare"
    set +a
  fi

  for name in "${!variables[@]}"; do
    if [[ "${was_set[$name]}" == "true" ]]; then
      printf -v "${variables[$name]}" '%s' "${values[$name]}"
      export "${variables[$name]}"
    fi
  done
}

# Map the external configuration names to the internal names used by deploy stages.
apply_config() {
  PROJECT="${GCP_PROJECT:-}"
  ZONE="${GCP_ZONE:-}"
  INSTANCE="${GCP_INSTANCE:-}"
  PORT="${GATRA_PORT:-}"
  HOSTNAME="${GATRA_HOSTNAME:-}"
  CLOUDFLARE_IPV6_RANGES="${CF_IPV6_RANGES:-}"
}

# Create a unique local build directory and matching remote staging path.
create_build_dir() {
  BUILD_DIR="$(mktemp -d)"
  RELEASE_ID="$(date -u +%Y%m%d%H%M%S)-$$"
  REMOTE_STAGE="/tmp/gatraframework-deploy-$RELEASE_ID"
}

# Stage the authoritative production runtime configuration.
prepare_prod_env() {
  validate_prod_env

  local prod_env="$BUILD_DIR/prod.env"
  cp "$ROOT_DIR/.env.prod" "$prod_env"
  chmod 0600 "$prod_env"
  PROD_ENV_FILE="$prod_env"
  echo "Prepared authoritative .env.prod runtime configuration for deployment."
}

# Remove local build artifacts whether deployment succeeds or fails.
cleanup() {
  if [[ -n "$BUILD_DIR" && -d "$BUILD_DIR" ]]; then
    rm -rf "$BUILD_DIR"
  fi
}

# Build the Linux binary and frontend assets, embedding a content-based asset version.
build_release() {
  echo "Building Linux/amd64 binary and web assets..."
  (
    cd "$ROOT_DIR"
    bun run build
    local asset_version
    asset_version="$(python3 - "$ROOT_DIR/static/css/app.min.css" "$ROOT_DIR/static/js" <<'PY'
import hashlib
import pathlib
import sys

files = [
    pathlib.Path(sys.argv[1]),
    *sorted(pathlib.Path(sys.argv[2]).rglob("*.js")),
]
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
        -ldflags "-X github.com/gatralaya/framework/internal/framework/core.assetVersion=$asset_version -X github.com/gatralaya/framework/internal/framework/core.appVersion=$RELEASE_VERSION" \
        -o "$BUILD_DIR/gatraframework" ./cmd/gatra
  )

  cp -a "$ROOT_DIR/static" "$ROOT_DIR/locales" "$BUILD_DIR/"
}

# Keep only public branding and SEO image settings in the release config.
write_site_config() {
  python3 - "$ROOT_DIR/config.json" "$BUILD_DIR/site-config.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as source:
    config = json.load(source)
if not isinstance(config, dict):
    raise SystemExit("config.json must contain a JSON object.")
brand = config.get("brand", {})
if brand is None:
    brand = {}
if not isinstance(brand, dict):
    raise SystemExit("The brand value in config.json must be an object.")
selected = {}
for key in ("name", "icon"):
    value = brand.get(key, "")
    if not isinstance(value, str):
        raise SystemExit(f"The brand.{key} value in config.json must be a string.")
    if value:
        selected[key] = value
seo = config.get("seo", {})
if seo is None:
    seo = {}
if not isinstance(seo, dict):
    raise SystemExit("The seo value in config.json must be an object.")
exclude = config.get("exclude", [])
if exclude is None:
    exclude = []
if not isinstance(exclude, list) or any(not isinstance(item, str) for item in exclude):
    raise SystemExit("The exclude value in config.json must be an array of strings.")
seo_image = seo.get("image", "")
if not isinstance(seo_image, str):
    raise SystemExit("The seo.image value in config.json must be a string.")
# Banner/info bersifat publik, jadi ikut disalin agar tampil di production.
banner_keys = ("banner", "announcement", "info", "notice", "topbar", "top_banner", "promo")
banner_config = {}
for key in banner_keys:
    value = config.get(key)
    if value is None:
        continue
    if not isinstance(value, (dict, str)):
        raise SystemExit(f"The {key} value in config.json must be an object or string.")
    banner_config[key] = value
with open(sys.argv[2], "w", encoding="utf-8") as target:
    payload = {
        "exclude": exclude,
        "brand": selected,
        "seo": {"image": seo_image} if seo_image else {},
    }
    payload.update(banner_config)
    json.dump(
        payload,
        target,
        ensure_ascii=False,
        indent=2,
    )
    target.write("\n")
PY
}

# Assemble the binary, static assets, locales, and optional site config into one bundle.
package_release() {
  local release_files=(gatraframework static locales)
  if ! find "$BUILD_DIR/static/js/chunks" \
    -maxdepth 1 -type f -name 'docs-mermaid.core-*.js' -print -quit 2>/dev/null | grep -q .; then
    echo "Mermaid core chunk is missing from the release assets." >&2
    return 1
  fi
  if [[ -f "$ROOT_DIR/config.json" ]]; then
    write_site_config
    release_files+=(site-config.json)
  fi
  tar -czf "$BUILD_DIR/release.tar.gz" -C "$BUILD_DIR" "${release_files[@]}"
  if ! tar -tzf "$BUILD_DIR/release.tar.gz" |
    grep -E '^static/js/chunks/docs-mermaid\.core-[^/]+\.js$' >/dev/null; then
    echo "Mermaid core chunk was not included in the release archive." >&2
    return 1
  fi
}

# Stage the bundle and installer on the VM over IAP.
upload_release() {
  local upload_files=("$BUILD_DIR/release.tar.gz" "$ROOT_DIR/scripts/install-gce-release.sh")
  upload_files+=("$ROOT_DIR/scripts/write-gce-env.awk" "$PROD_ENV_FILE")

  echo "Preparing upload to $INSTANCE ($PROJECT / $ZONE)..."
  gcloud compute ssh "$INSTANCE" \
    --project="$PROJECT" --zone="$ZONE" --tunnel-through-iap \
    --command="mkdir -m 700 -p '$REMOTE_STAGE'"
  gcloud compute scp \
    --project="$PROJECT" --zone="$ZONE" --tunnel-through-iap \
    "${upload_files[@]}" \
    "$INSTANCE:$REMOTE_STAGE/"
}

# Run the uploaded installer with the selected app port and public base URL.
install_release() {
  local command="sudo bash '$REMOTE_STAGE/install-gce-release.sh' '$PORT' '$BASE_URL' '$REMOTE_STAGE/prod.env'"

  echo "Installing separate systemd service on port $PORT..."
  gcloud compute ssh "$INSTANCE" \
    --project="$PROJECT" --zone="$ZONE" --tunnel-through-iap \
    --command="$command"
}

# Allow the app port only from Cloudflare IPv6 ranges using a dedicated VM tag.
configure_firewall() {
  local tag="gatraframework-$PORT"
  local rule="allow-gatraframework-$PORT-cloudflare-v6"

  echo "Adding a dedicated firewall rule for Cloudflare IPv6 only..."
  gcloud compute instances add-tags "$INSTANCE" \
    --project="$PROJECT" --zone="$ZONE" --tags="$tag"
  if gcloud compute firewall-rules describe "$rule" --project="$PROJECT" >/dev/null 2>&1; then
    gcloud compute firewall-rules update "$rule" \
      --project="$PROJECT" \
      --rules="tcp:$PORT" --source-ranges="$CLOUDFLARE_IPV6_RANGES" --target-tags="$tag"
  else
    gcloud compute firewall-rules create "$rule" \
      --project="$PROJECT" --network=default --direction=INGRESS --action=ALLOW \
      --rules="tcp:$PORT" --source-ranges="$CLOUDFLARE_IPV6_RANGES" --target-tags="$tag"
  fi
}

# Purge cached responses after installing the new release.
purge_cloudflare_cache() {
  local response
  if [[ -z "${CF_API_TOKEN:-}" || -z "${CF_ZONE_ID:-}" ]]; then
    echo "CF_API_TOKEN and CF_ZONE_ID are required to purge the Cloudflare cache." >&2
    exit 1
  fi

  echo "Purging Cloudflare cache..."
  if ! response="$(curl --silent --show-error --fail --request POST \
    "https://api.cloudflare.com/client/v4/zones/$CF_ZONE_ID/purge_cache" \
    --header "Authorization: Bearer $CF_API_TOKEN" \
    --header "Content-Type: application/json" \
    --data '{"purge_everything":true}')"; then
    echo "Cloudflare cache purge request failed." >&2
    exit 1
  fi
  if ! python3 -c 'import json, sys; raise SystemExit(0 if json.load(sys.stdin).get("success") is True else 1)' <<<"$response"; then
    echo "Cloudflare rejected the cache purge request." >&2
    exit 1
  fi
  echo "Cloudflare cache purge succeeded."
}

print_deployment_instructions() {
  echo "Deployment complete (v$RELEASE_VERSION). Configure Cloudflare:"
  echo "  Proxied AAAA: $HOSTNAME -> $EXTERNAL_IPV6"
  echo "  Origin Rule: match http.host eq \"$HOSTNAME\", override destination port to $PORT"
  echo "  Origin protocol must be HTTP (for example, Cloudflare SSL mode Flexible)."
}

print_server_and_disk_status() {
  local vm_status remote_command
  vm_status="$(gcloud compute instances describe "$INSTANCE" \
    --project="$PROJECT" --zone="$ZONE" --format='value(status)')"
  printf 'Final server and disk status (%s / %s):\n' "$INSTANCE" "$PROJECT"
  printf '  VM: %s\n' "$vm_status"
  if [[ "$vm_status" != "RUNNING" ]]; then
    echo "Expected the deployment VM to be RUNNING." >&2
    return 1
  fi

  remote_command="$(cat <<'EOF'
set -u
status=0
service_status="$(systemctl is-active gatraframework.service 2>/dev/null || true)"
health_code="$(curl --silent --max-time 10 --output /dev/null \
  --write-out '%{http_code}' "http://127.0.0.1:$GATRA_PORT/health" || true)"
mount_info="$(findmnt --noheadings --output TARGET,SOURCE,FSTYPE \
  --mountpoint /opt/gatralaya/data 2>/dev/null || true)"

printf '  Service: %s\n' "${service_status:-unknown}"
printf '  Health: HTTP %s\n' "${health_code:-unavailable}"
if [[ -n "$mount_info" ]]; then
  printf '  Data disk mount: %s\n' "$mount_info"
  if ! df -h / /opt/gatralaya/data; then
    status=1
  fi
else
  echo '  Data disk mount: missing at /opt/gatralaya/data'
  if ! df -h /; then
    status=1
  fi
  status=1
fi

if [[ "$service_status" != "active" || "$health_code" != "200" ]]; then
  status=1
fi
exit "$status"
EOF
)"
  remote_command="GATRA_PORT='$PORT'
$remote_command"
  gcloud compute ssh "$INSTANCE" \
    --project="$PROJECT" --zone="$ZONE" --tunnel-through-iap \
    --command="$remote_command"
}

# Execute deployment stages in order; always remove the local temporary build.
main() {
  parse_args "$@"
  load_deploy_config
  apply_config
  validate_config
  validate_prod_env
  preflight
  create_build_dir
  trap cleanup EXIT

  prepare_prod_env
  calculate_release_version
  build_release
  package_release
  upload_release
  install_release
  persist_release_version
  configure_firewall
  purge_cloudflare_cache
  print_deployment_instructions
  print_server_and_disk_status
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
