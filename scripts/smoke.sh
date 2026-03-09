#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:3000}"
TODAY="${TODAY:-$(date -u +%F)}"
FIRST_NAME="${FIRST_NAME:-Smoke}"
LAST_NAME="${LAST_NAME:-Test}"
PASSWORD="${PASSWORD:-strongpass123}"
CATEGORY_NAME="${CATEGORY_NAME:-Smoke Category}"
EXPENSE_NAME="${EXPENSE_NAME:-Smoke Expense}"
EXPENSE_AMOUNT="${EXPENSE_AMOUNT:-1599}"
EMAIL="${EMAIL:-smoke.$(date -u +%s)@example.com}"

require_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "missing required command: $1" >&2
    exit 1
  fi
}

request() {
  local method="$1"
  local path="$2"
  local body="${3:-}"
  local auth="${4:-}"

  local curl_args=(
    -sS
    -X "$method"
    "$BASE_URL$path"
    -H "Content-Type: application/json"
  )

  if [[ -n "$auth" ]]; then
    curl_args+=(-H "Authorization: Bearer $auth")
  fi

  if [[ -n "$body" ]]; then
    curl_args+=(-d "$body")
  fi

  curl "${curl_args[@]}" -w $'\n%{http_code}'
}

expect_status() {
  local name="$1"
  local expected="$2"
  local response="$3"
  local body status

  status="$(printf '%s' "$response" | tail -n1)"
  body="$(printf '%s' "$response" | sed '$d')"

  if [[ "$status" != "$expected" ]]; then
    echo "[$name] expected HTTP $expected, got $status" >&2
    printf '%s\n' "$body" | jq .
    exit 1
  fi

  printf '%s' "$body"
}

print_step() {
  printf '\n[%s]\n' "$1"
}

require_cmd curl
require_cmd jq

print_step "register account"
register_body="$(cat <<JSON
{
  "first_name":"$FIRST_NAME",
  "last_name":"$LAST_NAME",
  "email":"$EMAIL",
  "password":"$PASSWORD"
}
JSON
)"
register_response="$(request "POST" "/account/" "$register_body")"
register_json="$(expect_status "register" "201" "$register_response")"
printf '%s\n' "$register_json" | jq .
account_uuid="$(printf '%s' "$register_json" | jq -r '.data.account.uuid')"

print_step "login"
login_body="$(cat <<JSON
{
  "email":"$EMAIL",
  "password":"$PASSWORD"
}
JSON
)"
login_response="$(request "POST" "/login" "$login_body")"
login_json="$(expect_status "login" "200" "$login_response")"
printf '%s\n' "$login_json" | jq .
token="$(printf '%s' "$login_json" | jq -r '.data.access_token')"

print_step "create category"
create_category_body="$(cat <<JSON
{
  "name":"$CATEGORY_NAME",
  "description":"Created by smoke script"
}
JSON
)"
create_category_response="$(request "POST" "/category/" "$create_category_body" "$token")"
create_category_json="$(expect_status "create category" "201" "$create_category_response")"
printf '%s\n' "$create_category_json" | jq .
category_uuid="$(printf '%s' "$create_category_json" | jq -r '.data.uuid')"

print_step "create expense"
create_expense_body="$(cat <<JSON
{
  "amount":$EXPENSE_AMOUNT,
  "name":"$EXPENSE_NAME",
  "description":"Created by smoke script",
  "category_uuid":"$category_uuid",
  "spent_at":"$TODAY"
}
JSON
)"
create_expense_response="$(request "POST" "/expense/" "$create_expense_body" "$token")"
create_expense_json="$(expect_status "create expense" "201" "$create_expense_response")"
printf '%s\n' "$create_expense_json" | jq .
expense_uuid="$(printf '%s' "$create_expense_json" | jq -r '.data.uuid')"

print_step "filter expenses"
filter_body="$(cat <<JSON
{
  "category_uuid":"$category_uuid",
  "from":"$TODAY",
  "to":"$TODAY",
  "limit":25,
  "offset":0
}
JSON
)"
filter_response="$(request "POST" "/expense/filter" "$filter_body" "$token")"
filter_json="$(expect_status "filter expenses" "200" "$filter_response")"
printf '%s\n' "$filter_json" | jq .

count="$(printf '%s' "$filter_json" | jq '.data | length')"
if [[ "$count" -lt 1 ]]; then
  echo "expected non-empty filter result, got $count" >&2
  exit 1
fi

printf '\nsmoke ok: account=%s category=%s expense=%s date=%s\n' \
  "$account_uuid" "$category_uuid" "$expense_uuid" "$TODAY"
