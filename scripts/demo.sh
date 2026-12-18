#!/usr/bin/env bash
# First real deploy through the real backend: signs in, plans, optionally applies.
#   TENANT=<tenant id> SUB=<subscription id> scripts/demo.sh plan|apply|destroy
# Needs: go, tofu (or terraform 1.11+, picked in Settings › Engine), az, jq, curl. Creates a resource group, a VNet and a subnet (free).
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
NAME=$(echo "$DIAGRAM" | jq -r .metadata.name)

# run ACTION [extra JSON]: start a run and print its steps, logs and end;
# the raw events are kept in $EVENTS.
EVENTS=$(mktemp)
run() {
  local body
  body=$(jq -n --argjson d "$DIAGRAM" --arg c "$CONN" --arg a "$1" --argjson x "${2:-{\}}" '{diagram:$d,connection:$c,action:$a} + $x')
  local id; id=$(curl -fsS "${H[@]}" -X POST "$API/runs" -d "$body" | jq -r .id)
  : >"$EVENTS"
  curl -fsSN "$API/runs/$id/events?token=$RUBIX_TOKEN" | while IFS= read -r l; do
    case "$l" in data:*)
      echo "${l#data: }" >>"$EVENTS"
      echo "${l#data: }" | jq -r 'select(.kind=="step" or .kind=="log" or .kind=="end") | "\(.kind)\t\(.step // "")\t\(.status // "")\t\(.message // "")"';;
    esac
  done
}

if [ "$ACTION" = destroy ]; then
  # Destroy shows what it would remove first, then needs the diagram's name
  # and that exact list back.
  run destroy_preview
  EXPECT=$(jq -s '[.[] | select(.kind=="destroy_list") | .items[].addr]' "$EVENTS")
  echo "Destroy would remove:"; echo "$EXPECT" | jq -r '.[]' | sed 's/^/  /'
  [ "$(echo "$EXPECT" | jq length)" -gt 0 ] || { echo "Nothing to destroy."; exit 0; }
  read -r -p "Type the diagram's name ($NAME) to destroy: " TYPED
  run destroy "$(jq -n --arg n "$TYPED" --argjson e "$EXPECT" '{confirm:$n,expect:$e}')"
else
  run "$ACTION"
fi
