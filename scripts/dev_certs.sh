#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

cert_file="tmp/certs/development.crt"
key_file="tmp/certs/development.key"

if [ -f "$cert_file" ] && [ -f "$key_file" ]; then
	exit 0
fi

mkdir -p tmp/certs
rm -f "$cert_file" "$key_file"

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

openssl req -x509 -newkey rsa:2048 -sha256 -nodes -days 365 \
	-keyout "$tmpdir/development.key" \
	-out "$tmpdir/development.crt" \
	-subj "/CN=localhost" \
	-addext "subjectAltName=DNS:localhost,IP:127.0.0.1"

chmod 600 "$tmpdir/development.key"
mv "$tmpdir/development.crt" "$cert_file"
mv "$tmpdir/development.key" "$key_file"
