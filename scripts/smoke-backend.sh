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

base_url=${SMOKE_BASE_URL:-}
if [[ -z "$base_url" ]]; then
  api_addr="127.0.0.1:${SMOKE_API_PORT:-18080}"
  calculator_addr="127.0.0.1:${SMOKE_CALCULATOR_PORT:-18081}"
  base_url="http://$api_addr"

  go build -o "$scratch/calculator" ./cmd/calculator
  go build -o "$scratch/api" ./cmd/api

  CALCULATOR_ADDR="$calculator_addr" "$scratch/calculator" >"$scratch/calculator.log" 2>&1 &
  calculator_pid=$!
  API_ADDR="$api_addr" CALCULATOR_SERVICE_URL="http://$calculator_addr" "$scratch/api" >"$scratch/api.log" 2>&1 &
  api_pid=$!
fi

calculate() {
  curl --silent --show-error --max-time 3 --output "$scratch/response.json" \
    --write-out '%{http_code}' -H 'Content-Type: application/json' \
    --data "$1" "${base_url%/}/api/calculate"
}

status=000
for (( attempt=0; attempt<30; attempt++ )); do
  if [[ -n "$api_pid" ]]; then
    kill -0 "$calculator_pid" "$api_pid"
  fi
  status=$(calculate '{"operation":"divide","a":7,"b":2}' 2>/dev/null) || status=000
  if [[ "$status" == 200 ]]; then
    break
  fi
  sleep 0.2
done
if [[ "$status" != 200 ]]; then
  printf 'API at %s did not become ready (HTTP %s).\n' "$base_url" "$status" >&2
  exit 1
fi

expect_response() {
  local payload=$1 expected_status=$2 assertion=$3 actual_status
  actual_status=$(calculate "$payload")
  if [[ "$actual_status" != "$expected_status" ]] || ! jq -e "$assertion" "$scratch/response.json" >/dev/null; then
    printf 'Unexpected HTTP %s for %s\n' "$actual_status" "$payload" >&2
    cat "$scratch/response.json" >&2
    return 1
  fi
}

expect_response '{"operation":"divide","a":7,"b":2}' 200 '. == {result: 3.5}'
expect_response '{"operation":"power","a":2,"b":8}' 200 '. == {result: 256}'
expect_response '{"operation":"power","a":2,"b":5000}' 200 '. == {scientific_result: "1.41246703214e+1505"}'
expect_response '{"operation":"sqrt","a":81}' 200 '. == {result: 9}'
expect_response '{"operation":"percentage","a":15,"b":200}' 200 '. == {result: 30}'
expect_response '{"operation":"divide","a":7,"b":0}' 422 '.error.code == "division_by_zero"'
expect_response '{"operation":"sqrt","a":-1}' 422 '.error.code == "invalid_operation_domain"'

echo 'Public API returned the expected arithmetic results and domain errors.'
