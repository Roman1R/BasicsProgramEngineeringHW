# Банковский SMS-парсер

Учебный проект по программной инженерии, вариант 3 (Go). Сервис принимает SMS от шлюза по HTTP, извлекает операцию и последние четыре цифры карты либо возвращает причину ручного разбора. Перед ответом `200` сервис записывает результат попытки в JSONL. Решение по карте принимает оператор.

## Что проверять по каждому заданию

| ДЗ | Условие и материалы | Как сверить с заданием |
|---|---|---|
| 1 | [Условие](1%20task/Задание%20по%20вебинару%201.txt), [книга `task1.xlsx`](1%20task/task1.xlsx), [прототип `sms_parser.go`](sms_parser.go) | Проверьте титульный лист, постановку задачи, границы продукта, заинтересованные стороны и сценарии. Сопоставьте характеристики качества с проверяемыми критериями, рисками и первичным бэклогом. |
| 2 | [Условие](2%20task/задание2_3.txt), [книга `task2.xlsx`](2%20task/task2.xlsx) | Найдите функциональные и нефункциональные требования, ограничения и допущения, критерии приёмки, неопределённости и решения. Проследите несколько требований до критерия проверки и будущего компонента или задачи по матрице трассировки. |
| 3 | [Условие](3%20task/task3.md), [путеводитель по архитектуре](3%20task/README.md), [OpenAPI](3%20task/docs/openapi.yaml) | Откройте схему слоёв, обе C4-диаграммы и пояснительную записку по ссылкам в путеводителе. Сопоставьте дефекты прототипа с решениями и проследите запрос через компоненты. В OpenAPI 3.0.3 проверьте структуру запроса, ограничения, примеры и коды ответа. |
| 4 | [Условие](4%20task/hometask4.md), [Go-модуль и описание реализации](4%20task/README.md), [протокол проверок](4%20task/docs/checks.md) | Соберите модуль и проверьте реальный POST. Сопоставьте слои с ДЗ 3 и найдите в коде внешнюю конфигурацию, отдельные правила разбора, обработку ошибок, безопасную запись в режиме добавления и структурированную диагностику. |
| 5 | [Условие](5%20task/task5.txt), [Go-модуль](5%20task/README.md), [описание тестов](5%20task/docs/task5.md) | Запустите дополнительный юнит-тест и интеграционный тест, затем весь набор. Юнит-тест проверяет отказ до записи при неожиданном результате парсера. Интеграционный тест проверяет оба ответа HTTP и сохранение истории JSONL при повторном открытии файла. |

Книги ДЗ 1 и 2 можно открыть в Excel или LibreOffice. Диаграммы ДЗ 3 находятся в блоках Mermaid в Markdown. Откройте их в редакторе с предпросмотром Mermaid и проверьте YAML в редакторе OpenAPI. ДЗ 4 и 5 — самостоятельные Go-модули. Для проверки конкретной сдачи используйте папку соответствующего задания.

Связь заданий разбирает [карта знаний](sms_project_guide/knowledge_map.md).

## Подготовка среды

1. Распакуйте проект и откройте терминал в папке с этим `README.md`. Команды рассчитаны на macOS, Linux или Linux в WSL. Сохраните кавычки вокруг путей с пробелами.
2. Установите Go **1.22 или новее** и откройте новый терминал после установки. Оба модуля используют стандартную библиотеку. [Установка Go](https://go.dev/doc/install)
3. Проверьте команды ниже. Для HTTP нужен `curl` с поддержкой `--header @-` (7.55.0 или новее), для необязательной проверки HTTPS — `openssl`, для `go test -race` — поддерживаемая платформа и доступный C-компилятор. [Руководство curl](https://curl.se/docs/manpage.html#-H)

```sh
pwd
ls
go version
curl --version
```

В выводе `ls` должны быть `sms_parser.go` и папки `1 task`–`5 task`. В ДЗ 4 и 5 шаблон `.env.example` скрыт. Проверьте его наличие с помощью `ls -a "4 task" "5 task"`, если проект получен архивом.

### Сборка прототипа ДЗ 1

Из корня проекта соберите один исходный файл во временный каталог.

```sh
(
  set -eu
  prototype_dir=$(mktemp -d "${TMPDIR:-/tmp}/sms-prototype-check.XXXXXXXX")
  trap 'rm -f -- "$prototype_dir/sms-prototype"; rmdir "$prototype_dir"' EXIT
  go build -o "$prototype_dir/sms-prototype" sms_parser.go
  printf '%s\n' 'Прототип ДЗ 1 собран.'
)
```

Для разбора ДЗ 1 откройте исходник. Прототип читает консоль в бесконечном цикле, выводит входные данные и пишет в фиксированный путь `/tmp/parsed.txt`. Сборка выше подтверждает компиляцию без запуска этого цикла.

## Автоматические проверки

Из корня проекта выполните оба блока. Каждый переходит в свой каталог с `go.mod` и возвращает оболочку в корень при завершении.

### ДЗ 4. Сборка, тесты и smoke

```sh
(
  set -eu
  cd "4 task"
  go mod verify
  go test -count=1 ./...
  go vet ./...
  sh scripts/smoke.sh
)
```

### ДЗ 5. Юнит-тест, интеграционный тест и весь набор

```sh
(
  set -eu
  cd "5 task"
  go mod verify
  go test -count=1 -v -run '^TestExecuteRejectsUnexpectedStatusBeforeAppend$' ./internal/application
  go test -count=1 -v -run '^TestJournalHistoryAcrossHandlerRestart$' ./internal/adapters/inbound/http
  go test -count=1 ./...
  go vet ./...
  sh scripts/smoke.sh
)
```

Ожидайте `PASS` для двух выбранных тестов и `ok` у пакетов с тестами. Запись `[no test files]` у пакета без тестовых файлов штатна. `go vet` обычно завершается без вывода. Каждый smoke-тест собирает и запускает собственный сервер на `127.0.0.1:18080`, генерирует временные токены, проверяет два ответа `200`, `400`, `401`, две строки JSONL и метрики. При успехе он сообщает «Проверены ответы HTTP, журнал и метрики.» и останавливает свой процесс. Если порт занят, повторите из каталога нужного модуля с другим локальным портом.

```sh
SMS_SMOKE_ADDR=127.0.0.1:18081 sh scripts/smoke.sh
```

### Проверка гонок

Выполните из корня проекта при наличии C-компилятора.

```sh
(cd "4 task" && go test -race -count=1 ./...)
(cd "5 task" && go test -race -count=1 ./...)
```

Проверки `429`, сбоя записи с `503`, частичной записи и конкурентного добавления в журнал входят в тесты. Названия и ожидаемые результаты приведены в протоколах [ДЗ 4](4%20task/docs/checks.md) и [ДЗ 5](5%20task/docs/checks.md). Приёмку работы со шлюзом и CRM, целевой нагрузки и качества на размеченных данных проводят на соответствующем стенде.

## Ручная проверка HTTP

Используйте только синтетические SMS из примеров. Запуск ниже создаёт отдельные случайные токены для шлюза и мониторинга, сохраняет их в приватном временном каталоге и проверяет отдельный синтетический журнал. Выполняйте блоки целиком. Они отключают трассировку до записи и чтения токенов.

### Терминал 1. Собрать и запустить сервер

Из корня проекта перейдите в `5 task`. Для проверки ДЗ 4 замените первую строку на `cd "4 task"`. Оставьте терминал в выбранном каталоге до остановки сервера.

```sh
cd "5 task"
set +x
SMS_CHECK_DIR=$(mktemp -d "${TMPDIR:-/tmp}/sms-parser-check.XXXXXXXX")
SMS_CHECK_ADDR=127.0.0.1:8080

(
  set -eu
  umask 077
  test -n "$SMS_CHECK_DIR"
  test -f .env.example
  go build -o "$SMS_CHECK_DIR/sms-parser" ./cmd/sms-parser
  set +a
  unset gateway monitoring
  gateway=$(od -An -N32 -tx1 /dev/urandom | tr -d '[:space:]')
  monitoring=$(od -An -N32 -tx1 /dev/urandom | tr -d '[:space:]')
  test "${#gateway}" -eq 64
  test "${#monitoring}" -eq 64
  test "$gateway" != "$monitoring"
  printf 'SMS_GATEWAY_TOKEN=%s\nSMS_MONITORING_TOKEN=%s\n' \
    "$gateway" "$monitoring" >"$SMS_CHECK_DIR/tokens.env"
  printf 'Каталог проверки: %s\n' "$SMS_CHECK_DIR"
)
```

Если блок закончился строкой «Каталог проверки», сохраните показанный путь для второго терминала. В том же терминале запустите сервер.

```sh
sms_start() (
  set +x
  set -eu
  umask 077
  set -a
  . ./.env.example
  . "$SMS_CHECK_DIR/tokens.env"
  SMS_LISTEN_ADDR=$SMS_CHECK_ADDR
  SMS_JOURNAL_PATH=$SMS_CHECK_DIR/attempts.jsonl
  if [ "${1:-http}" = https ]; then
    SMS_TLS_CERT=$SMS_CHECK_DIR/tls-cert.pem
    SMS_TLS_KEY=$SMS_CHECK_DIR/tls-key.pem
  fi
  set +a
  exec "$SMS_CHECK_DIR/sms-parser"
)
sms_start
```

Ожидайте `{"outcome":"server_started"}`. Сервер остаётся в этом терминале и читает настройки из окружения процесса. При локальной разработке из каталога модуля с загруженными настройками его также запускают командой `go run ./cmd/sms-parser`. Значения шаблона задают адрес `127.0.0.1:8080` и путь `./sms-results.jsonl`. Сценарий проверки переопределяет путь журнала. Без TLS сервер принимает только числовой loopback-адрес, например `127.0.0.1:8080` или `[::1]:8080`. Для других адресов нужны сертификат и ключ.

### Терминал 2. Проверить ответы, авторизацию, метрики и журнал

Откройте второй терминал на том же компьютере. Выполните блок и вставьте только путь, показанный в терминале 1. Текущий каталог второго терминала может быть любым. При смене порта используйте одинаковый адрес в обоих терминалах.

```sh
SMS_CHECK_ADDR=127.0.0.1:8080
printf '%s' 'Каталог проверки из терминала 1: '
IFS= read -r SMS_CHECK_DIR
```

В следующем блоке встроенный `printf` передаёт заголовок Bearer через стандартный ввод `curl`. В истории оболочки остаются команды с именами переменных. Для локального запроса `curl -q` отключает настройки из `.curlrc`, а `--noproxy '*'` исключает прокси.

```sh
(
  set +x
  set +a
  set -eu
  umask 077
  test -n "$SMS_CHECK_DIR"
  unset SMS_GATEWAY_TOKEN SMS_MONITORING_TOKEN
  . "$SMS_CHECK_DIR/tokens.env"
  base_url="http://$SMS_CHECK_ADDR"

  sms_curl() {
    curl -q --noproxy '*' -sS --max-time 5 "$@"
  }

  sms_gateway() {
    printf 'Authorization: Bearer %s\n' "$SMS_GATEWAY_TOKEN" |
      sms_curl --header @- "$@"
  }

  sms_monitor() {
    printf 'Authorization: Bearer %s\n' "$SMS_MONITORING_TOKEN" |
      sms_curl --header @- "$@"
  }

  sms_post() {
    name=$1
    expected=$2
    body=$3
    shift 3
    http_code=$("$@" -o "$SMS_CHECK_DIR/$name.json" -w '%{http_code}' \
      --header 'Content-Type: application/json' --data-binary "$body" \
      "$base_url/api/v1/sms/parse")
    printf '%s → HTTP %s\n' "$name" "$http_code"
    test "$http_code" = "$expected"
  }

  sms_curl -f "$base_url/health"
  sms_curl -f "$base_url/ready"
  sms_post parsed 200 '{"message_id":"check-01","text":"Разблокируйте карту 0007"}' sms_gateway
  sms_post manual 200 '{"message_id":"check-02","text":"Заблокируйте карту 1234 и карту 5678"}' sms_gateway
  sms_post invalid 400 '{"message_id":"check-03","text":' sms_gateway
  sms_post no_auth 401 '{"message_id":"check-04","text":"Разблокируйте карту 0007"}' sms_curl
  sms_post wrong_role 403 '{"message_id":"check-05","text":"Разблокируйте карту 0007"}' sms_monitor

  grep -Fx '{"message_id":"check-01","status":"parsed","operation":"unblock","card_last4":"0007"}' "$SMS_CHECK_DIR/parsed.json"
  grep -Fx '{"message_id":"check-02","status":"manual_review","reason":"ambiguous_card"}' "$SMS_CHECK_DIR/manual.json"
  grep -Eq '^\{"code":"invalid_request","request_id":"req-[^"]+"\}$' "$SMS_CHECK_DIR/invalid.json"
  grep -Eq '^\{"code":"unauthenticated","request_id":"req-[^"]+"\}$' "$SMS_CHECK_DIR/no_auth.json"
  grep -Eq '^\{"code":"forbidden","request_id":"req-[^"]+"\}$' "$SMS_CHECK_DIR/wrong_role.json"

  cat "$SMS_CHECK_DIR/parsed.json" "$SMS_CHECK_DIR/manual.json" >"$SMS_CHECK_DIR/expected.jsonl"
  if ! cmp -s "$SMS_CHECK_DIR/expected.jsonl" "$SMS_CHECK_DIR/attempts.jsonl"; then
    printf '%s\n' 'Временный журнал отличается от ожидаемых двух записей.' >&2
    exit 1
  fi

  sms_monitor -f "$base_url/metrics" >"$SMS_CHECK_DIR/metrics.txt"
  grep -Fx 'sms_parser_http_requests_total{status="200",outcome="parsed"} 1' "$SMS_CHECK_DIR/metrics.txt"
  grep -Fx 'sms_parser_http_requests_total{status="200",outcome="manual_review"} 1' "$SMS_CHECK_DIR/metrics.txt"
  grep -Fx 'sms_parser_http_requests_total{status="400",outcome="invalid_request"} 1' "$SMS_CHECK_DIR/metrics.txt"
  grep -Fx 'sms_parser_http_requests_total{status="401",outcome="unauthenticated"} 1' "$SMS_CHECK_DIR/metrics.txt"
  grep -Fx 'sms_parser_http_requests_total{status="403",outcome="forbidden"} 1' "$SMS_CHECK_DIR/metrics.txt"
  printf '%s\n' 'Подтверждены ответы, две записи временного JSONL и пять счётчиков POST.'
)
```

`/health` возвращает `{"status":"alive"}`, а `/ready` — `{"status":"ready"}`. В двух ответах `200` строка `"0007"` сохраняет ведущие нули, а две карты дают `manual_review/ambiguous_card`. В ответах `400`, `401` и `403` есть код ошибки и отдельный серверный `request_id`. Временный журнал сравнивается побайтово без вывода содержимого. В терминале 1 диагностика POST содержит `request_id`, `outcome`, `http_status` и `duration_ms`.

После блока остановите сервер сочетанием Ctrl+C в терминале 1. Ожидайте `{"outcome":"server_stopped"}`. Сервис также штатно обрабатывает SIGTERM. Для повторной ручной проверки с теми же ожидаемыми счётчиками и двумя строками журнала начните с нового временного каталога.

## Необязательная проверка HTTPS

После остановки HTTP-сервера в терминале 1 выполните блок ниже. Он создаст краткоживущий сертификат для IP `127.0.0.1`, затем запустит тот же бинарник с `SMS_TLS_CERT` и `SMS_TLS_KEY`. Оба параметра должны быть заданы вместе.

```sh
(
  set -eu
  umask 077
  test -n "$SMS_CHECK_DIR"
  cat >"$SMS_CHECK_DIR/tls.cnf" <<'CONFIG'
[req]
distinguished_name = dn
x509_extensions = extensions
prompt = no
[dn]
CN = 127.0.0.1
[extensions]
subjectAltName = IP:127.0.0.1
CONFIG
  openssl req -x509 -newkey rsa:2048 -nodes -days 1 \
    -config "$SMS_CHECK_DIR/tls.cnf" \
    -keyout "$SMS_CHECK_DIR/tls-key.pem" -out "$SMS_CHECK_DIR/tls-cert.pem"
) && sms_start https
```

В терминале 2 выполните проверку, используя прежние значения пути и адреса. Клиент проверяет сертификат с помощью `--cacert`.

```sh
(
  set +x
  set +a
  set -eu
  test -n "$SMS_CHECK_DIR"
  unset SMS_GATEWAY_TOKEN SMS_MONITORING_TOKEN
  . "$SMS_CHECK_DIR/tokens.env"
  printf 'Authorization: Bearer %s\n' "$SMS_MONITORING_TOKEN" |
    curl -q --noproxy '*' -fsS --max-time 5 \
      --cacert "$SMS_CHECK_DIR/tls-cert.pem" --header @- \
      -o /dev/null -w 'HTTPS /metrics → HTTP %{http_code}\n' \
      "https://$SMS_CHECK_ADDR/metrics"
)
```

Ожидаемый результат — `HTTPS /metrics → HTTP 200`. Остановите сервер через Ctrl+C. После всех ручных проверок удалите временный каталог из терминала 1 и сбросьте переменные во втором терминале.

```sh
# Терминал 1, сервер уже остановлен.
case "${SMS_CHECK_DIR:-}" in
  "${TMPDIR:-/tmp}"/sms-parser-check.????????) rm -rf -- "$SMS_CHECK_DIR" ;;
esac
unset SMS_CHECK_DIR SMS_CHECK_ADDR
```

```sh
# Терминал 2.
unset SMS_CHECK_DIR SMS_CHECK_ADDR
```

## Если проверка не проходит

| Симптом | Что проверить |
|---|---|
| `go: command not found` или ошибка версии Go | Установите Go, добавьте его каталог `bin` в `PATH` и проверьте `go version` в новом терминале. |
| `go.mod file not found` | Для команд сервиса перейдите в `4 task` или `5 task`. Для `go build … sms_parser.go` нужен корень проекта. |
| Ошибка `-race` про cgo или C-компилятор | Проверьте `go env CGO_ENABLED` и `cc --version`. На macOS для C-компилятора можно установить инструменты командной строки Xcode через `xcode-select --install`. Повторите отдельную проверку гонок после установки. |
| `listen_failed` или `curl: (7)` | Дождитесь `server_started`. Если порт занят, остановите свой предыдущий процесс или измените `SMS_CHECK_ADDR` на свободный локальный адрес с другим портом в обоих терминалах, например `127.0.0.1:8081`. |
| `401` или `403` в запросе, где ожидается `200` | Выберите временный каталог текущего процесса. Для POST используйте токен шлюза, для `/metrics` — токен мониторинга. |
| `400/invalid_request` | Отправьте один UTF-8 JSON-объект с `Content-Type: application/json` и двумя строковыми полями `message_id` и `text`. Контракт допускает до 2 048 кодовых точек в `text` и до 32 768 байт в теле. |
| `journal_open_failed` или `journal_incomplete_line` | Проверьте доступ на запись в каталог и используйте новый временный путь для синтетической проверки. Файл журнала должен быть обычным файлом, а на Unix сервис задаёт ему права `0600`. При существующем журнале подробнее см. описание остановки и сохранения копии в [README сервиса](5%20task/README.md#журнал-сбои-и-повторы). |
| `503/service_unavailable` или `503/not_ready` | Проверьте диагностику процесса и доступность файла журнала. `/health` проверяет жизнеспособность процесса, `/ready` — готовность обработчика и журнала. |
| `http_serve_failed` или ошибка сертификата | Сверьте оба пути к PEM-файлам, схему `https://`, IP в сертификате и аргумент `--cacert` с сертификатом текущего запуска. |

## Где искать реализацию

- `cmd/sms-parser` и `internal/infrastructure` содержат запуск, конфигурацию и сборку зависимостей.
- `internal/domain` содержит правила, `internal/application` вызывает правила и сохраняет результат.
- `internal/adapters/inbound/http` реализует контракт, авторизацию и метрики. `internal/adapters/outbound` пишет JSONL, `internal/adapters/resultjson` задаёт поля результата.
- `*_test.go` лежат рядом с кодом. Контракт каждого модуля находится в `docs/openapi.yaml`, протокол — в `docs/checks.md`.
