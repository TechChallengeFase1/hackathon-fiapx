Set-Location (Split-Path $PSScriptRoot)
docker compose up -d --build --wait
if ($LASTEXITCODE -eq 0) { docker compose ps }
exit $LASTEXITCODE
