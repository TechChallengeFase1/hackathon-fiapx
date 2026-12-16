#!/usr/bin/env sh
# Use --volumes para apagar também os dados locais
set -e
cd "$(dirname "$0")/.."
docker compose down "$@"
