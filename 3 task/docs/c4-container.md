# C4 Container

API Service объединяет в одном Go-процессе REST Controller, Use Case и Model Adapter. Use Case управляет разбором и записью, а Model Adapter реализует правила Domain. На уровне контейнеров C4 они показаны как роли API Service. Внутри системы также находится локальный журнал попыток. Диагностическое хранилище показано в границе внешней платформы банка. Вызовы между ролями сервиса раскрыты в [C4 Component](c4-component.md). JSONL хранит результаты попыток разбора. Централизованная платформа логирования банка владеет выделенным диагностическим индексом Log Storage и управляет им.

```mermaid
C4Container
    Person(customer, "Клиент банка", "Отправляет SMS")
    Person(operator, "Оператор", "Проверяет заявку в CRM")
    System_Ext(gateway, "SMS-шлюз", "Принимает SMS, хранит очередь, повторяет доставку")
    System_Ext(crm, "CRM", "Один тикет на message_id")
    System_Boundary(system, "Банковский SMS-парсер") {
        Container(api, "API Service", "Один Go-процесс / HTTP", "REST Controller, Use Case, Model Adapter")
        ContainerDb(journal, "Журнал попыток", "Локальный файл JSONL", "Одна строка на сохранённую попытку")
    }
    System_Boundary(logging, "Внешняя платформа логирования банка") {
        Container(collector, "Сбор логов", "Агент платформы", "Собирает служебные события")
        ContainerDb(logs, "Log Storage", "Выделенный индекс", "Служебные события парсера")
    }
    System_Ext(monitoring, "Мониторинг", "Prometheus / Grafana и канал дежурного")
    Rel(customer, gateway, "Отправляет обращение", "SMS")
    Rel(operator, crm, "Проверяет тикет", "HTTPS")
    Rel(gateway, api, "POST /api/v1/sms/parse", "HTTPS / JSON")
    Rel(gateway, crm, "Тикет", "HTTPS/JSON")
    Rel(api, journal, "Append", "JSONL")
    Rel(api, collector, "Служебные события", "stderr / JSON")
    Rel(collector, logs, "Запись", "HTTPS/JSON")
    Rel(monitoring, api, "GET /metrics", "HTTPS")
    Rel(monitoring, gateway, "Читает метрики доставки", "HTTPS / text")
    UpdateRelStyle(gateway, crm, $offsetX="-45", $offsetY="-28")
    UpdateRelStyle(api, journal, $offsetX="-45", $offsetY="-27")
    UpdateRelStyle(collector, logs, $offsetX="-40", $offsetY="-27")
    UpdateRelStyle(monitoring, api, $offsetX="-115", $offsetY="35")
    UpdateLayoutConfig($c4ShapeInRow="2", $c4BoundaryInRow="1")
```

Шлюз получает результат в ответ на POST и доставляет его в CRM. Исходный текст для оператора передаётся из шлюза в CRM по внутреннему каналу. Потеря HTTP-ответа может дать ещё одну строку попытки с тем же `message_id`. В CRM по этому ключу сохраняется один тикет. Для Q4 и Q5 основные измерения берутся на шлюзе, поскольку там видны тайм-ауты и ошибки подключения.
