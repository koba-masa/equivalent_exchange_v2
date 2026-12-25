.PHONY: start_server proto proto_generate proto_lint proto_fmt dev_certs

.DEFAULT_GOAL := start_server

start_server: dev_certs
	go run ./api/cmd/server

dev_certs:
	@if [ -f tmp/certs/development.crt ] && [ -f tmp/certs/development.key ]; then \
		exit 0; \
	fi; \
	mkdir -p tmp/certs; \
	rm -f tmp/certs/development.crt tmp/certs/development.key; \
	tmpdir=$$(mktemp -d); \
	trap 'rm -rf "$$tmpdir"' EXIT; \
	openssl req -x509 -newkey rsa:2048 -sha256 -nodes -days 365 \
		-keyout "$$tmpdir/development.key" \
		-out "$$tmpdir/development.crt" \
		-subj "/CN=localhost" \
		-addext "subjectAltName=DNS:localhost,IP:127.0.0.1"; \
	mv "$$tmpdir/development.crt" tmp/certs/development.crt; \
	mv "$$tmpdir/development.key" tmp/certs/development.key

proto: proto_generate proto_lint proto_fmt

proto_generate:
	cd proto && buf generate

proto_lint:
	cd proto && buf lint

proto_fmt:
	cd proto && buf format -w
