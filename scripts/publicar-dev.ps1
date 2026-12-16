<#
.SYNOPSIS
  Faz commit e publica no GitHub as mudanças de UMA área na branch de desenvolvimento dela.

.DESCRIPTION
  backend  -> branch dev-backend  (pasta backend\)
  frontend -> branch dev-frontend (apps\passageiro, apps\motorista, apps\admin e packages\ui)

  O script troca para a branch certa (criando-a a partir da main se ainda não existir),
  adiciona só os arquivos da área, faz o commit no padrão Conventional Commits
  (o Husky valida e roda os testes) e envia para o GitHub.

.EXAMPLE
  .\scripts\publicar-dev.ps1 -Area backend -Tipo feat -Mensagem "desconta taxa ao finalizar corrida" -Escopo carteira
  Gera o commit: feat(carteira): desconta taxa ao finalizar corrida

.EXAMPLE
  .\scripts\publicar-dev.ps1 -Area frontend -Tipo fix -Mensagem "corrige cor do botão no modo claro"
  Gera o commit: fix(apps): corrige cor do botão no modo claro

.EXAMPLE
  .\scripts\publicar-dev.ps1 -Area frontend -Tipo feat -Mensagem "tela de aprovação de motoristas" -Escopo admin
#>
param(
    [Parameter(Mandatory)][ValidateSet('backend', 'frontend')][string]$Area,
    [Parameter(Mandatory)][ValidateSet('feat', 'fix', 'docs', 'style', 'refactor', 'test', 'chore', 'perf', 'ci', 'build')][string]$Tipo,
    [Parameter(Mandatory)][ValidateLength(3, 100)][string]$Mensagem,
    [string]$Escopo,
    # Inclui também arquivos fora da pasta da área (README, docker-compose, etc.)
    [switch]$IncluirComuns
)

$ErrorActionPreference = 'Stop'

function Git {
    & git @args
    if ($LASTEXITCODE -ne 0) { throw "Falhou: git $($args -join ' ')" }
}

function Saida([string]$texto, [string]$cor = 'Gray') { Write-Host $texto -ForegroundColor $cor }

Set-Location (git rev-parse --show-toplevel)

$branch = "dev-$Area"
$pastas = if ($Area -eq 'backend') { @('backend') } else { @('apps', 'packages', 'package.json', 'package-lock.json') }
$escopoFinal = if ($Escopo) { $Escopo } elseif ($Area -eq 'backend') { 'backend' } else { 'apps' }
$mensagemCommit = "${Tipo}(${escopoFinal}): $Mensagem"

if (@(git remote) -notcontains 'origin') {
    throw "Repositório sem remote 'origin'. Configure com: git remote add origin https://github.com/123JChaves/viex_app.git"
}

Saida "Atualizando referências do GitHub..."
Git fetch origin --prune

$existeLocal = [bool](git branch --list $branch)
$existeRemota = [bool](git ls-remote --heads origin $branch)
$existeMain = [bool](git ls-remote --heads origin main)

# Troca de branch levando as mudanças não commitadas junto
$atual = git branch --show-current
if ($atual -ne $branch) {
    Saida "Trocando de '$atual' para '$branch'..."
    if ($existeLocal) { Git switch $branch }
    elseif ($existeRemota) { Git switch -c $branch --track "origin/$branch" }
    elseif ($existeMain) { Git switch -c $branch origin/main }
    else { Git switch -c $branch }
}

# Traz o que já está no GitHub antes de commitar (evita push rejeitado)
if ($existeRemota) {
    Saida "Sincronizando com origin/$branch..."
    Git pull --rebase --autostash origin $branch
}

# Adiciona só a área escolhida
if ($IncluirComuns) { Git add -A }
else { foreach ($p in $pastas) { if (Test-Path $p) { Git add -- $p } } }

$preparados = @(git diff --cached --name-only)
if ($preparados.Count -eq 0) {
    Saida "Nada para commitar em: $($pastas -join ', ')." 'Yellow'
    exit 0
}

if (-not $IncluirComuns) {
    $fora = $preparados | Where-Object { $f = $_; -not ($pastas | Where-Object { $f -eq $_ -or $f.StartsWith("$_/") }) }
    if ($fora) {
        Saida "Há arquivos fora de $($pastas -join ', ') já preparados para commit:" 'Red'
        $fora | ForEach-Object { Saida "  $_" 'Red' }
        Saida "Tire com 'git restore --staged <arquivo>' ou rode de novo com -IncluirComuns." 'Red'
        exit 1
    }
}

Saida "`nArquivos no commit:" 'Cyan'
$preparados | ForEach-Object { Saida "  $_" }
Saida "Mensagem: $mensagemCommit`n" 'Cyan'

# O Husky roda aqui: barra segredos, roda testes e valida a mensagem
Git commit -m $mensagemCommit
Git push -u origin $branch

$restante = @(git status --porcelain)
if ($restante.Count -gt 0) {
    Saida "`nAinda há mudanças não commitadas (de outra área ou arquivos comuns):" 'Yellow'
    $restante | ForEach-Object { Saida "  $_" 'Yellow' }
}

$url = (git remote get-url origin) -replace '\.git$', '' -replace '^git@github\.com:', 'https://github.com/'
Saida "`nPublicado em $branch." 'Green'
Saida "Quando estiver pronto para produção: .\scripts\publicar-main.ps1 -Area $Area"
Saida "Comparar com a main: $url/compare/main...$branch"
