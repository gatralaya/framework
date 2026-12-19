#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"
SIM_DIR="$ROOT_DIR/.gce-sim"
MOUNT_DIR="$SIM_DIR/mount"
COMPOSE_FILE="$ROOT_DIR/compose.gce-sim.yaml"
PROJECT_NAME="gatra-gce-sim"

usage() {
  echo "Usage: $0 {up|down|status}" >&2
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "Required command not found: $1" >&2
    exit 1
  }
}

compose() {
  if [[ -z "${DOCKER_HOST:-}" ]]; then
    local runtime_dir="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}"
    local podman_socket="$runtime_dir/podman/podman.sock"
    if [[ -S "$podman_socket" ]]; then
      export DOCKER_HOST="unix://$podman_socket"
    fi
  fi
  docker-compose -p "$PROJECT_NAME" -f "$COMPOSE_FILE" "$@"
}

case "${1:-}" in
  up)
    require_command docker-compose
    require_command curl
    require_command openssl
    if [[ -z "${SIM_SESSION_SECRET:-}" ]]; then
      SIM_SESSION_SECRET="$(openssl rand -hex 32)"
      export SIM_SESSION_SECRET
    fi
    mkdir -p "$MOUNT_DIR/main" "$MOUNT_DIR/data"
    compose up --build -d
    for _ in {1..30}; do
      if curl --silent --fail --max-time 2 http://127.0.0.1:3000/health >/dev/null; then
        echo "Simulation is running at http://localhost:3000"
        docker stats --no-stream gatralaya-gce-sim
        exit 0
      fi
      sleep 1
    done
    compose logs --tail=100 app
    echo "Simulation health check failed." >&2
    exit 1
    ;;
  down)
    compose down
    ;;
  status)
    compose ps
    docker stats --no-stream gatralaya-gce-sim 2>/dev/null || true
    ;;
  *)
    usage
    exit 2
    ;;
esac
