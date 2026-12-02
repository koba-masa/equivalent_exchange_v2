.PHONY: start_server

.DEFAULT_GOAL := start_server

start_server:
	cd api && go run ./cmd/server
