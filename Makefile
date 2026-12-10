-include .env
export

.DEFAULT_GOAL := help

MIGRATION_DIR := migrations
OPENAPI_DIR := contracts/openapi
PROTO_DIR := contracts/proto
GEN_DIR := gen
REDOCLY := @redocly/cli@2.82.0

DB_TEST_PACKAGES := ./internal/core/infra/repository/tests/...
COVERAGE_PACKAGES := ./internal/core/application/...,./internal/core/domain/...

GOLANGCI_LINT := go tool golangci-lint

.PHONY: help all infra run migrate-up migrate-down migrate down-migrate
.PHONY: generate openapi proto mocks spec-lint
.PHONY: test test-unit test-db test-integration format lint

help: ## Показать команды проекта
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "%-20s %s\n", $$1, $$2}' $(firstword $(MAKEFILE_LIST))

all: ## Поднять окружение, применить миграции, сгенерировать код и запустить сервис
	$(MAKE) infra
	$(MAKE) migrate-up
	$(MAKE) generate
	$(MAKE) run

infra: ## Поднять окружение курса и записать адреса зависимостей в .env
	tripgoctl cluster start
	tripgoctl environment start
	tripgoctl connect

run: ## Запустить Trip Service
	go run ./cmd/service

migrate-up: ## Применить ожидающие миграции PostgreSQL
	go tool goose -dir "$(MIGRATION_DIR)" postgres "$(DATABASE_URL)" up

migrate-down: ## Откатить последнюю миграцию PostgreSQL
	go tool goose -dir "$(MIGRATION_DIR)" postgres "$(DATABASE_URL)" down

migrate: migrate-up
down-migrate: migrate-down

generate: openapi proto ## Сгенерировать OpenAPI, protobuf и тестовые моки
	$(MAKE) mocks

openapi: ## Сгенерировать Go-код по HTTP-контрактам Trip Service и Push Service
	@mkdir -p $(GEN_DIR)/tripapi $(GEN_DIR)/pushapi
	go tool oapi-codegen --config $(OPENAPI_DIR)/trip.codegen.yaml $(OPENAPI_DIR)/trip.openapi.yaml
	go tool oapi-codegen --config $(OPENAPI_DIR)/push.codegen.yaml $(OPENAPI_DIR)/push.openapi.yaml

proto: ## Сгенерировать Go-код по protobuf-контрактам
	@mkdir -p $(GEN_DIR)
	@tools=$$(mktemp -d); trap 'rm -rf "$$tools"' EXIT; \
		go build -o "$$tools/" google.golang.org/protobuf/cmd/protoc-gen-go google.golang.org/grpc/cmd/protoc-gen-go-grpc && \
		PATH="$$tools:$$PATH" protoc -I $(PROTO_DIR) \
			--go_out=$(GEN_DIR) --go_opt=paths=source_relative \
			--go-grpc_out=$(GEN_DIR) --go-grpc_opt=paths=source_relative \
			$(PROTO_DIR)/trip/v1/trip_service.proto $(PROTO_DIR)/push/v1/push.proto

mocks: ## Обновить тестовые моки через go generate
	go generate ./...

spec-lint: ## Проверить оба OpenAPI-контракта через Redocly CLI
	npx --yes $(REDOCLY) --config $(OPENAPI_DIR)/redocly.yaml lint

test test-unit:
	@packages=./...; \
		if [ "$@" = test-unit ]; then \
			packages=$$(go list ./...) || exit $$?; \
			packages=$$(printf '%s\n' "$$packages" | awk '$$0 !~ /\/internal\/core\/infra\/repository\/tests(\/|$$)/'); \
		fi; \
		profile=$$(mktemp) && trap 'rm -f "$$profile"' EXIT && \
		go test -count=1 -race -coverpkg="$(COVERAGE_PACKAGES)" -coverprofile="$$profile" $$packages && \
		go tool cover -func="$$profile" | tail -n 1

test: ## Запустить все тесты с детектором гонок и покрытием
test-unit: ## Запустить юнит-тесты с детектором гонок и покрытием

test-db: ## Запустить интеграционные тесты PostgreSQL
	go test -count=1 -shuffle=on -race -timeout 5m -skip '^TestKafka' $(DB_TEST_PACKAGES)

test-integration: ## Запустить интеграционные тесты PostgreSQL и Redpanda
	go test -count=1 -shuffle=on -race -timeout 10m $(DB_TEST_PACKAGES)

format: ## Отформатировать Go-код
	$(GOLANGCI_LINT) fmt ./...

lint: ## Проверить Go-код линтером
	$(GOLANGCI_LINT) run ./...
