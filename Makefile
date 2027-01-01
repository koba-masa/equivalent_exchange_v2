.PHONY: start_server proto proto_generate proto_lint proto_fmt dev_certs lint fmt sqlc_generate

.DEFAULT_GOAL := start_server

start_server: dev_certs
	go run ./api/cmd/main.go server

dev_certs:
	./scripts/dev_certs.sh

proto: proto_generate proto_lint proto_fmt

proto_generate:
	cd proto && buf generate

proto_lint:
	cd proto && buf lint

proto_fmt:
	cd proto && buf format -w

sqlc_generate:
	sqlc generate

.PHONY: migrate_up
migrate_up:
	go run ./api/cmd/main.go migrate up

.PHONY: migrate_down
migrate_down:
	go run ./api/cmd/main.go migrate down $(or $(n),1)

.PHONY: migrate_new
migrate_new:
	@test -n "$(name)" || { echo "name を指定してください。例: make migrate_new name=xxx"; exit 1; }
	go run ./api/cmd/main.go migrate create "$(name)"

lint:
	golangci-lint run ./api/...

fmt:
	golangci-lint fmt ./api/...
