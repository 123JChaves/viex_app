#!/usr/bin/env bash
# Gera certificados de DESENVOLVIMENTO para o Nginx em nginx/certs.
# Usa mkcert se estiver instalado; senão, cria um autoassinado com OpenSSL.
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p nginx/certs

IP_LOCAL="$(hostname -I 2>/dev/null | awk '{print $1}' || true)"
NOMES=(localhost 127.0.0.1 ::1)
[ -n "$IP_LOCAL" ] && NOMES+=("$IP_LOCAL")

if command -v mkcert >/dev/null 2>&1; then
  mkcert -install
  mkcert -cert-file nginx/certs/fullchain.pem -key-file nginx/certs/privkey.pem "${NOMES[@]}"
else
  echo "mkcert não encontrado: gerando certificado autoassinado com OpenSSL."
  SAN="DNS:localhost,IP:127.0.0.1"
  [ -n "$IP_LOCAL" ] && SAN="$SAN,IP:$IP_LOCAL"
  openssl req -x509 -newkey rsa:2048 -nodes -days 825 -subj "/CN=localhost" \
    -addext "subjectAltName=$SAN" \
    -keyout nginx/certs/privkey.pem -out nginx/certs/fullchain.pem
fi
chmod 600 nginx/certs/privkey.pem
echo "Certificados criados em nginx/certs (não versionar)."
