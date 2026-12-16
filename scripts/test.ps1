# Formatação, análise, build e testes dentro de um container, sem Go instalado
Set-Location (Split-Path $PSScriptRoot)
docker run --rm -v "${PWD}:/src" -w /src golang:1.27 sh -c 'test -z "$(gofmt -l .)" || { gofmt -l .; exit 1; }; go vet ./... && go build ./... && go test -race -cover ./...'
exit $LASTEXITCODE
