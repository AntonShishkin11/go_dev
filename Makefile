.PHONY: build test proto migrate-up migrate-down compose-up compose-down logs

-include .env
export

GO ?= go
GOOSE ?= goose
PROTOC ?= protoc
DATABASE_URL ?= postgres://postgres:postgres@localhost:55432/cashapp?sslmode=disable
PROTO := proto/ledger/v1/ledger.proto
GATEWAY_PROTO_PACKAGE := github.com/AntonShishkin11/go_dev/gateway/ledger/v1

build:
	mkdir -p bin
	cd ledger && $(GO) build -o ../bin/ledger .
	cd gateway && $(GO) build -o ../bin/gateway .

test:
	cd ledger && $(GO) test ./...
	cd gateway && $(GO) test ./...

proto:
	$(PROTOC) -I ./proto --go_out=./ledger --go_opt=paths=source_relative --go-grpc_out=./ledger --go-grpc_opt=paths=source_relative $(PROTO)
	$(PROTOC) -I ./proto --go_out=./gateway --go_opt=paths=source_relative --go_opt=Mledger/v1/ledger.proto=$(GATEWAY_PROTO_PACKAGE) --go-grpc_out=./gateway --go-grpc_opt=paths=source_relative --go-grpc_opt=Mledger/v1/ledger.proto=$(GATEWAY_PROTO_PACKAGE) $(PROTO)

migrate-up:
	docker compose up -d --wait db
	$(GOOSE) -dir ledger/migrations postgres "$(DATABASE_URL)" up

migrate-down:
	docker compose up -d --wait db
	$(GOOSE) -dir ledger/migrations postgres "$(DATABASE_URL)" down

compose-up: migrate-up
	docker compose up -d --build --wait

compose-down:
	docker compose down

logs:
	docker compose logs -f gateway ledger db
