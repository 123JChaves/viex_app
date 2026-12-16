# Certificados do Nginx

Esta pasta guarda `fullchain.pem` e `privkey.pem`. Eles **não vão para o git** (estão no `.gitignore` e o hook de pre-commit barra arquivos `.pem` e `.key`).

## Desenvolvimento

Recomendado: [mkcert](https://github.com/FiloSottile/mkcert), que cria um certificado em que o navegador confia.

- Windows (PowerShell, na raiz do projeto): `.\scripts\gerar-certs.ps1`
- Linux/Mac: `./scripts/gerar-certs.sh`

Sem mkcert, o script `.sh` cria um certificado autoassinado com OpenSSL (o navegador mostra um aviso).

## Produção

Use Let's Encrypt (por exemplo com certbot) e copie/monte os arquivos com os mesmos nomes: `fullchain.pem` e `privkey.pem`. Depois ative o redirecionamento de HTTP para HTTPS no fim de `nginx/nginx.conf`.
