# C4 Component для API Service

Номера у вызовов показывают основной порядок. Код работает внутри одного Go-процесса. Границы интерфейсов совпадают с [диаграммой слоёв](layered-architecture.md).

```mermaid
C4Component
    System_Ext(gateway, "SMS-шлюз", "Внутренний клиент")
    ContainerDb(journal, "Журнал попыток", "JSONL", "Одна строка на сохранённую попытку")
    Container_Boundary(api, "API Service") {
        Component(ctrl, "REST Controller", "Go net/http", "Доступ, валидация, ответ и итоговая диагностика")
        Component(uc, "Parse SMS Use Case", "Application", "Разбор, привязка message_id и сохранение результата")
        Component(ext, "Model Adapter", "Правила Domain / Extractor", "Команда и суффикс карты либо причина ручной проверки")
        Component(writer, "JSONL Journal", "ResultStore", "Сериализация и потокобезопасная запись")
        Component(log, "JSON Logger", "Служебное логирование", "Служебное событие в stderr по итоговому статусу HTTP")
        Component(met, "Prometheus Exporter", "Метрики HTTP", "Счётчики исходов и гистограмма")
    }
    Rel(gateway, ctrl, "1. Отправляет POST", "HTTPS / JSON")
    Rel(ctrl, uc, "2. Execute", "Go")
    Rel(uc, ext, "3. Extract", "Extractor")
    Rel(uc, writer, "4. Append", "ResultStore")
    Rel(writer, journal, "5. Запись", "JSONL")
    Rel(ctrl, log, "6a. Лог", "slog")
    Rel(ctrl, met, "6b. Метрики", "observe")
    UpdateRelStyle(gateway, ctrl, $offsetX="5", $offsetY="-40")
    UpdateRelStyle(ctrl, uc, $offsetX="-45", $offsetY="-25")
    UpdateRelStyle(writer, journal, $offsetX="30", $offsetY="-60")
    UpdateRelStyle(ctrl, log, $offsetX="-95", $offsetY="-100")
    UpdateRelStyle(ctrl, met, $offsetX="30", $offsetY="60")
    UpdateLayoutConfig($c4ShapeInRow="2", $c4BoundaryInRow="1")
```

Извлечение возвращает операцию и строку из четырёх цифр либо причину ручной проверки. По D-02 причины проверяются в порядке `conflicting_operations` → `negated_operation` → `unknown_operation` → `ambiguous_card` → `missing_card`. Отрицание относится к команде в той же фразе, включая конструкции «не нужно сейчас блокировать». После проверки команды правила учитывают карточные реквизиты в её контексте, в том числе перечисления с одним общим словом «карты». Автоматическая подсказка возможна для четырёх цифр и непрерывных 16 цифр. Одна карта в неподдерживаемой форме даёт `missing_card`. Два различных реквизита в контексте карты дают `ambiguous_card`, даже если один записан в неподдерживаемой форме. Последовательность из четырёх групп по четыре цифры считается одним реквизитом, недоступным для автоматического разбора. Два разных полных номера с совпадающим суффиксом считаются разными реквизитами. Повтор одного полного номера слитно и с пробелами или дефисами считается одним реквизитом.

## Порядок обработки и развилки

| Контрольный текст по D-02 | Результат после записи |
|---|---|
| «Не нужно сейчас блокировать карту 1234» | `200/manual_review`, `negated_operation` |
| «Заблокируйте карты 1234 и 5678» | `200/manual_review`, `ambiguous_card` |
| «Заблокируйте карту 0007 и карту 1111 2222 3333 5678» | `200/manual_review`, `ambiguous_card` |
| «Заблокируйте карту 1111 2222 3333 5678» | `200/manual_review`, `missing_card` |
| «Разблокируйте карту 0007» | `200/parsed`, `unblock`, строка `"0007"` |

```mermaid
sequenceDiagram
    participant G as SMS-шлюз
    participant C as REST Controller
    participant U as Parse SMS Use Case
    participant E as Domain
    participant J as JSONL Journal
    G->>C: POST с message_id и text
    alt Ранний отказ
        C-->>G: 401 / 403 / 400 / 429 / 503
    else Запрос принят
        C->>U: Execute
        U->>E: Extract через порт
        E-->>U: Операция и суффикс либо причина
        U->>J: Append результата с message_id
        alt Запись успешна
            J-->>U: Записано
            U-->>C: parsed или manual_review
            C-->>G: 200 и результат
        else Хранилище недоступно
            J-->>U: Ошибка сохранения
            U-->>C: Техническая ошибка
            C-->>G: 503 / service_unavailable и request_id
        end
    end
    Note over C: Одна запись диагностики и один учёт итога каждого POST
```

Ошибки доступа и валидации учитываются в REST Controller, где известен итог каждого POST. Для неожиданного сбоя предусмотрен `500/internal_error`. При отсутствии HTTP-ответа тайм-аут фиксирует шлюз. `GET /metrics` экспортирует служебные метрики. `GET /health` проверяет жизнеспособность процесса. `GET /ready` проверяет готовность сервиса, включая журнал.
