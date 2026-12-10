# Trip Service

Go-сервис для поездок и маршрутов с HTTP и gRPC. PostgreSQL хранит поездки, историю статусов и координаты. Через Kafka сервис принимает команды на создание поездок и публикует события о завершении. Контракты находятся в `contracts/`, правила разработки — в `docs/`.

## Требования

- Go 1.27.2 или новее.
- `make` и `tripgoctl` для локальной инфраструктуры.
- `protoc` для кодогенерации и Docker для интеграционных тестов.
- Node.js и npm для `make spec-lint`.

Инструменты генерации, миграций и моков закреплены в `go.mod` и запускаются через `go tool`.

## Локальный запуск

В корне репозитория выполните:

```sh
tripgoctl cluster start
tripgoctl environment start
tripgoctl connect
make migrate-up
make run
```

`tripgoctl connect` записывает адреса PostgreSQL, Push Service, брокера и коллектора в `.env` и выводит ссылку на Redpanda Console. При использовании собственного окружения скопируйте `.env.example` в `.env`, укажите свои адреса и создайте три топика из таблицы ниже. `make generate` обновляет Go-код по HTTP- и gRPC-контрактам, а также тестовые моки. `make help` показывает доступные команды.

## Проверка сервиса

```sh
curl http://localhost:8080/health
curl http://localhost:8080/ready
```

Оба эндпоинта возвращают `200` и `{"status":"ok"}`, когда сервис и БД доступны. При недоступной БД `/ready` возвращает `503` и `{"status":"unavailable"}`.

Создание поездки:

```sh
curl -i http://localhost:8080/api/v1/trips \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id":"5cb72c04-7650-45c9-a79b-bcdba0631e0c",
    "driver_id":"8860b315-ec86-42eb-a17c-7c163d721ff5",
    "price":1450,
    "start_point":{"latitude":59.9398,"longitude":30.3146},
    "end_point":{"latitude":59.929,"longitude":30.3626}
  }'
```

Ответ `201` содержит поездку и заголовок `Location`. По возвращённому `id` доступны `GET /api/v1/trips/{id}` и `POST /api/v1/trips/{id}/finish`.

## gRPC

Сервер слушает `GRPC_ADDR` (по умолчанию `:9091`). Включены reflection и `grpc.health.v1.Health`. HTTP и gRPC работают с одними поездками и вызывают общие сценарии.

| Метод `tripgo.trip.v1.TripService` | Назначение |
|---|---|
| `CreateTrip` | Создать поездку |
| `GetTrip` | Получить поездку по UUID |
| `FinishTrip` | Завершить активную поездку |
| `AddPosition` | Добавить координаты с временем записи |
| `ListPositions` | Получить точки маршрута по времени записи. Доступны включительные границы `from`, `to` и положительный `limit` |

| Ошибка | gRPC | HTTP |
|---|---|---|
| Невалидный запрос | `INVALID_ARGUMENT` | 400 |
| Поездка отсутствует | `NOT_FOUND` | 404 |
| Поездка уже завершена | `FAILED_PRECONDITION` | 409 |
| У водителя есть активная поездка | `ALREADY_EXISTS` | 409 |
| Внутренняя ошибка | `INTERNAL` | 500 |

```sh
grpcurl -plaintext localhost:9091 list
grpcurl -plaintext -d '{"service":"tripgo.trip.v1.TripService"}' localhost:9091 grpc.health.v1.Health/Check
grpcurl -plaintext -d "{\"trip_id\":\"$TRIP_ID\"}" localhost:9091 tripgo.trip.v1.TripService/GetTrip
```

## Kafka

| Топик | Назначение | Ключ | Заголовки |
|---|---|---|---|
| `trip.events.v1` | Исходящий `TripCompletedEvent` | `trip_id` | `event_type=trip.completed`, `event_id`, `content-type=application/json` |
| `trip.commands.v1` | Входящий `CreateTripCommand` | `driver_id` | `content-type=application/json` |
| `trip.commands.v1.dlq` | Команды, которые не удалось обработать | Исходный ключ | Исходные заголовки и `dlq.reason`, `dlq.error`, `dlq.original_topic`, `dlq.original_partition`, `dlq.original_offset`, `dlq.occurred_at` |

Публикуйте команды через Redpanda Console с ключом `driver_id`, чтобы команды одного водителя шли по порядку в одной партиции. Форматы сообщений и примеры есть в [контрактах курса](https://github.com/course-go-autumn-2026/course/blob/main/homework/contracts/events/README.md).

```json
{
  "command_id": "3a7c1e55-2f90-4b6d-9a11-6d4e0f2b8c73",
  "user_id": "5cb72c04-7650-45c9-a79b-bcdba0631e0c",
  "driver_id": "8860b315-ec86-42eb-a17c-7c163d721ff5",
  "start_point": {"latitude": 59.9398, "longitude": 30.3146},
  "end_point": {"latitude": 59.929, "longitude": 30.3626},
  "price": 1450,
  "issued_at": "2026-08-24T12:00:00Z"
}
```

Группа `trip-service` обрабатывает партиции параллельно, внутри каждой соблюдает порядок. `command_id`, поездка и история статуса сохраняются одной транзакцией. Повтор того же `command_id` даёт результат `duplicate`. Ошибка формата или создания отправляет исходную команду в DLQ. Оффсет коммитится после создания, распознанного повтора или подтверждения записи в DLQ. При сбое записи в DLQ или коммита неподтверждённое сообщение может прийти повторно. При успешной записи в DLQ обработка продолжается со следующей команды.

Завершение поездки коммитится в PostgreSQL перед публикацией. Если сервис упадёт между коммитом и отправкой или брокер не примет событие, поездка останется завершённой, а событие может потеряться. При ошибке отправки сервис пишет `Error`, увеличивает `tripgo.events.published{result="error"}` и возвращает успешный ответ на завершение поездки.

Сервис передаёт W3C Trace Context в gRPC-метаданных и Kafka-заголовках. Метрики лабораторной включают длительность gRPC-вызовов и публикаций, результаты публикации и обработки команд, а также лаг группы. Сигнал остановки прекращает приём запросов и чтение Kafka. Активные запросы и текущие команды могут завершиться в пределах `SHUTDOWN_TIMEOUT`.

## Опрос устаревших поездок

`сканер → ограниченная FIFO-очередь → воркеры → Push Service`

Каждый тик сканер одним запросом выбирает активные поездки, начиная с самой давно молчащей. Возраст отсчитывается от последней координаты или начала поездки. Если очередь заполнена, сканер пропускает задачу, пишет Warn и увеличивает `tripgo.stale_checks{result="dropped"}`. Поездка снова участвует в следующем опросе. Пока задача ожидает или выполняется, повторная постановка исключена.

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `POSITION_CHECK_INTERVAL` | `30s` | Период сканирования и повторного запроса координаты |
| `POSITION_STALE_AFTER` | `60s` | Возраст координаты, после которого нужен опрос |
| `POSITION_WORKERS` | `4` | Максимум одновременных запросов |
| `POSITION_QUEUE_SIZE` | `100` | Число ожидающих задач |
| `PUSH_GRPC_ADDR` | Из `.env` от tripgoctl | Адрес gRPC Push Service |
| `PUSH_REQUEST_TIMEOUT` | `1s` | Таймаут одной попытки |
| `SHUTDOWN_TIMEOUT` | `10s` в окружении курса | Бюджет остановки серверов, consumer и пула воркеров |
| `SHUTDOWN_CLOSE_TIMEOUT` | `3s` | Отдельный бюджет закрытия ресурсов и выгрузки телеметрии |

`POST /api/v1/trips/{tripId}/positions` и gRPC `AddPosition` сохраняют точку. PostgreSQL атомарно обновляет `last_position_at` до максимального времени записи. После успешного коммита ожидающий пуш отменяется. Пул использует одно gRPC-соединение с Push Service, каждый вызов ограничен `PUSH_REQUEST_TIMEOUT`. `GET /api/v1/trips/{tripId}/positions` возвращает маршрут по возрастанию `recorded_at`, затем `id`.

При остановке сканер закрывает очередь, воркеры дорабатывают задачи в пределах общего бюджета. После рестарта сканер восстанавливает список кандидатов из PostgreSQL.

Метрики очереди и занятых воркеров — `tripgo.position_requests.queue.size` и `tripgo.position_requests.workers.active`. Результат отправки и длительность видны в `tripgo.position_requests` и `tripgo.position_requests.duration`, число сохранённых точек — в `tripgo.positions.saved`. Полученные команды можно проверить через `tripgoctl environment logs push-service`.

## Тесты

```sh
make test
make test-unit
make test-db
make test-integration
```

`make test` запускает все тесты с детектором гонок и выводит покрытие Domain и Application. `make test-unit` запускает юнит-тесты без Docker. `make test-db` проверяет PostgreSQL, а `make test-integration` также проверяет Kafka на Redpanda. Testcontainers поднимает временные контейнеры для интеграционных проверок.

Интеграционные тесты проверяют маршруты, выборку устаревших поездок и откат записи при ошибке. Сценарий с Kafka проверяет создание поездки, повтор команды, DLQ, продвижение оффсета и публикацию события о завершении. Тесты пула проверяют дедупликацию, переполнение, отмену и остановку под нагрузкой с проверкой утечек горутин через goleak.

## Сборка

```sh
go build -o trips-service ./cmd/service
```

Для запуска бинарника переменные окружения должны быть заданы отдельно. OpenAPI-схема встроена в бинарник; наличие каталога `contracts/` в рабочей директории не требуется.
