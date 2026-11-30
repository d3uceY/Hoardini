DATABASE_URL ?= postgres://hoardini:hoardini_dev@localhost:5433/hoardini?sslmode=disable
GOOSE ?= goose
SQLC ?= sqlc

.PHONY: dev build test test-race test-integration vet fmt sqlc migrate-up migrate-down migrate-status migrate-create docker-build tools

dev:
	go run ./cmd/api

build:
	go build -trimpath -ldflags="-s -w" -o bin/api ./cmd/api

test:
	go test ./...

test-race:
	go test -race ./...

test-integration:
	TEST_DATABASE_URL="$(DATABASE_URL)" go test ./tests/integration -count=1 -v

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal tests

sqlc:
	$(SQLC) generate

migrate-up:
	$(GOOSE) -dir db/migrations postgres "$(DATABASE_URL)" up

migrate-down:
	$(GOOSE) -dir db/migrations postgres "$(DATABASE_URL)" down

migrate-status:
	$(GOOSE) -dir db/migrations postgres "$(DATABASE_URL)" status

migrate-create:
	$(GOOSE) -dir db/migrations create $(name) sql

docker-build:
	docker build -t hoardini-api:local .

tools:
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
	go install github.com/pressly/goose/v3/cmd/goose@latest
