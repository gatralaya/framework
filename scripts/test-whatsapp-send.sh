#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:3000}"
USERNAME="${USERNAME:-}"
TOKEN="${TOKEN:-}"
TO="${TO:-}"
TEXT="${TEXT:-Test dari API WhatsApp}"
TYPE="${TYPE:-text}"

if [[ -z "$TOKEN" ]]; then
  echo "TOKEN is required" >&2
  exit 1
fi
if [[ -z "$TO" ]]; then
  echo "TO is required" >&2
  exit 1
fi

if [[ -n "$USERNAME" ]]; then
  URL="$BASE_URL/$USERNAME/api/whatsapp/send"
else
  URL="$BASE_URL/api/whatsapp/send"
fi

PAYLOAD=$(cat <<EOF
{"to":"$TO","type":"$TYPE","text":"$TEXT"}
EOF
)

curl -sS -i -X POST "$URL" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "$PAYLOAD"
echo
