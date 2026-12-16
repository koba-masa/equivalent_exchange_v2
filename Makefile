.PHONY: start_server proto_generate migrate_up migrate_down

.DEFAULT_GOAL := start_server

MIGRATE := go run -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
DATABASE_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

start_server:
	go run ./api/cmd/server

proto_generate:
	cd proto && buf generate

migrate_up:
	$(MIGRATE) -path db/migrations -database "$(DATABASE_URL)" up

migrate_down:
	$(MIGRATE) -path db/migrations -database "$(DATABASE_URL)" down 1
