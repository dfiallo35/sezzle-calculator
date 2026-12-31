#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../backend"
scratch=$(mktemp -d)
calculator_pid=
api_pid=

cleanup() {
  local status=$?
  for pid in "$api_pid" "$calculator_pid"; do
    if [[ -n "$pid" ]]; then
      kill "$pid" 2>/dev/null || true
      wait "$pid" 2>/dev/null || true
    fi
  done
  if (( status != 0 )); then
    for logfile in "$scratch/api.log" "$scratch/calculator.log"; do
      if [[ -f "$logfile" ]]; then
        cat "$logfile" >&2
      fi
    done
  fi
  rm -r -- "$scratch"
}
trap cleanup EXIT

api_addr="127.0.0.1:${SMOKE_API_PORT:-18080}"
calculator_addr="127.0.0.1:${SMOKE_CALCULATOR_PORT:-18081}"
go build -o "$scratch/calculator" ./cmd/calculator
go build -o "$scratch/api" ./cmd/api

CALCULATOR_ADDR="$calculator_addr" "$scratch/calculator" >"$scratch/calculator.log" 2>&1 &
calculator_pid=$!
API_ADDR="$api_addr" CALCULATOR_SERVICE_URL="http://$calculator_addr" "$scratch/api" >"$scratch/api.log" 2>&1 &
api_pid=$!

calculate() {
  curl --silent --show-error --max-time 3 --output "$scratch/response.json" \
    --write-out '%{http_code}' -H 'Content-Type: application/json' \
    --data "$1" "http://$api_addr/api/calculate"
}

status=
for (( attempt=0; attempt<30; attempt++ )); do
  kill -0 "$calculator_pid" "$api_pid"
  status=$(calculate '{"operation":"divide","a":7,"b":2}' 2>/dev/null) || status=
  if [[ "$status" == 200 ]]; then
    break
  fi
  sleep 0.2
done
[[ "$status" == 200 ]]
jq -e '. == {result: 3.5}' "$scratch/response.json" >/dev/null

status=$(calculate '{"operation":"divide","a":7,"b":0}')
[[ "$status" == 422 ]]
jq -e '.error.code == "division_by_zero"' "$scratch/response.json" >/dev/null

echo 'Public API returned 3.5 for 7 ÷ 2 and HTTP 422 for division by zero.'
