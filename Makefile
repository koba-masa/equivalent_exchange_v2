.PHONY: start_server proto proto_generate proto_lint proto_fmt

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
