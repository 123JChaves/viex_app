#!/usr/bin/env bash
# Deploy da API no servidor: baixa a imagem da versão pedida, sobe e confere
# a saúde. Se falhar, volta para a versão anterior.
# Uso: ./scripts/deploy.sh <sha-do-commit>
set -euo pipefail

VERSAO="${1:?informe o SHA do commit}"
DONO="${GHCR_DONO:-123jchaves}"
IMG="ghcr.io/${DONO}/viex-api"
ARQ_VERSAO=".versao-atual"

anterior="$(cat "$ARQ_VERSAO" 2>/dev/null || echo latest)"
echo "Versão atual: $anterior. Nova versão: $VERSAO"

docker pull "$IMG:$VERSAO"
API_IMAGE="$IMG:$VERSAO" docker compose up -d --no-build api nginx

for i in $(seq 1 20); do
  if curl -fsS http://localhost/health >/dev/null; then
    echo "$VERSAO" > "$ARQ_VERSAO"
    echo "Deploy concluído: $VERSAO"
    exit 0
  fi
  sleep 3
done

echo "API não respondeu. Voltando para $anterior."
./scripts/rollback.sh "$anterior"
exit 1
