# Gera certificados de DESENVOLVIMENTO para o Nginx em nginx\certs (Windows).
# Precisa do mkcert: winget install FiloSottile.mkcert  (ou choco install mkcert)
$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")
New-Item -ItemType Directory -Force -Path "nginx\certs" | Out-Null

if (-not (Get-Command mkcert -ErrorAction SilentlyContinue)) {
    Write-Error "mkcert não encontrado. Instale com: winget install FiloSottile.mkcert"
}

# IP da rede local, para testar no celular
$ip = (Get-NetIPAddress -AddressFamily IPv4 |
       Where-Object { $_.IPAddress -notlike "127.*" -and $_.IPAddress -notlike "169.254.*" } |
       Select-Object -First 1).IPAddress

$nomes = @("localhost", "127.0.0.1", "::1")
if ($ip) { $nomes += $ip }

mkcert -install
mkcert -cert-file "nginx\certs\fullchain.pem" -key-file "nginx\certs\privkey.pem" @nomes
Write-Host "Certificados criados em nginx\certs (não versionar)."
