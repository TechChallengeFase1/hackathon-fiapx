# Use -Volumes para apagar também os dados locais
param([switch]$Volumes)
Set-Location (Split-Path $PSScriptRoot)
if ($Volumes) { docker compose down --volumes } else { docker compose down }
exit $LASTEXITCODE
