-include .env
export
TEMPLATE ?= gin
APP := ./templates/$(TEMPLATE)/cmd/api
MIGRATIONS := migrations
GOOSE_DRIVER := postgres
GOOSE_DBSTRING :=  host=$(DB_HOST) port=$(DB_PORT) user=$(DB_USERNAME) password=$(DB_PASSWORD) dbname=$(DB_NAME) sslmode=$(DB_SSLMODE)

check-template:
	$(if $(wildcard ./templates/$(TEMPLATE)/cmd/api),,$(error unknown TEMPLATE=$(TEMPLATE) (gin|chi)))

run: check-template
	go run $(APP)

build: check-template
	go build -o bin/api $(APP)

test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy

up:
	docker compose up -d --build

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

migrate-status:
	goose -dir $(MIGRATIONS) status

migrate-up:
	goose -dir $(MIGRATIONS) up

migrate-down:
	goose -dir $(MIGRATIONS) down

migrate-create:
	$(if $(name),,$(error usage: make migrate-create name=table))
	goose -s -dir $(MIGRATIONS) create $(name) sql

lint:
	golangci-lint run ./...

docker-build:
	docker build --build-arg TEMPLATE=$(TEMPLATE) -t go-starter:$(TEMPLATE) .

.PHONY: check-template run build test vet tidy up db-up db-down migrate-status migrate-up migrate-down migrate-create lint docker-build