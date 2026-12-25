# Dependencies

**Last updated:** 2026-12-14

Документ содержит перечень основных зависимостей проекта, их назначение и историю значимых обновлений.

**Источником фактических версий являются `go.mod` и конфигурационные файлы.**

## Dependencies

### Code Quality

| Dependency | Version | Purpose |
|---|---|---|
| golangci-lint/v2 | v2.16.0 | Статический анализ кода |

### Code Generation

| Dependency | Version | Purpose |
|---|---|---|
| oapi-codegen/v2 | v2.9.0 | Генерация Go-кода из OpenAPI |
| protoc-gen-go | v1.36.12 | Генерация Protobuf-моделей |
| protoc-gen-go-grpc | v1.6.2 | Генерация gRPC-серверов и клиентов |
| protoc-gen-doc | v1.5.1 | Генерация документации из Protobuf |
| mockgen | v0.6.0 | Генерация моков интерфейсов |

### HTTP & gRPC

| Dependency | Version | Purpose |
|---|---|---|
| chi | v5.5.0 | HTTP-маршрутизация |
| oapi-codegen/runtime | v1.10.0 | Runtime-компоненты сгенерированного OpenAPI-кода |
| nethttp-middleware | v1.3.1 | Валидация HTTP-запросов по OpenAPI-контракту |
| kin-openapi | v0.154.0 | Работа с OpenAPI-спецификациями |
| grpc-go | v1.86.0 | Реализация gRPC-клиентов и серверов |

### Configuration & Validation

| Dependency | Version | Purpose |
|---|---|---|
| caarlos0/env | v11.4.1 | Загрузка конфигурации из переменных окружения |
| go-playground/validator | v10.20.0 | Валидация Go-структур |
| protovalidate-go | v1.4.1 | Валидация Protobuf-сообщений |

### Database

| Dependency | Version | Purpose |
|---|---|---|
| pgx | v5.11.0 | Работа с PostgreSQL и управление пулом соединений |
| goose | v3.30.2 | Управление миграциями базы данных |

### Messaging

| Dependency | Version | Purpose |
|---|---|---|
| franz-go | v1.22.4 | Kafka producer и consumer |
| franz-go/pkg/kadm | v1.20.1 | Административные операции с Kafka |

### Observability

| Dependency | Version | Purpose |
|---|---|---|
| OpenTelemetry | v1.48.0 | Инструментирование приложения и сбор телеметрии |
| otelpgx | v0.14.0 | Инструментирование PostgreSQL |

### Testing

| Dependency        | Version | Purpose                             |
| -------------------| ---------| -------------------------------------|
| Testcontainers Go | v0.45.0 | Управление тестовой инфраструктурой |
| goleak            | v1.3.0  | Обнаружение утечек горутин          |
| gotest.tools/v3   | v2.2.0  | Аналог testify          |
| go-testdeep       | v1.16.0 | HTTP проверки через `tdhttp` и сравнение JSON |

## Update History

### 2026-12-14

#### oapi-codegen: v2.8.0 → v2.9.0

- Исправления генерации моделей с `allOf`, `anyOf` и `oneOf`.
- Переиспользование схем при генерации структур с `allOf`, сокращающее дублирование полей.
- Nullable-поля больше не помечаются автоматически как `omitempty`.
- Исправления кодирования URL.

#### goose: v3.29.0 → v3.30.2

- Добавлен официальный Docker-образ для выполнения миграцй.
- Улучшена производительность.
- Расширена поддержка переменных окружения.
- Исправления механизма блокировок.

#### protovalidate-go: v1.0.0 → v1.4.1

- Улучшение производительности благодаря нативной валидации.
- Исправления корректности правил валидации.

#### Testcontainers Go: v0.44.0 → v0.45.0

- Клиентские SDK вынесены из основного модуля.
- Сокращено количество ненужных транзитивных зависимостей.
- **Breaking changes** нету

**Важно** существующая проблема с Ryuk не решена.

#### OpenTelemetry: v1.47.0 → v1.48.0

- Исправления, связанные с потенциальной утечкой секретов.
- Улучшена синхронизация `TracerProvider.Shutdown` с операциями span processors.
- Исправления повторных попыток экспорта при временных сетевых сбоях.
- Защита от nil panic.
- Исправления обработки rate limit, backoff и таймаутов.

#### otelpgx: v0.13.0 → v0.14.0

- Добавлена возможность фильтрации ошибок, регистрируемых в spans.
- Сокращено количество аллокаций и операций копирования.
