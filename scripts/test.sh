#!/usr/bin/env sh
# Formatação, análise, build e testes em container, com PostgreSQL e Redis do Compose
set -e
cd "$(dirname "$0")/.."
docker compose up -d --wait postgres redis
PG="$(docker compose exec -T postgres printenv POSTGRES_PASSWORD)"
MSYS_NO_PATHCONV=1 docker run --rm --network fiapx_default -e DB_HOST=postgres -e DB_PASSWORD="$PG" -e REDIS_ADDR=redis:6379 -v "$(pwd):/src" -v fiapx-go-mod:/go/pkg/mod -w /src golang:1.27 sh -c 'test -z "$(gofmt -l .)" || { gofmt -l .; exit 1; }; go vet -tags=integration ./... && go build ./... && go test -race -tags=integration -coverpkg=./... -coverprofile=/tmp/cover.out ./... && go tool cover -func=/tmp/cover.out | tail -1'
