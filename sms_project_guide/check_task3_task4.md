# Инструкция: как проверить и защитить ДЗ № 3 и № 4 с нуля

[Карта знаний](knowledge_map.md) · [Разбор ДЗ 3](task3_info.md) · [Разбор ДЗ 4](task4_info.md)

**Для кого:** для человека, который не знает Go, не умеет отправлять HTTP-запросы и не знает, как оценить ответ. Инструкция рассчитана прежде всего на macOS и Linux; на Windows команды с Bearer-токенами выполняются в WSL. Ничего в сдаваемых исходниках менять не нужно. Все SMS, номера и токены в примерах — синтетические и локальные тестовые данные. Не используй реальные банковские данные и не отправляй запросы на адрес банка.

## 0. Что именно проверяем и что означает результат

ДЗ 3 — проект, ДЗ 4 — его реализация. У проверки три независимых уровня:

```mermaid
flowchart TD
 A[ДЗ 3: документы] --> B[Архитектура + OpenAPI + связь с требованиями]
 B --> C[ДЗ 4: компиляция + автотесты]
 C --> D[Реальный HTTP-запрос + JSON + журнал + метрики]
 D --> E[Дополнительный полный стенд: шлюз, CRM, нагрузка, CI, пилот]
```

Первые три шага можно провести на ноутбуке, последний — нет без внешних систем и данных. Не требуй от ДЗ 3 запуска сервера. Не считай, что удачный curl доказывает все критерии Q1–Q7. Для любой проверки записывай: что проверяешь → команда/вход → ожидается → получено → вывод. Статусы: PASS (ожидание совпало), FAIL (не совпало), НЕ ПРОВЕРЕНО (нет среды, данных или инструмента). Ошибка установки Go — блокер окружения, а не дефект Go-кода.

### Быстрая памятка для демонстрации преподавателю

1. ДЗ 3: README → layered architecture → C4 Container → C4 Component → OpenAPI → rationale. Объяснить П1–П3, кто вызывает API и почему запись до 200.
2. ДЗ 4: `go version`, `go build`, `go test`, `go vet`, `go test -race`, `sh scripts/smoke.sh`.
3. Запустить бинарник, во втором терминале показать 200 parsed, 200 manual_review, 400, 401, 403, журнал и метрики.
4. 429, 500 и 503 показать целевыми автоматическими тестами. Не ломать настоящий диск, не удалять рабочий журнал.
5. Объяснить, какие NFR проверены только частично, какие реальные риски обнаружены.

---

# Часть A. ДЗ № 3 — проверить архитектуру

## A1. Открыть папку и проверить состав

Открой [`3 task`](../3%20task/README.md) с README.md и каталогом docs.

```text
 3 task/
   README.md
   docs/
     layered-architecture.md
     c4-container.md
     c4-component.md
     openapi.yaml
     rationale.md
```

Файлы `.md` — обычный текст, их можно открыть любым редактором. Для удобства можно использовать VS Code, Obsidian или другой Markdown-редактор. `docs/openapi.yaml` — обычный текст. Не нужно запускать YAML как программу.

**Критерий:** шесть файлов присутствуют, Mermaid-блоки текстовые, не просто скриншоты. Если отсутствует один из обязательных файлов — FAIL по комплектности.

## A2. Как увидеть Mermaid-схему

В Markdown исходная схема расположена между строкой из трёх обратных кавычек с `mermaid` и закрывающей строкой из трёх кавычек. В браузере открой <https://mermaid.live/>. Скопируй **только содержимое** блока (начиная с `flowchart LR`, `C4Container`, `C4Component` или `sequenceDiagram`), не заголовок Markdown, не сами тройные кавычки. Вставь в область редактирования вместо демонстрационного кода. Результат должен появиться в панели схемы. Если редактор поддерживает Mermaid локально, можно открыть Markdown Preview вместо сайта. На сайте используй только учебные схемы из ZIP, не секретную документацию.

В `c4-component.md` два блока Mermaid: проверь оба по отдельности. Если схема не отображается, скопируй точный текст ошибки. Проверь, что используемый рендерер поддерживает C4-синтаксис. Ошибка несовместимой версии рендерера отличается от синтаксической ошибки самой диаграммы. В текущем аудите визуальный рендер не запускался — этот шаг нужно повторить самостоятельно.

## A3. Содержательная проверка каждой схемы

### `layered-architecture.md`

- [ ] Есть входящий REST Controller, Application/Use Case, порты, реализации адаптеров, точка сборки.
- [ ] REST Controller → Execute → Use Case; Use Case вызывает Extractor и ResultStore, не конкретный файл.
- [ ] Model Adapter реализует Extractor; JSONL Journal реализует ResultStore.
- [ ] Логирование и метрики связаны с HTTP-слоем, чтобы видеть ранние 401/400.
- [ ] П1: целый JSON, контекст карты, отрицания/конфликты; П2: нет исходного SMS/полного номера в диагностике; П3: HTTP, append, ошибки и наблюдаемость.
- [ ] В тексте явно оговорено, что порты логов и метрик логические, а в коде конкретные зависимости. При строгом требовании интерфейсов это замечание, а не повод объявить их настоящими Go-интерфейсами.

**Как объяснить на защите:** «Контроллер отвечает за транспорт, Use Case — порядок работы, Domain — правила. Запись — внешняя деталь, поэтому Use Case зависит от интерфейса ResultStore. Если заменить файл БД, алгоритм не меняется».

### `c4-container.md`

- [ ] Клиент банка посылает SMS шлюзу, а шлюз вызывает парсер HTTPS/JSON.
- [ ] Есть API Service (один Go-процесс), JSONL журнал, CRM, оператор, мониторинг, сборщик и Log Storage.
- [ ] Use Case/Model Adapter показаны ролями единого API Service, не самостоятельными процессами. Объяснить это как осознанное решение, поскольку задание буквально перечисляет их среди контейнеров.
- [ ] CRM получает данные от шлюза, не напрямую от парсера. Уникальность тикета обеспечивает CRM.
- [ ] Журнал попыток — файловый ввод-вывод, диагностика — stderr/JSON, сборщик пишет в индекс, мониторинг читает HTTP metrics.
- [ ] На стрелках указаны протоколы. Внешние системы не выданы за реализованные в ZIP.

### `c4-component.md`

- [ ] Внутри API Service есть Controller, Use Case, Model Adapter, Journal, Logger, Exporter.
- [ ] Номера вызовов: 1 POST, 2 Execute, 3 Extract, 4 Append, 5 файловая запись, 6a/6b итоги.
- [ ] На sequence diagram успех возвращается после записи; при сбое записи 503, ранний отказ без Use Case.
- [ ] Указаны пять причин manual_review в правильном порядке D-02; есть 500 для неожиданной ошибки и пояснение тайм-аута.
- [ ] Есть `/health`, `/ready`, `/metrics`.

### `rationale.md`

- [ ] П1–П3 сопоставлены с решением.
- [ ] Q1–Q7 имеют не только название, но и проверяемые числа и тесты.
- [ ] Объяснены in-process правила, allowlist, внешний повтор и дедупликация, синхронная запись.
- [ ] Сверены FR-07 и D-03: две попытки на стенде, рабочая политика открыта; 400/500 без повтора, 429/503/тайм-аут с повтором.
- [ ] Объём записки: условие 1–2 страницы; Markdown не имеет фиксированной пагинации, текст расширенный. Если преподаватель строго проверяет размер, уточнить способ отображения или сократить отдельную копию.

## A4. Как проверить OpenAPI (Swagger)

1. Открой <https://editor.swagger.io/>. Выбери File → Import file (название может зависеть от интерфейса), укажи `docs/openapi.yaml` из ДЗ 3. Альтернатива: открыть YAML текстовым редактором, Ctrl+A/Cmd+A → копировать, в левую панель Swagger Editor вставить вместо примера.
2. В редакторе должны отображаться версия OpenAPI 3.0.3 и 4 маршрута. Проверь сообщения валидатора, особенно error. Если есть ошибки — сохрани номер строки и точный текст. Предупреждение не равно ошибке, но его надо объяснить.
3. Раскрой `POST /api/v1/sms/parse`, раздел Request body, примеры, Responses. Убедись, что есть 200, 400, 401, 403, 429, 500, 503. В Schema раскрой ParseRequest и ParseResponse. Проверь `oneOf`, поля двух веток, `discriminator`, `additionalProperties: false`.
4. Раскрой остальные операции: `/metrics` (токен мониторинга, текст, 401/403), `/health` (200), `/ready` (200/503). Сверь со схемами.
5. Не нажимай Try it out для условного `https://sms-parser.internal.example`: это пример адреса. Swagger Editor проверяет описание, а не доступность сервера. Для фактического API используй localhost после запуска ДЗ 4. При желании в локальной копии спецификации поменяй `servers.url` на `http://127.0.0.1:8080`; браузерные запросы из внешнего редактора могут блокироваться CORS/mixed content, что не означает ошибку curl-сервиса.

### Контрольная таблица контракта (не требуется знать Go)

| Поле/правило | Ожидается |
|---|---|
| `message_id` | строка 1–64; первый символ буква/цифра ASCII; далее буквы, цифры, `.`, `_`, `-`; стабильный непрозрачный ID шлюза |
| `text` | обязательная строка 1–2048 Unicode code points, не только пробелы |
| HTTP body | до 32768 байт, `application/json`, UTF-8 |
| Лишние поля | запрещены |
| Успех parsed | ровно message_id, status, operation, card_last4 |
| Успех manual_review | ровно message_id, status, reason |
| card_last4 | **строка** из 4 ASCII-цифр, включая ведущий 0 |
| operation | block или unblock |
| reason | conflicting_operations, negated_operation, unknown_operation, ambiguous_card, missing_card |
| Ошибка | ровно code и request_id; никаких SMS или токенов |
| Доступ | gatewayBearer для POST, monitoringBearer для метрик |
| Обе ветки 200 | после успешной записи |

**Как оценить:** если Swagger не сообщает ошибок, это проверка структуры спецификации. Далее сравни семантику с ДЗ 2 и поведением ДЗ 4. Я проверил YAML синтаксически через PyYAML и совпадение двух копий, но полный Swagger/OpenAPI-валидатор в среде разбора недоступен. Не отмечай полный валидатор как пройденный без самостоятельного шага A4.

## A5. Проверка связности с требованиями

Открой `task1.xlsx` (вкладка качества), [`task2.xlsx`](../2%20task/task2.xlsx) (матрица и решения). Для каждой строки Q отметь, где механизм и как проверить: Q1 Domain/D-02; Q2 Bearer и allowlist; Q3 журнал до 200 и внешние повторы; Q4 слоты и нагрузка; Q5 метрики; Q6 env/ready; Q7 подсказка в CRM. Подробная таблица есть в [карте](knowledge_map.md). Если Q не имеет ни механизма, ни теста, проект неполон. Наличие механизма и плана ещё не доказывает достигнутый порог.

**Вывод по ДЗ 3:** артефакты на месте и содержательно связаны. Проверка Mermaid/Swagger нужна для окончательной формальной приёмки. Вопросы о C4-контейнерах, логических портах и размере записки надо уметь объяснить.

---

# Часть B. ДЗ № 4 — запустить Go с нуля

## B1. Что установить

Нужен Go 1.22 или новее, curl, терминал; Python 3 необязателен (используется ниже для расширенной проверки). Установка Postman необязательна. Go-проект без сторонних библиотек. Для установки Go открой официальный сайт <https://go.dev/dl/> и выбери стабильный установщик для своей ОС и архитектуры. Не скачивай бинарники из случайных источников. Инструкция установки: <https://go.dev/doc/install>.

- macOS: в меню Apple → About This Mac посмотри Chip/Processor. Apple Silicon — arm64, Intel — amd64. Открой скачанный `.pkg`, пройди установку и заново открой Terminal (Spotlight Cmd+Space → Terminal).
- Linux: пакет из официального дистрибутива или инструкция Go. Важно, чтобы версия была ≥1.22; проверь `go version`, а не только наличие пакета.
- Windows: скачай `.msi` для архитектуры компьютера, установи, закрой/открой PowerShell. Для smoke.sh и Unix-команд проще WSL (Linux-терминал) или Git Bash; ручная проверка ниже выполняется в WSL. В WSL Go должен быть установлен внутри WSL. Не смешивай Go-бинарники Windows и Linux.

В новом терминале:

```sh
go version
curl -q --noproxy '*' --version
```

Пример успешного результата: `go version go1.23.2 linux/amd64` (у тебя версия/платформа могут отличаться). Если `command not found: go` / `go is not recognized`, Go отсутствует или PATH не обновлён. Перезапусти терминал, проверь `command -v go` (Unix) / `Get-Command go` (PowerShell). Установка/настройка PATH должна быть исправлена до проверки. В исходном `docs/checks.md` именно эта ошибка помешала автору проверить код — не надо копировать тот результат как успешный запуск.

## B2. Открыть правильную папку

В корне проекта открой [`4 task`](../4%20task/README.md). В ней лежат `go.mod`, `.env.example`, `cmd`, `internal`, `docs` и `scripts`. Следующие команды выполняются из корня проекта. Для текущей версии сервиса используй `5 task`.

```sh
cd "4 task"
pwd
ls -la
cat go.mod
```

`pwd` печатает текущий каталог; `ls -la` показывает в том числе скрытый `.env.example`; `cat` читает файл. Ожидается:

```text
module sms-parser

go 1.22
```

На Windows PowerShell:

```powershell
Set-Location "4 task"
Get-Location
Get-ChildItem -Force
Get-Content go.mod
```

Путь может отличаться: подставь реальное местоположение. Если `go.mod` отсутствует, ты находишься не в корне. Не делай `go mod init`: модуль уже существует. Не надо открывать только `main.go` в отдельной папке, проект многопакетный.

## B3. Сборка и штатные проверки (по одной команде)

Из корня проекта:

```sh
go mod verify
go build -o ./sms-parser ./cmd/sms-parser
go test -count=1 -v ./...
go vet ./...
go test -race -count=1 ./...
sh scripts/smoke.sh
```

| Команда | Что делает | Как понять результат |
|---|---|---|
| `go mod verify` | Проверяет зависимости модуля | `all modules verified` |
| `go build -o ./sms-parser ./cmd/sms-parser` | Собирает программу, имя результата sms-parser | При успехе обычно ничего не печатает; файл появился |
| `go test -count=1 -v ./...` | Запускает все тесты заново, подробный вывод | `PASS`, `ok` по пяти пакетам; `[no test files]` у cmd и resultjson нормально; `FAIL` — тест не пройден |
| `go vet ./...` | Статический анализ | Обычно тишина при успехе |
| `go test -race -count=1 ./...` | Запускает тесты с детектором гонок | `ok`, без `WARNING: DATA RACE` |
| `sh scripts/smoke.sh` | Создаёт временные токены, собирает и запускает сервер, отправляет четыре POST, проверяет журнал и метрики, очищает временные файлы | Четыре HTTP-кода и «Проверены ответы HTTP, журнал и метрики.» |

После **каждой** команды на Unix можно выполнить `echo $?` (0 — успех, неноль — ошибка). Проверяй сразу: следующая команда изменит код. В PowerShell — `$LASTEXITCODE`. Race detector требует поддерживаемую платформу и зачастую CGO/C-компилятор; если видишь `-race requires cgo` или ошибку компилятора, это отдельная проблема окружения. Установи системные инструменты разработки или используй поддерживаемую Linux-среду; не объявляй race-проверку успешной, если её пропустил. Для сборки в PowerShell используй `go build -o sms-parser.exe ./cmd/sms-parser`; для smoke перейди в WSL/Git Bash или выполни ручную проверку в WSL.

### Протокол предыдущего прогона

На Linux amd64 с Go 1.23.2 в отдельной распакованной копии выполнены `go test ./...`, `go vet ./...`, `go build -o /tmp/smsreview/sms ./cmd/sms-parser`, `go test -race ./...`, `sh scripts/smoke.sh`. Все завершились успешно. Сокращённый вывод тестов:

```text
?    sms-parser/cmd/sms-parser                   [no test files]
?    sms-parser/internal/adapters/resultjson    [no test files]
ok   sms-parser/internal/adapters/inbound/http
ok   sms-parser/internal/adapters/outbound
ok   sms-parser/internal/application
ok   sms-parser/internal/domain
ok   sms-parser/internal/infrastructure
```

В предыдущем прогоне наблюдались следующие ответы. Идентификаторы запросов сокращены:

```text
parsed → HTTP 200
{"message_id":"sms-42","status":"parsed","operation":"unblock","card_last4":"0007"}
manual → HTTP 200
{"message_id":"sms-43","status":"manual_review","reason":"ambiguous_card"}
invalid → HTTP 400
{"code":"invalid_request","request_id":"req-…"}
no_auth → HTTP 401
{"code":"unauthenticated","request_id":"req-…"}
```

В метриках по одному событию на каждую из 4 веток; скрипт подтвердил две точные строки журнала. `request_id` у тебя будет другим. Не надо пытаться совпасть с ним буквально. Если smoke проходит, минимальный запуск и API уже подтверждены. Для защиты всё же научись вручную отправить запрос.

**Если smoke не проходит:** по умолчанию использует `127.0.0.1:18080`. Если порт занят, `SMS_SMOKE_ADDR=127.0.0.1:18081 sh scripts/smoke.sh` на Unix. Не убивай чужие процессы. Для smoke достаточно `.env.example` с пустыми полями токенов. Скрипт создаёт свои токены и временный журнал, который удаляется после прогона.

## B4. Запустить собственный экземпляр сервера

Нужны два окна терминала. Первое — сервер (будет занято до Ctrl+C), второе — клиент (curl). Не вводи curl в первое окно, пока сервер там работает.

### Терминал 1 (macOS / Linux / WSL / Bash)

Из каталога `4 task` выполни блок в Bash. Для Windows этот сценарий можно целиком выполнить в WSL. Понадобится `openssl`. Команды создают новый закрытый каталог для каждого прогона и загружают только проверенный шаблон из проекта.

```sh
set +x
umask 077
CHECK_DIR=$(mktemp -d)
(
  set -e
  openssl rand -hex 32 > "$CHECK_DIR/gateway"
  openssl rand -hex 32 > "$CHECK_DIR/monitor"
  set -a
  . ./.env.example
  set +a
  export SMS_GATEWAY_TOKEN="$(cat "$CHECK_DIR/gateway")"
  export SMS_MONITORING_TOKEN="$(cat "$CHECK_DIR/monitor")"
  export SMS_JOURNAL_PATH="$CHECK_DIR/attempts.jsonl"
  go build -o ./sms-parser ./cmd/sms-parser
  printf 'Каталог проверки: %s\n' "$CHECK_DIR"
  exec ./sms-parser 2> "$CHECK_DIR/diagnostic.jsonl"
)
```

Скопируй путь, который напечатала команда. Сервер занимает первое окно до Ctrl+C. Второе окно использует тот же каталог. Диагностика этого прогона находится в `diagnostic.jsonl`.

### Терминал 2. Подключить клиент

В новом окне Bash перейди в тот же модуль. Введи напечатанный путь после команды `read`. Содержимое ключей остаётся в каталоге прогона. Заголовки читаются через файлы с правами владельца. Подставляй в `curl` только адрес своего экземпляра на loopback.

```sh
set +x
umask 077
printf 'Каталог из терминала 1: '
IFS= read -r CHECK_DIR
test -d "$CHECK_DIR" && test -r "$CHECK_DIR/gateway" && test -r "$CHECK_DIR/monitor"
{ printf 'Authorization: Bearer '; cat "$CHECK_DIR/gateway"; } > "$CHECK_DIR/gateway.header"
{ printf 'Authorization: Bearer '; cat "$CHECK_DIR/monitor"; } > "$CHECK_DIR/monitor.header"
```

Проверь доступность сервера.

```sh
curl -q --noproxy '*' -i --max-time 5 http://127.0.0.1:8080/health
curl -q --noproxy '*' -i --max-time 5 http://127.0.0.1:8080/ready
```

Ожидается соответственно `HTTP/1.1 200 OK` и `{"status":"alive"}`, `HTTP/1.1 200 OK` и `{"status":"ready"}`. Если `/health` работает, но `/ready` 503 — процесс жив, но не готов, не продолжай обычные сценарии, пока не выяснишь причину. Если connection refused — сервер не запущен, адрес/порт другой или он завершился. Проверь первый терминал и диагностику.

## B5. Что такое HTTP-запрос на пальцах

```mermaid
sequenceDiagram
 participant T as Ты: curl или Postman
 participant S as Сервер на localhost:8080
 T->>S: POST /api/v1/sms/parse + headers + JSON
 S-->>T: HTTP status + headers + JSON
```

URL — адрес сервера и путь. Метод POST означает «передаю данные для обработки». Заголовок Content-Type объясняет, что тело JSON. Authorization содержит тестовый Bearer-токен. Тело запроса — объект с двумя полями. HTTP-статус — первое число в ответе, JSON-тело — структурированный результат. Успешный HTTP 200 не всегда означает parsed: manual_review тоже 200. Не смотри только на число: проверяй точные поля и смысл. Порядок полей JSON, пробелы и форматирование не важны; значения, типы и состав полей важны.

## B6. Первый ручной POST (curl)

В терминале 2 (Unix):

```sh
curl -q --noproxy '*' -sS -i --max-time 5 http://127.0.0.1:8080/api/v1/sms/parse \
  -H "@$CHECK_DIR/gateway.header" \
  -H 'Content-Type: application/json' \
  --data-binary '{"message_id":"sms-42","text":"Разблокируйте карту 0007"}'
```

Разбор команды: `-sS` скрывает прогресс, но показывает ошибки; `-i` показывает заголовки и HTTP-код; `--max-time 5` ограничивает ожидание 5 сек; `-H` добавляет заголовок; `--data-binary` передаёт тело (curl автоматически выбирает POST). Обратный слеш в конце строки продолжает команду на следующей строке, после него нельзя оставлять пробелы. Используй обычные прямые кавычки, не типографские.

Ожидается (дата и длина могут различаться):

```http
HTTP/1.1 200 OK
Cache-Control: no-store
Content-Type: application/json; charset=utf-8

{"message_id":"sms-42","status":"parsed","operation":"unblock","card_last4":"0007"}
```

Проверь шесть вещей: код 200; JSON; ID тот же; status parsed; операция unblock; строка `"0007"` (не число 7). Лишних полей нет. Журнал должен получить ровно одну соответствующую строку. Код 200 и неправильный суффикс — FAIL. Ошибка curl (например, code 7 или 28) — транспортная ошибка, а не HTTP-код 400/500.

Для этой проверки достаточно двух локальных окон терминала. На Windows выполни команды обоих окон в одной среде WSL. В запросах ниже используй только вымышленные SMS из примеров.

## B7. Ручная проверка бизнес-логики: набор ожидаемых результатов

В Unix-терминале 2 можешь определить функцию `post` один раз. Это не изменение сервера, только сокращение длинной команды curl:

```sh
post() {
  curl -q --noproxy '*' -sS -i --max-time 5 http://127.0.0.1:8080/api/v1/sms/parse \
    -H "@$CHECK_DIR/gateway.header" \
    -H 'Content-Type: application/json' --data-binary "$1"
}
post '{"message_id":"check-01","text":"Заблокируйте карту 0007"}'
post '{"message_id":"check-02","text":"Разблокируйте карту 1111222233330007"}'
post '{"message_id":"check-03","text":"Заблокируйте карту **** 0123"}'
post '{"message_id":"check-04","text":"Заблокируйте карты 1234 и 5678"}'
post '{"message_id":"check-05","text":"Не нужно сейчас блокировать карту 1234"}'
post '{"message_id":"check-06","text":"Не блокируйте и разблокируйте карту 1234"}'
post '{"message_id":"check-07","text":"Баланс карт 1234 и 5678"}'
post '{"message_id":"check-08","text":"Заблокируйте карту 1111 2222 3333 0007"}'
post '{"message_id":"check-09","text":"Заблокируйте карту 0007 и карту 1111 2222 3333 5678"}'
post '{"message_id":"check-10","text":"Заблокируйте карты 0007 и 0007"}'
post '{"message_id":"check-11","text":"Не нужно. Сейчас блокируйте карту 0007"}'
post '{"message_id":"check-12","text":"Заблокируйте карту 1111222233330007 и карту 1111222233340007"}'
post '{"message_id":"check-13","text":"Заблокируйте; код 1234, мой телефон 00000000000"}'
post '{"message_id":"check-14","text":"Заблокируйте карту 11112222333300071"}'
post '{"message_id":"check-15","text":"Заблокируйте карту 0007, код 4269, телефон +0 000 000-00-00"}'
```

Все 15 входов — валидные JSON, поэтому **все должны вернуть HTTP 200**. Проверь данные:

| ID | status | operation / card_last4 или reason |
|---|---|---|
| check-01 | parsed | block / `"0007"` |
| check-02 | parsed | unblock / `"0007"` |
| check-03 | parsed | block / `"0123"` |
| check-04 | manual_review | ambiguous_card |
| check-05 | manual_review | negated_operation |
| check-06 | manual_review | conflicting_operations (приоритет выше отрицания) |
| check-07 | manual_review | unknown_operation (приоритет выше карты) |
| check-08 | manual_review | missing_card |
| check-09 | manual_review | ambiguous_card |
| check-10 | parsed | block / `"0007"` |
| check-11 | parsed | block / `"0007"` |
| check-12 | manual_review | ambiguous_card (полные номера различны, суффиксы равны) |
| check-13 | manual_review | missing_card |
| check-14 | manual_review | missing_card |
| check-15 | parsed | block / `"0007"` (код и телефон не карты) |

Во всех ответах ID должен совпасть с запросом. Для manual_review ровно три поля: message_id, status, reason. Для parsed ровно четыре: message_id, status, operation, card_last4. Отдельно проверь, что full card, phone, text отсутствуют. Все 15 успешных HTTP-вызовов добавляют по одной строке JSONL, даже если ручной разбор. В Postman просто меняй тело и нажимай Send, сверяя с таблицей. Это не оценка точности на 1000 SMS, а контрольные случаи.

### Дополнительный аудит — случаи, выходящие за зелёные штатные тесты

```sh
post '{"message_id":"audit-neg-1","text":"Не очень хочу блокировать карту 1234"}'
post '{"message_id":"audit-neg-2","text":"Не желательно блокировать карту 1234"}'
post '{"message_id":"audit-list","text":"Заблокируйте карту 1234 или 56789"}'
```

На первом аудите два отрицания давали подсказку `block`. В исправленной версии оба запроса возвращают `200/manual_review` с причиной `negated_operation`. Третий пример по текущему правилу даёт `parsed/block/1234`: немаркированное пятизначное число игнорируется. Если предметная область допускает его как второй карточный реквизит, правило форматов в D‑02 требует уточнения.

Шлюз должен назначать случайный непрозрачный ID и повторно использовать его при доставке той же SMS. Для отрицательного теста укажи учебный 16-значный номер карты как ID. Ожидается HTTP 400 без записи в журнал. Это проверяет фильтр одного известного формата. Происхождение остальных ID контролирует шлюз.

## B8. Проверить ошибки запроса и авторизацию

С той же функцией `post` в терминале 2:

```sh
post '{"message_id":"bad-01","text":'
post '{}'
post '{"message_id":"bad-02"}'
post '{"text":"Заблокируйте карту 0007"}'
post '{"message_id":"","text":"Заблокируйте карту 0007"}'
post '{"message_id":"bad-03","text":"   "}'
post '{"message_id":"bad-04","text":1234}'
post '{"message_id":"bad-05","text":null}'
post '{"message_id":"bad-06","text":"ok","extra":1}'
post '{"message_id":"bad-07","text":"ok","text":"again"}'
post '{"message_id":"bad-08","text":"ok"} {}'
post '{"message_id":"-bad","text":"ok"}'
post '[]'
```

Каждый должен дать `400` и JSON вида `{"code":"invalid_request","request_id":"req-..."}`. Не должно быть message_id, text, reason, operation и номера карты. **Ни одной новой строки журнала**. Тесты ошибок нужно проводить на свободном готовом сервере, потому что авторизация, readiness и лимит слотов проверяются раньше разбора JSON.

Отдельно проверь заголовки:

```sh
URL=http://127.0.0.1:8080/api/v1/sms/parse
BODY='{"message_id":"auth-test","text":"Заблокируйте карту 0007"}'
# Нет токена → 401
curl -q --noproxy '*' -sS -i -H 'Content-Type: application/json' --data-binary "$BODY" "$URL"
# Фиктивное значение для проверки 401. Оно должно отличаться от обоих токенов в каталоге проверки.
curl -q --noproxy '*' -sS -i -H 'Content-Type: application/json' -H 'Authorization: Bearer not-a-configured-test-token' --data-binary "$BODY" "$URL"
# Известный токен мониторинга вместо шлюза → 403
curl -q --noproxy '*' -sS -i -H 'Content-Type: application/json' -H "@$CHECK_DIR/monitor.header" --data-binary "$BODY" "$URL"
# Токен правильный, Content-Type неверный → 400
curl -q --noproxy '*' -sS -i -H 'Content-Type: text/plain' -H "@$CHECK_DIR/gateway.header" --data-binary "$BODY" "$URL"
```

401 должен содержать `WWW-Authenticate: Bearer`, тело `code=unauthenticated`. 403 → `code=forbidden`. 400 → `invalid_request`. Все содержат серверный `request_id`, отличный для разных запросов. Эти отказы не пишут JSONL. Логи и счётчики должны их учитывать. Если прислать JSON без токена и получить 401, это нормально: сначала авторизация.

Дополнительно `GET /api/v1/sms/parse` обычным `curl -i "$URL"` → стандартный 405, неизвестный путь → 404. Они вне описанных POST-ответов OpenAPI; текстовый ответ стандартного маршрутизатора допустим. Их не надо ошибочно считать 400 или обязательным JSON приложения.

## B9. Проверить точные границы (без ручного набора 2048 букв)

Из корня, независимо от запущенного сервера:

```sh
go test -count=1 -v ./internal/adapters/inbound/http -run '^TestParseV1Limits$'
go test -count=1 -v ./internal/infrastructure -run '^TestLoadConfigEnforcesAPIV1Limits$'
```

Ожидается PASS. Проверяются:

| Граница | При корректных остальных полях |
|---|---|
| text 2048 Unicode code points | 200 |
| text 2049 | 400 |
| JSON-тело 32768 байт | 200 |
| JSON-тело 32769 байт | 400 |
| Настройка max_text не равна 2048 или max_body не равна 32768 | запуск отвергается |

Можно дополнительно проверить реальным HTTP с Python 3 (не требуется знание Go). В терминале 2 Unix вставь весь блок:

```sh
python3 - "$CHECK_DIR/gateway" <<'PY'
import json, sys, urllib.request, urllib.error
from pathlib import Path
opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
url = 'http://127.0.0.1:8080/api/v1/sms/parse'
def check(label, raw, expected):
    req = urllib.request.Request(url, data=raw, headers={
        'Content-Type': 'application/json',
        'Authorization': 'Bearer ' + Path(sys.argv[1]).read_text().strip()})
    try:
        with opener.open(req, timeout=5) as r:
            status, body = r.status, json.load(r)
    except urllib.error.HTTPError as e:
        status, body = e.code, json.load(e)
    print(label, len(raw), 'bytes', status, 'PASS' if status == expected else 'FAIL', body)
for n in [2048, 2049]:
    raw = json.dumps({'message_id': f'len-{n}', 'text': 'я'*n}, ensure_ascii=False).encode('utf-8')
    check(f'text {n}', raw, 200 if n == 2048 else 400)
for n in [32768, 32769]:
    base = json.dumps({'message_id': f'body-{n}', 'text': 'Заблокируйте карту 0007'}, ensure_ascii=False).encode('utf-8')
    raw = base + b' ' * (n - len(base))
    check(f'body {n}', raw, 200 if n == 32768 else 400)
for n in [64, 65]:
    raw = json.dumps({'message_id': 'a'*n, 'text': 'ok'}).encode('utf-8')
    check(f'id {n}', raw, 200 if n == 64 else 400)
PY
```

Первый текст из 2048 букв не содержит команды, поэтому 200/manual_review/unknown_operation — верно. Пробелы добавлены **после** JSON для проверки размера HTTP-тела при допустимой длине text. В Python `json.dumps` создаёт JSON, `encode` переводит его в байты, urllib отправляет POST. В Windows можешь сохранить код между PY в отдельный `check_limits.py` и запустить `py check_limits.py` (если Python установлен). Этот дополнительный скрипт — инструкция для самостоятельного прогона, не часть исходного проекта и не заявленный уже выполненный тест.

## B10. 429, 500, 503 и тайм-аут: как воспроизвести без риска

Обычный curl не гарантирует создание нужного сбоя: обработка слишком быстрая, файлы обычно доступны, случайные запросы не заставят программу вернуть 500. В проекте есть управляемые автоматические тесты с поддельными зависимостями. Открой новый терминал в корне проекта (их можно выполнить при работающем ручном сервере, тесты используют свои объекты и временные файлы):

```sh
go test -count=1 -v ./internal/adapters/inbound/http -run '^TestParseLimitsConcurrentRequests$'
go test -count=1 -v ./internal/adapters/inbound/http -run '^TestParseContract$'
go test -count=1 -v ./internal/adapters/inbound/http -run '^TestHTTPStorageFailureAndReadiness$'
go test -count=1 -v ./internal/adapters/inbound/http -run '^TestGatewayRetryAfterResponseWriteFailure$'
go test -count=1 -v ./internal/application -run '^TestExecuteRequiresStorageBeforeSuccess$'
```

| Тест | Что имитирует | Что обязано быть |
|---|---|---|
| TestParseLimitsConcurrentRequests | Занят единственный доступный слот | 429/rate_limited; освобождение после обработки |
| TestParseContract | Разные результаты Parser, включая неожиданный error | 500/internal_error, 503/service_unavailable, штатные формы и ошибки |
| TestHTTPStorageFailureAndReadiness | Закрытие журнала после создания обработчика | POST 503/service_unavailable; ready 503/not_ready; health 200/alive |
| TestGatewayRetryAfterResponseWriteFailure | Ошибка записи HTTP-ответа после записи результата, затем повтор | Две отдельные строки одного message_id, успешный повтор |
| TestExecuteRequiresStorageBeforeSuccess | Store.Append возвращает ошибку | Нет успешного Attempt, возвращён ErrStoreUnavailable |

`-run` — регулярное выражение для имени теста; `^...$` точно выбирает функцию. Смотри `=== RUN ...`, `--- PASS` и `ok`. Это тесты на обработчиках/подставных объектах, не прямой сетевой сбой всего банковского контура. Если программа не возвращает 503 в реальном HTTP без искусственного отказа, это ожидаемо. Не пытайся заполнить диск, удалить открытый файл или лишить прав рабочие каталоги: на Unix открытый дескриптор может продолжать запись после удаления или chmod. Если нужен 500 от panic, отдельного теста нет; возвращённый error проверяется, но panic не гарантирует контрактный JSON 500. Тайм-аут шлюза означает отсутствие ответа (не HTTP 504 от этого сервиса), полную логику повтора проверяют на шлюзе.

### Проверка старта с неверной конфигурацией и неполным хвостом

Безопасный вариант в Unix: останови ручной сервер Ctrl+C или используй другой порт и новый временный файл. В корне:

```sh
(
  set +x
  set -a; . ./.env.example; set +a
  export SMS_GATEWAY_TOKEN="$(cat "$CHECK_DIR/gateway")"
  export SMS_MONITORING_TOKEN="$(cat "$CHECK_DIR/monitor")"
  BAD_DIR=$(mktemp -d)
  export SMS_LISTEN_ADDR=127.0.0.1:18183
  export SMS_JOURNAL_PATH="$BAD_DIR/attempts.jsonl"
  printf '{"broken":' > "$SMS_JOURNAL_PATH"
  ./sms-parser
  echo "Код выхода: $?"
  rm -r "$BAD_DIR"
)
```

Ожидается `{"outcome":"journal_incomplete_line"}` и код выхода 1. Скобки создают отдельный shell, настройки не переносятся в твою текущую сессию. Удаляется только созданный временный каталог. Для конфигурации можно аналогично запустить с `SMS_MAX_TEXT_RUNES=2049 ./sms-parser` после загрузки шаблона и временных токенов — должен отказать до открытия журнала. Не используй чужой файл. Unit-тест `TestJournalRejectsIncompleteTailAtStartup` проверяет то же автоматически.

## B11. Проверить журнал попыток и повтор с тем же ID

Во втором терминале используй каталог демонстрационного прогона из B4.

```sh
test -r "$CHECK_DIR/attempts.jsonl"
wc -l "$CHECK_DIR/attempts.jsonl"
ls -l "$CHECK_DIR/attempts.jsonl"
```

На Unix ожидаются права `-rw-------` (0600). Каждая строка — JSON; число строк = число успешных записей в этой сессии, в том числе manual_review и повторов, а не число уникальных SMS. Ранние 400/401/403/429 не записываются. Если ответ потерялся после записи, строка может существовать и при отсутствии ответа клиента.

```sh
wc -l "$CHECK_DIR/attempts.jsonl"
post '{"message_id":"retry-example","text":"Заблокируйте карту 0007"}'
post '{"message_id":"retry-example","text":"Заблокируйте карту 0007"}'
wc -l "$CHECK_DIR/attempts.jsonl"
grep '"message_id":"retry-example"' "$CHECK_DIR/attempts.jsonl"
```

Разность строк должна быть 2; grep показывает две одинаковые по полям строки. Это правильно: попытки не дедуплицируются парсером. Дедупликация CRM вне проекта.

Проверить все строки на формат JSON без изменения файла (Unix, Python 3):

```sh
python3 - "$CHECK_DIR/attempts.jsonl" <<'PY'
import json,sys
n=0
with open(sys.argv[1],encoding='utf-8') as f:
    for n,line in enumerate(f,1):
        x=json.loads(line)
        if x['status']=='parsed':
            assert set(x)=={'message_id','status','operation','card_last4'}, (n,x)
            assert x['operation'] in ['block','unblock']
            assert isinstance(x['card_last4'],str) and len(x['card_last4'])==4 and all(c in '0123456789' for c in x['card_last4'])
        else:
            assert x['status']=='manual_review' and set(x)=={'message_id','status','reason'}, (n,x)
            assert x['reason'] in ['conflicting_operations','negated_operation','unknown_operation','ambiguous_card','missing_card']
print('PASS: корректных строк',n)
PY
```

Для проверки потокобезопасной записи и восстановления без Python:

```sh
go test -count=1 -v ./internal/adapters/outbound
```

Тесты проверяют 100 конкурентных записей (две серии по 50), короткую запись, восстановление после нулевой записи и неполный хвост при старте. `go test -race -count=1 ./internal/adapters/outbound` ищет гонки при этих сценариях.

**Ограничения:** append под мьютексом защищает от смешивания записей в одном процессе, а не при нескольких процессах-писателях. `Write` без `fsync` не доказывает устойчивость к отключению питания. Проверка хвоста смотрит последний перевод строки, а не каждую старую строку. Для промышленной приёмки нужны отдельно согласованные требования о долговечности, ротации и восстановлении.

## B12. Проверить конфиденциальность и технический лог

Выполни тест из корня:

```sh
go test -count=1 -v ./internal/adapters/inbound/http -run '^TestFieldsAndTelemetryFor50SyntheticSMS$'
```

Это проверка 50 синтетических SMS (успешные, ручной разбор, невалидные данные, отказы доступа), состава ответов и JSONL, поиска секретов, числа записей лога и метрик. PASS подтверждает этот конкретный локальный набор, а не генерацию ID реальным шлюзом.

Ручная проверка: отправь синтетический текст с маркерами, в том числе полным номером и телефоном. В ответе — только суффикс; в логе — ни номера, ни исходного текста. Используй новый `message_id`, не содержащий маркер:

```sh
post '{"message_id":"privacy-check","text":"Заблокируйте карту 1111222233330007, телефон +00000000000, MARKER_TEST_ABC"}'
# Должна быть строка результата с 0007, но не остальные данные:
grep 'privacy-check' "$CHECK_DIR/attempts.jsonl"
# Ищем запрещённые значения только в журнале и диагностике:
grep -lF -e '1111222233330007' -e '00000000000' -e 'MARKER_TEST_ABC' \
  -f "$CHECK_DIR/gateway" -f "$CHECK_DIR/monitor" \
  "$CHECK_DIR/attempts.jsonl" "$CHECK_DIR/diagnostic.jsonl"
```

При совпадении grep показывает только имя файла. Код 1 означает отсутствие совпадений, код 2 означает ошибку чтения. Нельзя искать по `0007`: последние 4 цифры разрешены в результате. В stderr POST-событие выглядит примерно так:

```json
{"request_id":"req-...","outcome":"parsed","http_status":200,"duration_ms":0.28}
```

Фактические ID и время отличаются. У старта/остановки другая форма, например `{"outcome":"server_started"}`; не считай их POST-событиями. Если `writeJSON` не смог доставить ответ, outcome может иметь суффикс `_response_write_failed`. Проверка «нет полного номера в логе» не доказывает, что он не существует в оперативной памяти (он нужен для разбора). Не собирай/не отправляй реальные секреты для диагностики.

## B13. Проверить метрики и отличить их от лога

```sh
curl -q --noproxy '*' -sS -i -H "@$CHECK_DIR/monitor.header" http://127.0.0.1:8080/metrics
curl -q --noproxy '*' -sS -i -H "@$CHECK_DIR/gateway.header" http://127.0.0.1:8080/metrics
curl -q --noproxy '*' -sS -i http://127.0.0.1:8080/metrics
```

Первый должен вернуть 200 и текст Prometheus (`Content-Type: text/plain; version=0.0.4; charset=utf-8`), второй 403, третий 401. Это GET, не POST; эти запросы не увеличивают счётчик разбора. Счётчики накопительные с момента запуска процесса. Чтобы проверить ровно три новых события, используй разность: сохрани до, сделай три POST, сохрани после:

```sh
curl -q --noproxy '*' -sS -H "@$CHECK_DIR/monitor.header" http://127.0.0.1:8080/metrics > "$CHECK_DIR/metrics-before.txt"
post '{"message_id":"metric-1","text":"Разблокируйте карту 0007"}'
post '{"message_id":"metric-2","text":"Заблокируйте карты 1234 и 5678"}'
curl -q --noproxy '*' -sS -i -H 'Content-Type: application/json' --data-binary '{"message_id":"metric-3","text":"ok"}' http://127.0.0.1:8080/api/v1/sms/parse
curl -q --noproxy '*' -sS -H "@$CHECK_DIR/monitor.header" http://127.0.0.1:8080/metrics > "$CHECK_DIR/metrics-after.txt"
diff -u "$CHECK_DIR/metrics-before.txt" "$CHECK_DIR/metrics-after.txt"
```

Ожидается +1 на `status="200",outcome="parsed"`, +1 на `status="200",outcome="manual_review"`, +1 на `status="401",outcome="unauthenticated"`. Если строки не было ранее, она появляется со значением 1. Суммарно +3. Гистограмма count для HTTP 200 увеличивается на 2, а не на 3. `diff` с кодом 1 означает различие файлов, здесь это ожидается. Не сравнивай значения задержки с числом из примера: это фактическое время.

`le="0.2"` — число HTTP 200 ≤200 мс (если latency target 200ms). `+Inf` — все HTTP 200, sum — сумма секунд, count — количество. Один конечный bucket не даёт точного p95. Шлюз должен измерять реальную задержку и сетевые тайм-ауты отдельно. Алертов Grafana/Prometheus в архиве нет.

## B14. Как остановить сервер и убрать тестовые файлы

Вернись к терминалу 1, нажми Ctrl+C один раз. Сервер перестаёт принимать запросы, ждёт активные до shutdown timeout, закрывает журнал. Ожидается служебное `server_stopped`, код завершения 0 (если завершение корректное). Во втором терминале curl после остановки перестанет соединяться — ожидаемо. Сохрани протокол и нужные тестовые результаты. Временный каталог из B4 можно удалить через Finder/Проводник после проверки; сначала убедись, что это именно созданная временная папка, а не исходники или рабочий журнал. Не запускай удаление по чужому пути. Собранный бинарник не обязателен в ZIP сдачи.

---

# Часть C. Приёмка по критериям ДЗ 4 и NFR проекта

## C1. Чек-лист задания

| Критерий из hometask4 | Как проверить | Статус текущего разбора |
|---|---|---|
| Компиляция и запуск | B3, B4, smoke | PASS на Go 1.23.2 Linux |
| Разделение слоёв | Открыть `domain`, `application`, `adapters`, `infrastructure`; проверить импорты и вызовы | Содержательно выполнено; лог/метрики конкретные зависимости |
| Hardcode/Magic Numbers | config.go и .env.example, отсутствие фиксированного пути в Domain, именованные лимиты API | Выполнено для путей и рабочих настроек; 4/16 и лимиты v1 — контрактные правила |
| SRP | Extract не пишет файл, Execute не знает HTTP, Journal не разбирает SMS | Выполнено |
| Error Handling | B8–B10, Journal, defer, shutdown | Основные ошибки обработаны; panic не гарантирует JSON 500 |
| Удаление debug | B12, slog и allowlist | Штатный набор тестов прошёл; ID зависит от шлюза |
| HTTP без консольного цикла | Routes, main, curl | PASS |
| Потокобезопасность | B11, race tests, slots/mutex/atomic | PASS на выполненных сценариях; один процесс на файл |
| Append | B11 и тесты journal | PASS |
| Корректные JSON-ответы | smoke, contract tests, B7/B8 | Штатные сценарии PASS; дополнительные отрицания FAIL по смыслу |

Критерии задания не содержат готовой численной шкалы, поэтому не назначаю произвольную итоговую оценку. Рекомендация: считать базовую техническую реализацию выполненной, указать дефекты эвристики и ограничения целевой эксплуатации.

## C2. Что ещё надо проверить, если преподаватель спрашивает про ДЗ 1/2 целиком

| Критерий | Что делать на полном стенде | Как оценить |
|---|---|---|
| Q1/NFR-01 | Получить 1000 независимо размеченных SMS, фиксированная версия правил, прогнать один раз, сравнить status и operation/card_last4 либо status/reason; отдельный обязательный набор D-02 | ≥950 точных совпадений и все обязательные случаи верны. Сейчас не проверено; случаи отрицаний из аудита включены в регрессионные тесты |
| Q2/NFR-02 | Проверить генерацию непрозрачного ID в реальном шлюзе; 50 синтетических SMS с маркерами, полными номерами, телефонами, токенами; искать в ответах, ID, логах и JSONL | 0 запрещённых совпадений; обе роли доступа. Локальная часть подтверждена штатным тестом, шлюз нет |
| Q3/NFR-03/FR-07/08 | Подать 500 SMS/мин со стабильными известными ID, остановить парсер на 60 с, восстановить, прекратить подачу; прогнать 429/503/тайм-аут с двумя попытками, потерю ответа после записи, ручной маршрут, 400/500 без повтора; при 500 проверить алерт | За 10 мин очередь пуста; множество ID CRM точно равно входному; на каждый ID один тикет; в JSONL могут быть повторные попытки. Сейчас только локальные сценарии, CRM/шлюза нет |
| Q4/NFR-04 | На безопасном стенде 15 000 валидных запросов через шлюз равномерно, каждые 0,12 с в среднем, 30 мин. Включить parsed/manual_review, записать время начала/конца и исход каждого запроса | p95 только по HTTP 200 ≤200 мс; 429/5xx/тайм-аут ≤15 из 15 000. Сейчас не прогонялся |
| Q5/NFR-05 | На парсере 3 POST → +3; на шлюзе 80 parsed, 10 manual_review, 10 технических сбоев | 100 вызовов, 10 ошибок, 10/90 = 11,11% ручных разборов, p95 по 90 HTTP 200; внешнего дашборда нет |
| Q5/NFR-06 | Две последовательные минуты по 100 запросов: 6+6 сбоев, отдельно 5+5 и 6+5 | Только 6+6 → алерт ≤60 с после второго окна. В архиве правила оповещения нет |
| Q6/NFR-07 | Собрать CI-образ, получить digest, развернуть тот же образ в двух Linux-средах с разными настройками, readiness и контрольный POST | Хеш одинаковый, оба ответа соответствуют эталону. В архиве нет CI/Dockerfile, проверено лишь локально |
| Q7/NFR-08/FR-09 | Пилот 50 сопоставимых пар SMS, с подсказкой/без, чередовать порядок; мерить время от открытия до фиксации, правильность по разметке | Медиана с подсказкой ≤0,7 от контрольной, доля верных решений не ниже. Нет пилота/CRM |

### Как посчитать метрики после получения результатов

- Exact match: число полностью совпавших ответов / 1000 × 100%. Например 952 → 95,2% (это условный пример, не результат прогона).
- Доля технических сбоев: (429 + 5xx + тайм-ауты) / все 15 000 × 100%. 15 → 0,1%, 16 → 0,1067%, уже не проходит.
- p95: отсортировать длительности HTTP 200 в миллисекундах, взять значение на позиции `ceil(0.95 * N)` (нумерация с 1). Порог ≤200. Не подменять средним временем или одним запросом.
- Проверка ID: множества равны, плюс количество тикетов = количество уникальных ID. Равенство только количества недостаточно: возможна потеря одного ID и дубль другого.
- Доля manual_review = manual_review / (parsed + manual_review). Не считать ручную проверку техническим сбоем.
- Медиана: средний элемент отсортированного списка (среднее двух средних при чётном N). Снижение = `(контрольная - новая) / контрольная * 100%`. Дополнительно сравнить доли правильных решений.

Нагрузочные испытания проводятся только в локальной/разрешённой тестовой среде. Не направляй нагрузку на реальный банковский API. Короткий smoke или 100 конкурентных записей не заменяют заданный 30-минутный тест. Не выдавай искусственную выборку из одинаковых SMS за независимо размеченные 1000.

## C3. Типовые проблемы и решение

| Видишь | Что это значит | Что делать |
|---|---|---|
| `command not found: go` | Go отсутствует в PATH | B1, открыть новый терминал |
| `go.mod file not found` | Не в корне проекта | B2, проверить pwd/ls |
| `invalid configuration` / `SMS_... required` | env не загружены | Повторить B4 в каталоге модуля |
| `listen_failed` | Порт занят или адрес неверный | Остановить свой прежний экземпляр или выбрать `SMS_LISTEN_ADDR=127.0.0.1:8081` и поменять URL |
| `journal_open_failed` | Путь не существует, нет доступа, не обычный файл | Создать отдельный доступный каталог, проверить env |
| `journal_incomplete_line` | Файл не заканчивается новой строкой | Остановить процесс, сохранить копию, восстановить неполный хвост по процедуре в README; для учебного теста создать новый файл |
| `curl: (7) Failed to connect` | Нет соединения с сервером | Проверить первый терминал, `/health`, порт |
| `curl: (28) ... timed out` | Ответ не пришёл вовремя | Проверить сервер и журнал, не утверждать, что запись не произошла |
| 401 | Нет правильного токена | Проверить `Bearer ` и значение, роль |
| 403 | Токен другой роли | gateway для POST, monitoring для GET metrics |
| 400 | Невалидный запрос | Content-Type, кавычки, оба поля, пределы; см. B8 |
| 200/manual_review | Смысл SMS требует оператора | Это штатный исход, сверить reason |
| 429 | Нет слота | Повтор на шлюзе, тест B10 |
| 503 | Не готов или неудачная запись | Сверить ready и диагностический лог, тест B10 |
| `WARNING: DATA RACE` | Найдена гонка в проверенном сценарии | FAIL, сохранить вывод и файл/строку |
| Swagger Try it out не работает | Условный URL, CORS или сервер не запущен | Проверять YAML отдельно, API curl на localhost |
| Mermaid не рисуется | Ошибка синтаксиса/поддержки C4 | Проверить рендерер и отдельный блок |

## C4. Шаблон протокола проверки (заполнять по факту)

```text
Дата / ОС / версия Go:
Архив и версия проверяемой работы:
ДЗ 3: комплектность: PASS / FAIL
Mermaid layered / container / component / sequence: ...
OpenAPI 3.0.3 в Swagger: ... (ошибки/предупреждения)
Связность с FR/NFR: ...
ДЗ 4: go build: ...; go test: ...; go vet: ...; go test -race: ...
Smoke: ... (четыре статуса, JSONL, метрики)
Ручные POST: ... (ID, ожидаемый ответ, фактический ответ)
Невалидные запросы и доступ: ...
429/500/503 (названия тестов): ...
Журнал, повтор, права: ...
Конфиденциальность: ...
Метрики: ...
Дополнительные дефекты: ...
Не проверено и почему: ...
Вывод: ...
```

Пример отчёта о дефекте:

```text
ID: AUDIT-01
Требование: D-02 / FR-05 / Q1 — отрицание в той же фразе.
Предусловия: готовый сервис, токен шлюза, доступный тестовый журнал.
Запрос: POST /api/v1/sms/parse
JSON: {"message_id":"audit-neg-1","text":"Не очень хочу блокировать карту 1234"}
Ожидалось: 200/manual_review/negated_operation, без operation и card_last4.
Получено: 200/parsed/block/1234.
Воспроизведено: Linux, Go 1.23.2, исходный архив без изменений.
Причина по коду: operationNegated прерывает поиск на незнакомом слове.
Вывод: FAIL по смыслу; расширить/пересмотреть отрицания, добавить регрессионный тест.
```

На защите лучше показать один реальный баг с точным входом и результатом, чем заявлять недоказанное «всё работает идеально». Сервис формирует подсказку, не выполняет действие, но ошибочная подсказка всё равно существенна для банка.
