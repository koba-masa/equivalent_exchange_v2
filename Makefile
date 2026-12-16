.PHONY: start_server proto_generate

.DEFAULT_GOAL := start_server

start_server:
	go run ./api/cmd/server

proto_generate:
	cd proto && buf generate
