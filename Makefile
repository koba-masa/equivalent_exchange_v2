.PHONY: start_server proto proto_generate proto_lint proto_fmt db_up db_down db_psql

.DEFAULT_GOAL := start_server

start_server:
	go run ./api/cmd/server

proto: proto_generate proto_lint proto_fmt

proto_generate:
	cd proto && buf generate

proto_lint:
	cd proto && buf lint

proto_fmt:
	cd proto && buf format -w

db_up:
	docker compose up -d --wait postgres

db_down:
	docker compose down

db_psql:
	docker compose exec postgres psql -U $$POSTGRES_USER -d $$POSTGRES_DB
