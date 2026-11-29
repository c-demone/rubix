#!/usr/bin/env bash
# First real deploy through the real backend: signs in, plans, optionally applies.
#   TENANT=<tenant id> SUB=<subscription id> scripts/demo.sh plan|apply|destroy
# Needs: go, terraform, az, jq, curl. Creates a resource group, a VNet and a subnet (free).
set -euo pipefail
: "${TENANT:?set TENANT}"; : "${SUB:?set SUB}"
ACTION="${1:-plan}"
cd "$(dirname "$0")/.."
make backend >/dev/null
export RUBIX_TOKEN="demo-token-$(openssl rand -hex 12)"
LOG=$(mktemp); bin/rubixd --port 0 >"$LOG" 2>&1 &
PID=$!; trap 'kill $PID 2>/dev/null' EXIT
for _ in $(seq 50); do PORT=$(sed -n 's/.*RUBIX_READY:\([0-9]*\).*/\1/p' "$LOG" | head -1); [ -n "$PORT" ] && break; sleep 0.2; done
[ -n "${PORT:-}" ] || { echo "backend did not start:"; cat "$LOG"; exit 1; }
API="http://127.0.0.1:$PORT"; H=(-H "Authorization: Bearer $RUBIX_TOKEN" -H "Content-Type: application/json")

CONN=$(curl -fsS "${H[@]}" -X POST "$API/connections" -d "$(jq -n --arg t "$TENANT" --arg s "$SUB" \
  '{name:"demo",provider:"azure",method:"interactive",tenant:$t,scope:$s}')" | jq -r .id)
echo "Signing in to Azure (a browser window opens)..."
curl -fsS "${H[@]}" -X POST "$API/connections/$CONN/login" >/dev/null

DIAGRAM=$(sed "s/__TENANT__/$TENANT/; s/__SUBSCRIPTION__/$SUB/" docs/examples/rg-only.ir.json)
BODY=$(jq -n --argjson d "$DIAGRAM" --arg c "$CONN" --arg a "$ACTION" --arg s "$SUB" '{diagram:$d,connection:$c,action:$a,confirm:$s}')
RUN=$(curl -fsS "${H[@]}" -X POST "$API/runs" -d "$BODY" | jq -r .id)
curl -fsSN "$API/runs/$RUN/events?token=$RUBIX_TOKEN" | while IFS= read -r l; do
  case "$l" in data:*) echo "${l#data: }" | jq -r 'select(.kind=="step" or .kind=="log" or .kind=="end") | "\(.kind)\t\(.step // "")\t\(.status // "")\t\(.message // "")"';; esac
done
