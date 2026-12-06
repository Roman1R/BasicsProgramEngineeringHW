# Протокол проверки ДЗ‑5

## Результаты локальной проверки

На macOS arm64 с Go 1.27.4 прошли `go test -count=1 ./...`, `go test -race -count=1 ./...` и `go vet ./...`. Smoke-тест через curl на loopback получил HTTP 200 в обеих ветках, HTTP 400 и 401 и проверил JSONL, счётчики и отсутствие тестовых токенов в выходных данных. Проверены ошибки для ID с признаками номера и совпадением с токеном, права журнала, ограничение HTTP-привязки и отказ smoke-теста для внешнего адреса.

## Команды приёмки

В корне проекта выполните следующие команды.

```sh
go build -o ./sms-parser ./cmd/sms-parser
go test -count=1 -v ./...
go vet ./...
go test -race -count=1 ./...
sh scripts/smoke.sh
```

| Контрольный вызов | Эталон |
| --- | --- |
| Разблокировка карты 0007 | `200`, `parsed`, `unblock`, строка `"0007"` |
| Блокировка двух разных карт | `200`, `manual_review`, `ambiguous_card` |
| Незавершённый JSON | `400`, `invalid_request`, серверный `request_id` |
| Вызов без токена | `401`, `unauthenticated`, серверный `request_id` |
| Хранилище закрыто после запуска обработчика | POST `503/service_unavailable`, readiness `503/not_ready`, health `200/alive` |

`scripts/smoke.sh` выполняет первые четыре POST реальным `curl` и сверяет JSONL с двумя успешными ответами. Скрипт использует только IPv4 loopback, обходит настройки curl и прокси, передаёт заголовки через временные файлы с ограниченными правами и проверяет отсутствие токенов в выходных данных. Перед отправкой авторизованных запросов он ждёт запись о запуске своего процесса и успешный ответ `/ready`. Для имитации сбоя хранилища и проверки кода `503` используется тест `TestHTTPStorageFailureAndReadiness`.

## Что проверяют автотесты

| Тест | Проверяемый результат |
| --- | --- |
| `TestSensitiveIDAndUnrecognizedRouteResponses`, `TestMultipleAuthorizationHeadersRejected` | Закрытые поля ошибки для ID с признаками номера или совпадением с токеном, сохранение коротких технических ID и UUID, отклонение повторных заголовков авторизации и отсутствие редиректов с данными пути. |
| `TestExecuteRejectsInvalidResultFieldsBeforeAppend`, `TestInvalidParserFieldsAreRedacted` | Значения полей результата проверяются перед сохранением и выдачей. При программном сбое тело ошибки состоит из кода и серверного ID. |
| `TestLoadConfigRestrictsPlainHTTPToLoopback`, `TestJournalRejectsSymlink`, `TestJournalRejectsIncompleteTailAtStartup` | HTTP без TLS доступен только на loopback IP. Путь журнала отклоняется для символической ссылки. Существующий журнал получает права 0600 на Unix до проверки неполного хвоста. |
| `TestRulesExtract` | Чистый разбор 0007, полный тестовый номер, приоритет причин D‑02. |
| `TestExecuteRequiresStorageBeforeSuccess` | Ошибка записи передаётся как ошибка хранилища, успешный результат отсутствует. |
| `TestFieldsAndTelemetryFor50SyntheticSMS` | Успех, ручной разбор, невалидные данные и отказы доступа. Проверяются точные формы JSONL, отсутствие полного текста, карты, телефона и токенов в результатах и диагностике, ровно 50 POST в метриках и логах. |
| `TestJournalAppendsAcrossConcurrentRequestsAndReopen` | Два прогона по 50 конкурентных записей с повторным открытием, 100 отдельных корректных строк. |
| `TestJournalStopsAfterPartialWrite`, `TestJournalRecoversAfterZeroBytesWritten`, `TestJournalRejectsIncompleteTailAtStartup` | Короткая запись блокирует следующие добавления. При нулевой записи возможен повтор. Журнал с оборванным хвостом отклоняется до восстановления. |
| `TestGatewayRetryAfterResponseWriteFailure` | Потеря HTTP-ответа после записи и повтор дают две целые строки одного ID. |
| `TestParseContract`, `TestParseLimitsConcurrentRequests` | Обе ветки `200`, обработка невалидного входа, разграничение ролей, `429`, `500` и `503`. |
| `TestParseV1Limits`, `TestLoadConfigEnforcesAPIV1Limits` | Границы API проверяются независимо. Конфигурация отклоняет попытку изменить лимиты опубликованного контракта v1. |
| `TestAuditResultsInHTTPAndJSONL` | Сценарии аудита проверяют состав ответа и совпадение полей со строкой JSONL. |

## Регрессии аудита

| Сценарий | Ожидаемый результат |
| --- | --- |
| «Не нужно сейчас блокировать карту 1234» | `200/manual_review`, `negated_operation`. |
| «Заблокируйте карты 1234 и 5678» | `200/manual_review`, `ambiguous_card`. |
| «Заблокируйте карту 0007 и карту 1111 2222 3333 5678» | `200/manual_review`, `ambiguous_card`. |
| Для HTTP-тела в пределах лимита длина `text` составляет 2048 / 2049 символов Unicode | `200` / `400`. |
| Для допустимой длины `text` тело занимает 32768 / 32769 байт | `200` / `400`. |

Для каждой ручной ветки ожидается, что HTTP-ответ и строка журнала содержат только `message_id`, `status` и `reason`.

Проверка уникальности тикета из FR‑08 требует стенда. На нём шлюз повторяет доставку прежнего `message_id` после потери ответа, а CRM показывает один тикет на этот ID.
