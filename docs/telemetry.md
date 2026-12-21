# Метрики и трейсы TripGo

## Метрики
### Поездки

| Метрика | Тип | Единица | Атрибуты | Что измеряет |
| --- | --- | --- | --- | --- |
| `tripgo.trips.created` | Counter | поездки | — | Сколько поездок создано |
| `tripgo.trips.completed` | Counter | поездки | — | Сколько поездок завершено |

### Координаты и пул воркеров

| Метрика | Тип | Единица | Атрибуты | Что измеряет |
| --- | --- | --- | --- | --- |
| `tripgo.positions.saved` | Counter | координаты | — | Сколько точек маршрута сохранено |
| `tripgo.stale_checks` | Counter | поездки | `result`: `queued`, `duplicate`, `dropped` | Исход попытки поставить поездку в очередь |
| `tripgo.position_requests.queue.size` | Gauge | задачи | — | Текущая длина очереди |
| `tripgo.position_requests.workers.active` | Gauge | воркеры | — | Сколько воркеров занято |
| `tripgo.position_requests` | Counter | задачи | `result`: `success`, `error`, `cancelled` | Исход запроса координат. `cancelled` означает, что координата пришла, пока задача ждала в очереди |
| `tripgo.position_requests.duration` | Histogram | секунды | `result` | Длительность вызова Push Service |
| `tripgo.stale_checks.rows_read` | Histogram | строки | — | Сколько строк сканер прочитал за тик при порционной выборке. ЛР 3 со звёздочкой |

### HTTP и gRPC

| Метрика | Тип | Единица | Атрибуты | Что измеряет |
| --- | --- | --- | --- | --- |
| `http.server.request.duration` | Histogram | секунды | `http.request.method`, `http.route`, `http.response.status_code` | Длительность входящего HTTP-запроса. По статусу видны ошибки |
| `http.server.active_requests` | Up-down counter | запросы | `http.request.method`, `http.route` | Сколько HTTP-запросов выполняется сейчас |
| `rpc.server.duration` | Histogram | секунды | `rpc.method`, `rpc.grpc.status_code` | Длительность входящего gRPC-вызова Trip Service |
| `rpc.client.duration` | Histogram | секунды | `rpc.method`, `rpc.grpc.status_code` | Длительность исходящего gRPC-вызова. Коды Push Service видны раздельно, в том числе `UNAVAILABLE`, `DEADLINE_EXCEEDED` и `RESOURCE_EXHAUSTED` |

### PostgreSQL

| Метрика | Тип | Единица | Атрибуты | Что измеряет |
| --- | --- | --- | --- | --- |
| `db.client.operation.duration` | Histogram | секунды | `db.operation.name`, `db.collection.name`, `error.type` | Длительность операции с БД |

### Kafka

| Метрика | Тип | Единица | Атрибуты | Что измеряет |
| --- | --- | --- | --- | --- |
| `messaging.publish.duration` | Histogram | секунды | `messaging.destination.name` | Длительность публикации сообщения в топик |
| `tripgo.events.published` | Counter | события | `event_type` (`trip.completed`), `result`: `ok`, `error` | Исход публикации события. `error` означает, что событие потеряно |
| `tripgo.commands.consumed` | Counter | команды | `result`: `ok`, `duplicate`, `dlq` | Поездка создана, команда уже обработана либо сообщение отправлено в DLQ |
| `tripgo.consumer.lag` | Gauge | сообщения | — | Отставание consumer group от конца топика команд |

## Трейсы

| Часть сервиса | Спаны | Атрибуты и связь | ЛР |
| --- | --- | --- | --- |
| HTTP-сервер | Спан на входящий запрос, имя `{method} {http.route}` | Принимает родительский контекст из HTTP-заголовков. При ошибке записывает `error.type` и выставляет статус `Error` | 2 |
| PostgreSQL | Спан на каждый запрос к БД | `db.operation.name`, `db.collection.name`. При ошибке записывает `error.type` и выставляет статус `Error` | 2 |
| Сканер координат и воркер | Спан проверки и спан обработки задачи | Спан воркера содержит `span link` на проверку, которая поставила задачу в очередь | 3 |
| Push Service | Отдельный спан исходящего вызова | Вызов выполняется внутри обработки задачи. В ЛР 4 используется gRPC | 3–4 |
| gRPC Trip Service | Спан входящего RPC | Для сквозного трейса контекст передаётся в gRPC metadata | 4 |
| Kafka producer | Спан публикации. В варианте со звёздочкой имя `publish` | `messaging.destination.name`. Для сквозного трейса producer записывает контекст в заголовки сообщения | 4 |
| Kafka consumer | Спан обработки команды | Для сквозного трейса consumer продолжает контекст из заголовков. Запросы к БД попадают в тот же трейс | 4 |
### Именование спанов в проекте

Для инфраструктурных спанов придерживаемся OpenTelemetry Semantic Conventions. Для бизнес-спанов используем собственную конвенцию.

| Категория | Формат | Пример |
| --- | --- | --- |
| Messaging | `{destination} {operation}` | `trip.events.v1 send` |
| HTTP Server | `{method} {route}` | `GET /trips/{id}` |
| HTTP Client | `{method} {route}` | `GET` |
| gRPC | `{service}/{method}` | `trip.v1.TripService/CreateTrip` |
| Business | `{component} {operation}` | `trip create` |

### Общие атрибуты ресурса

| Атрибут | Значение |
| --- | --- |
| `service.name` | `trip-service` |
| `service.version` | Версия сборки |
| `service.namespace` | `trip |
| `deployment.environment` | `local` |правила п
### Attribute conventions

- Стандартные атрибуты определяются через пакет `semconv`.
- Ключи пользовательских атрибутов объявляются как константы типа `attribute.Key`.
- Фиксированные значения атрибутов объявляются как строковые константы.
- Атрибуты создаются непосредственно в месте использования через типизированные методы `String`, `Int`, `Bool` и другие.
- Константы располагаются в пакете, которому принадлежит соответствующая телеметрия.
