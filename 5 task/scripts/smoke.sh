#!/bin/sh
set +x
set -eu
umask 077

cd "$(dirname "$0")/.."
temp_dir=$(mktemp -d)
pid=
cleanup() {
  if [ -n "$pid" ]; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
  rm -rf "$temp_dir"
}
trap cleanup EXIT
trap 'exit 1' INT TERM

smoke_address=${SMS_SMOKE_ADDR:-127.0.0.1:18080}
case "$smoke_address" in
  127.0.0.1:*) port=${smoke_address#127.0.0.1:} ;;
  *) port= ;;
esac
case "$port" in
  ''|*[!0-9]*|??????*) port=0 ;;
esac
if [ "$port" -lt 1 ] || [ "$port" -gt 65535 ]; then
  printf '%s\n' 'SMS_SMOKE_ADDR должен содержать 127.0.0.1 и порт от 1 до 65535.' >&2
  exit 1
fi

local_curl() {
  curl --disable --noproxy '*' --proto '=http' "$@"
}
set -a
. ./.env.example
set +a

new_token() {
  token=$(od -An -N32 -tx1 /dev/urandom | tr -d '[:space:]')
  if [ "${#token}" -ne 64 ]; then
    printf '%s\n' 'Не удалось создать временный токен для smoke-теста.' >&2
    return 1
  fi
  printf '%s\n' "$token"
}
gateway_token=$(new_token)
monitoring_token=$(new_token)
printf 'Authorization: Bearer %s\n' "$gateway_token" >"$temp_dir/gateway.headers"
printf 'Authorization: Bearer %s\n' "$monitoring_token" >"$temp_dir/monitoring.headers"
printf '%s\n' "$gateway_token" "$monitoring_token" >"$temp_dir/tokens"
export SMS_LISTEN_ADDR="$smoke_address"
export SMS_JOURNAL_PATH="$temp_dir/attempts.jsonl"
base_url="http://$SMS_LISTEN_ADDR"
go build -o "$temp_dir/sms-parser" ./cmd/sms-parser
SMS_GATEWAY_TOKEN="$gateway_token" SMS_MONITORING_TOKEN="$monitoring_token" \
  "$temp_dir/sms-parser" >"$temp_dir/stdout" 2>"$temp_dir/stderr" &
pid=$!

remaining=50
until grep -Fq '"outcome":"server_started"' "$temp_dir/stderr" &&
  kill -0 "$pid" 2>/dev/null &&
  local_curl -fsS --max-time 1 "$base_url/ready" >"$temp_dir/ready.json" 2>/dev/null; do
  remaining=$((remaining - 1))
  if [ "$remaining" -eq 0 ] || ! kill -0 "$pid" 2>/dev/null; then
    printf '%s\n' 'Сервис не достиг готовности.' >&2
    exit 1
  fi
  sleep 0.1
done

post() {
  label=$1
  expected_code=$2
  body=$3
  shift 3
  result_path="$temp_dir/$label.json"
  code=$(local_curl -sS --max-time 5 -o "$result_path" -w '%{http_code}' \
    -H 'Content-Type: application/json' --data-binary "$body" "$@" "$base_url/api/v1/sms/parse")
  printf '%s → HTTP %s\n' "$label" "$code"
  [ "$code" = "$expected_code" ]
}

auth="@$temp_dir/gateway.headers"
post parsed 200 '{"message_id":"sms-42","text":"Разблокируйте карту 0007"}' -H "$auth"
post manual 200 '{"message_id":"sms-43","text":"Заблокируйте карту 1234 и карту 5678"}' -H "$auth"
post invalid 400 '{"message_id":"sms-44","text":' -H "$auth"
post no_auth 401 '{"message_id":"sms-45","text":"Разблокируйте карту 0007"}'

[ "$(cat "$temp_dir/parsed.json")" = '{"message_id":"sms-42","status":"parsed","operation":"unblock","card_last4":"0007"}' ]
[ "$(cat "$temp_dir/manual.json")" = '{"message_id":"sms-43","status":"manual_review","reason":"ambiguous_card"}' ]
grep -Eq '^\{"code":"invalid_request","request_id":"req-[^"]+"\}$' "$temp_dir/invalid.json"
grep -Eq '^\{"code":"unauthenticated","request_id":"req-[^"]+"\}$' "$temp_dir/no_auth.json"
cat "$temp_dir/parsed.json" "$temp_dir/manual.json" >"$temp_dir/expected.jsonl"
cmp -s "$temp_dir/expected.jsonl" "$SMS_JOURNAL_PATH"

local_curl -fsS --max-time 5 -H "@$temp_dir/monitoring.headers" "$base_url/metrics" >"$temp_dir/metrics"
grep -Fxq 'sms_parser_http_requests_total{status="200",outcome="parsed"} 1' "$temp_dir/metrics"
grep -Fxq 'sms_parser_http_requests_total{status="200",outcome="manual_review"} 1' "$temp_dir/metrics"
grep -Fxq 'sms_parser_http_requests_total{status="400",outcome="invalid_request"} 1' "$temp_dir/metrics"
grep -Fxq 'sms_parser_http_requests_total{status="401",outcome="unauthenticated"} 1' "$temp_dir/metrics"
if grep -Fqf "$temp_dir/tokens" "$temp_dir/"*.json "$SMS_JOURNAL_PATH" \
  "$temp_dir/metrics" "$temp_dir/stdout" "$temp_dir/stderr"; then
  printf '%s\n' 'Тестовый токен обнаружен в выходных данных.' >&2
  exit 1
elif [ "$?" -ne 1 ]; then
  printf '%s\n' 'Не удалось проверить выходные данные.' >&2
  exit 1
fi
printf '%s\n' 'Проверены ответы HTTP, журнал и метрики.'
