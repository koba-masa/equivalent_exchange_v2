.PHONY: start_server proto proto_generate proto_lint proto_fmt dev_certs lint fmt

.DEFAULT_GOAL := start_server

start_server: dev_certs
	go run ./api/cmd/server

dev_certs:
	./scripts/dev_certs.sh

proto: proto_generate proto_lint proto_fmt

proto_generate:
	cd proto && buf generate

proto_lint:
	cd proto && buf lint

proto_fmt:
	cd proto && buf format -w

lint:
	golangci-lint run ./api/...

fmt:
	golangci-lint fmt ./api/...
