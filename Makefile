-include .env
export

.DEFAULT_GOAL=help

.PHONY: help dev run infra check test
.PHONY: migrate migrate-up migrate-down
.PHONY: spec-lint generate
.PHONY: test-unit test-db test-api test-integration test-kafka test-push generate-contracts generate-mocks
.PHONY: format lint

.NOTPARALLEL: dev generate

MIGRATION_DIR := migrations
OPENAPI_DIR := contracts/openapi
COVERAGE_DIR := coverage
DATABASE_URL_MIGRATION := $(DATABASE_URL)$(if $(findstring ?,$(DATABASE_URL)),&,?)options=-c%20lock_timeout%3D200ms
PROTO_DIR := contracts/proto
UNIT_PACKAGES = $(shell go list ./... | awk '!/\/internal\/tests\/integration(\/|$$)/')

help: # Все команды
	@awk 'BEGIN {FS = ":.*?# "} /^[a-zA-Z0-9_-]+:.*?# / \
		{printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}' Makefile

dev: infra migrate-up generate run # Запускает k8s, применяет миграции, генерит код из спек, запускает сервер

check: lint spec-lint test # Проверка перед коммитом

test: test-unit test-integration # Запуск всех тестов

run: # Запуск сервера
	go run ./cmd/service/

infra: # Сборка и запуск k8s
	@tripgoctl cluster start
	@tripgoctl environment start
	@tripgoctl connect

migrate: migrate-up # Применение миграций

migrate-up: # Применение миграций
	@test -n "$$DATABASE_URL" || { echo "DATABASE_URL не задана" >&2; exit 1; }
	@go tool goose -dir "$(MIGRATION_DIR)" postgres "$(DATABASE_URL_MIGRATION)"  up

migrate-down: # Откатывает последнюю миграцию
	@test -n "$$DATABASE_URL" || { echo "DATABASE_URL не задана" >&2; exit 1; }
	@go tool goose -dir "$(MIGRATION_DIR)" postgres "$(DATABASE_URL_MIGRATION)" down

spec-lint: # Линтинг всех спек (клиенты и апи). Нужен NodeJs и npm
	buf lint $(PROTO_DIR)
	npx --yes @redocly/cli@2.82.0 --config $(OPENAPI_DIR)/redocly.yaml lint

generate: generate-contracts generate-mocks # Генерация контрактов и моков

generate-contracts: # Генерация Go-кода из OpenAPI и proto
	@mkdir -p gen/openapi/service
	@mkdir -p gen/openapi/trip/v1 gen/openapi/push/v1
	@go tool oapi-codegen --config $(OPENAPI_DIR)/service/codegen.yaml $(OPENAPI_DIR)/trip/v1/openapi.yaml
	@go tool oapi-codegen --config $(OPENAPI_DIR)/trip/v1/codegen.yaml $(OPENAPI_DIR)/trip/v1/openapi.yaml
	@go tool oapi-codegen --config $(OPENAPI_DIR)/push/v1/codegen.yaml $(OPENAPI_DIR)/push/v1/openapi.yaml
	@buf lint $(PROTO_DIR)
	@buf generate $(PROTO_DIR) --template $(PROTO_DIR)/buf.gen.yaml

generate-mocks: # Генерация моков
	@go generate ./internal/...

test-unit: # Unit тесты
	$(call run_tests,unit,,$(UNIT_PACKAGES))

test-integration: # Все интеграционные тесты
	$(call run_tests,integration,-timeout 5m,./internal/tests/integration/...)

test-db: # Интеграционные тесты бд
	$(call run_tests,db,-timeout 5m,./internal/tests/integration/repository/...)

test-api: # Интеграционные тесты api
	$(call run_tests,api,-timeout 5m,./internal/tests/integration/api/...)

test-kafka: # Интеграционные тесты Kafka
	$(call run_tests,kafka,-timeout 5m,./internal/tests/integration/kafka/...)

test-push: # Интеграционные тесты Push gRPC
	$(call run_tests,push,-timeout 5m,./internal/tests/integration/push/...)

# $(1) - название папки в COVERAGE_DIR
# $(2) - дополнительные флаги запуска
# $(3) - сканируемые пакеты
define run_tests
	@mkdir -p $(COVERAGE_DIR)/$(1)
	@go test -race -count=1 -shuffle=on $(2) \
		-coverprofile=$(COVERAGE_DIR)/$(1)/profile.out \
		-coverpkg=./... \
		$(3)
	@go tool cover -html=$(COVERAGE_DIR)/$(1)/profile.out -o $(COVERAGE_DIR)/$(1)/index.html
endef

format: # Форматирование
	go tool golangci-lint fmt ./...

lint: # Линтинг
	go tool golangci-lint run ./...
