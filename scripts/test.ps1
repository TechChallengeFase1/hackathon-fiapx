# Formatação, análise, build e testes em container, com PostgreSQL e Redis do Compose
Set-Location (Split-Path $PSScriptRoot)
docker compose up -d --wait postgres redis
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$PG = docker compose exec -T postgres printenv POSTGRES_PASSWORD
docker run --rm --network fiapx_default -e DB_HOST=postgres -e DB_PASSWORD="$PG" -e REDIS_ADDR=redis:6379 -v "${PWD}:/src" -v fiapx-go-mod:/go/pkg/mod -w /src golang:1.27 sh -c 'test -z "$(gofmt -l .)" || { gofmt -l .; exit 1; }; go vet -tags=integration ./... && go build ./... && go test -race -tags=integration -coverpkg=./... -coverprofile=/tmp/cover.out ./... && go tool cover -func=/tmp/cover.out | tail -1'
exit $LASTEXITCODE
