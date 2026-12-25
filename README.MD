# TripGo

Сервис поездок для лабораторных работ 1–4. HTTP и gRPC позволяют создать, получить и завершить поездку, сохранить координаты и прочитать маршрут. Данные хранятся в PostgreSQL. В ЛР 4 добавлены gRPC-клиент Push Service, создание поездок по командам Kafka и публикация событий о завершении.

## Локальный запуск

Нужны Go 1.27.2 или новее, GNU Make, работающий Docker, `tripgoctl` и Buf CLI. Для `make spec-lint` и `make check` также нужны Node.js и npm. Установка окружения описана в [инструкции курса](https://github.com/course-go-autumn-2026/course/blob/main/homework/docs/getting-started.md).

Из корня репозитория выполните:

```sh
make infra
make generate
make migrate
make run
```

`make infra` поднимает окружение ЛР 4 по [environment.toml](environment.toml) и выводит адреса сервисов. При старте окружения `tripgoctl` создаёт `.env`, который Make читает при следующем вызове. `make generate` генерирует код из OpenAPI и protobuf, а затем моки.

В другом терминале проверьте готовность:

```sh
curl -fsS http://localhost:8080/ready
```

При доступной БД ответ — `{"status":"ok"}`. gRPC слушает `localhost:9091`. Адреса Jaeger, Grafana и Redpanda Console можно снова вывести через `tripgoctl connect`. Для остановки нажмите Ctrl+C в терминале сервиса и выполните `tripgoctl environment stop`.

## Команды проверки

**Makefile содержит все обязательные цели лабораторных работ 1–4.** Для сдачи и проверки используйте команды Make. **Taskfile** предназначен для локальной разработки и отличается именами и поведением задач. Например, `task migrate:up` соответствует `make migrate`, а `task format` форматирует ещё и protobuf. [Требования курса к Makefile](https://github.com/course-go-autumn-2026/course/blob/main/homework/docs/conventions.md#9-makefile--с-лабораторной-работы-1)

| Команда | Что проверяет |
|---|---|
| `make test` | Все unit- и интеграционные тесты с `-race` |
| `make test-integration` | HTTP API, PostgreSQL, Kafka и gRPC-клиент Push Service. PostgreSQL и Redpanda запускаются через Testcontainers |
| `make lint` / `make spec-lint` | Go-код / контракты OpenAPI и protobuf |
| `make check` | Оба линтера контрактов, линтер Go и все тесты |

## Конфигурация

Значения для локального запуска берутся из сгенерированного `.env`. Пример формата — [.env.example](.env.example).

| Назначение | Переменные окружения |
|---|---|
| HTTP и gRPC | `HTTP_ADDR`, `GRPC_ADDR`, `HTTP_READ_HEADER_TIMEOUT`, `HTTP_READ_TIMEOUT`, `HTTP_WRITE_TIMEOUT`, `HTTP_IDLE_TIMEOUT`, `GRPC_MAX_CONNECTION_IDLE`, `GRPC_KEEPALIVE_TIME`, `GRPC_KEEPALIVE_TIMEOUT`, `GRPC_MIN_TIME` |
| Логи и остановка | `LOG_LEVEL`, `SHUTDOWN_TIMEOUT` |
| Подключение и пул БД | `DATABASE_URL`, `DATABASE_MIN_CONNS`, `DATABASE_MAX_CONNS`, `DATABASE_MAX_CONN_LIFETIME`, `DATABASE_CONNECTIONS_JITTER` |
| Таймауты БД | `DATABASE_CONNECT_TIMEOUT`, `DATABASE_PING_TIMEOUT`, `DATABASE_QUERY_TIMEOUT`, `DATABASE_TX_TIMEOUT` |
| Телеметрия | `OTEL_SERVICE_NAME`, `OTEL_RESOURCE_ATTRIBUTES`, `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_PROTOCOL`, `OTEL_TRACES_SAMPLER` |
| Опрос и Push | `POSITION_CHECK_INTERVAL`, `POSITION_STALE_AFTER`, `POSITION_QUEUE_SIZE`, `POSITION_WORKERS`, `PUSH_GRPC_ADDR`, `PUSH_REQUEST_TIMEOUT` |
| Kafka | `BROKER_BROKERS`, `CONSUMER_GROUP`, `TRIP_COMMANDS_TOPIC`, `TRIP_EVENTS_TOPIC`, `TRIP_COMMANDS_DLQ_TOPIC`, `BROKER_RECORD_DELIVERY_TIMEOUT`, `BROKER_PING_TIMEOUT`, `BROKER_REQUEST_TIMEOUT`, `TRIP_COMMAND_TIMEOUT` |

## Архитектура и решения

Входящие HTTP-, gRPC- и Kafka-обработчики находятся в `internal/core/api` и вызывают общие операции в `internal/core/application`. Правила поездки живут в `internal/core/domain`, PostgreSQL и исходящие клиенты — в `internal/core/infra`. Интерфейсы объявлены у потребителей, чтобы бизнес-логика могла работать с хранилищем и издателем событий через нужные ей методы. Зависимости собирает `internal/container`. [Схема слоёв](docs/architecture.md)

Менеджер транзакций передаёт транзакцию через контекст и переиспользует её при вложенном вызове. Поездка и её история сохраняются одним коммитом. Выбран `READ COMMITTED`: изменение состояния сериализуется блокировкой строки, а частичные уникальные индексы по водителю и пользователю запрещают вторую активную поездку при конкурентном создании.

## Опрос устаревших поездок

Сканер → ограниченная очередь → воркеры → Push Service. Раз в `POSITION_CHECK_INTERVAL` сканер выбирает активные поездки без координат дольше `POSITION_STALE_AFTER`. Для поездки без координат отсчёт идёт от её начала. Если очередь из `POSITION_QUEUE_SIZE` мест заполнена, сканер пропускает задачу и учитывает `result=dropped`. Если поездка останется устаревшей, она снова попадёт в выборку. `POSITION_WORKERS` задаёт число воркеров. Они вызывают `SendPush` по gRPC через общее соединение с `PUSH_GRPC_ADDR`. Таймаут каждого вызова — `PUSH_REQUEST_TIMEOUT`.

## API поездок

Контракт gRPC находится в `contracts/proto/trip/v1/trip.proto`. `CreateTrip` принимает `CreateTripRequest`.

| RPC сервиса `tripgo.trip.v1.TripService` | HTTP |
|---|---|
| `CreateTrip` | `POST /api/v1/trips` |
| `GetTrip` | `GET /api/v1/trips/{tripId}` |
| `FinishTrip` | `POST /api/v1/trips/{tripId}/finish` |
| `AddPosition` | `POST /api/v1/trips/{tripId}/positions` |
| `ListPositions` | `GET /api/v1/trips/{tripId}/positions` |

| Ошибка | gRPC | HTTP |
|---|---|---|
| Некорректный запрос | `INVALID_ARGUMENT` | 400 |
| Поездка не найдена | `NOT_FOUND` | 404 |
| Поездка уже завершена | `FAILED_PRECONDITION` | 409 |
| Водитель или пользователь занят | `ALREADY_EXISTS` | 409 |
| Внутренняя ошибка | `INTERNAL` | 500 |

## Kafka

| Топик | Ключ | Тело и заголовки |
|---|---|---|
| `trip.commands.v1` | `driver_id` | JSON-команда создания поездки, `content-type: application/json` |
| `trip.events.v1` | `trip_id` | JSON-событие, `event_type=trip.completed`, `event_id` совпадает с полем тела, `content-type: application/json` |
| `trip.commands.v1.dlq` | Исходный ключ | Исходные байты и заголовки плюс `dlq.reason`, `dlq.error`, `dlq.original_topic`, `dlq.original_partition`, `dlq.original_offset`, `dlq.occurred_at` |

Группа `trip-service` обрабатывает команды по порядку внутри партиции. Запись `command_id` и создание поездки проходят в одной транзакции. При повторной доставке consumer пропускает команду. Ошибки разбора, валидации и обработки отправляют запись в DLQ. Consumer подтверждает offset после коммита в БД, распознавания дубликата или подтверждённой отправки в DLQ.

Сервис публикует `trip.completed` после коммита в PostgreSQL. Если процесс остановится между коммитом и отправкой, событие потеряется. Если истёк таймаут ожидания подтверждения Kafka, результат доставки неизвестен. Ошибка попадает в лог и в `tripgo.events.published{result="error"}`. Поездка остаётся завершённой, HTTP-клиент получает 200.
