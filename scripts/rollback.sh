#!/usr/bin/env bash
# Volta a API para uma versão anterior.
# Uso: ./scripts/rollback.sh <sha-ou-tag>
set -euo pipefail

VERSAO="${1:?informe a versão (SHA ou latest)}"
DONO="${GHCR_DONO:-123jchaves}"
IMG="ghcr.io/${DONO}/viex-api"

API_IMAGE="$IMG:$VERSAO" docker compose up -d --no-build api nginx
echo "$VERSAO" > .versao-atual
echo "Rollback concluído: $VERSAO"
