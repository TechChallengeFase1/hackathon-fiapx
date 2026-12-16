#!/usr/bin/env sh
# Formatação, análise, build e testes dentro de um container, sem Go instalado
set -e
cd "$(dirname "$0")/.."
MSYS_NO_PATHCONV=1 docker run --rm -v "$(pwd):/src" -w /src golang:1.27 sh -c 'test -z "$(gofmt -l .)" || { gofmt -l .; exit 1; }; go vet ./... && go build ./... && go test -race -cover ./...'
