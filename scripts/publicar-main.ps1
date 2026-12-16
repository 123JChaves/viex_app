<#
.SYNOPSIS
  Leva uma branch de desenvolvimento para a main por Pull Request (nunca por push direto).

.DESCRIPTION
  1. Confere que não há mudanças pendentes e roda os testes da área.
  2. Abre (ou reaproveita) o Pull Request dev-backend/dev-frontend -> main.
  3. Com -Mesclar: espera o CI passar, mescla o PR e alinha as duas branches dev com a main.
  4. Com -Versao: cria a tag de versão (ex.: v0.2.0) na main, o que marca um release.

  Precisa do GitHub CLI autenticado (winget install GitHub.cli; gh auth login).
  Sem ele, o script mostra o link para abrir o PR pelo navegador.

.EXAMPLE
  .\scripts\publicar-main.ps1 -Area backend
  Só abre o PR para revisão.

.EXAMPLE
  .\scripts\publicar-main.ps1 -Area ambos -Mesclar -Versao v0.2.0
  Abre os dois PRs, mescla quando o CI passar e marca a versão v0.2.0.
#>
param(
    [Parameter(Mandatory)][ValidateSet('backend', 'frontend', 'ambos')][string]$Area,
    [switch]$Mesclar,
    [ValidatePattern('^v\d+\.\d+\.\d+$')][string]$Versao
)

$ErrorActionPreference = 'Stop'

function Git {
    & git @args
    if ($LASTEXITCODE -ne 0) { throw "Falhou: git $($args -join ' ')" }
}
function Gh {
    & gh @args
    if ($LASTEXITCODE -ne 0) { throw "Falhou: gh $($args -join ' ')" }
}
function Saida([string]$texto, [string]$cor = 'Gray') { Write-Host $texto -ForegroundColor $cor }

Set-Location (git rev-parse --show-toplevel)
$inicio = git branch --show-current

if (git status --porcelain) {
    throw "Há mudanças não commitadas. Publique antes com .\scripts\publicar-dev.ps1 ou guarde com 'git stash'."
}
if ($Versao -and -not $Mesclar) { throw "-Versao só pode ser usada junto com -Mesclar." }

$areas = if ($Area -eq 'ambos') { @('backend', 'frontend') } else { @($Area) }
$temGh = [bool](Get-Command gh -ErrorAction SilentlyContinue)
if ($temGh) { & gh auth status *> $null; $temGh = ($LASTEXITCODE -eq 0) }
if ($Mesclar -and -not $temGh) { throw "-Mesclar precisa do GitHub CLI autenticado: winget install GitHub.cli; gh auth login" }

Git fetch origin --prune
if (-not (git ls-remote --heads origin main)) {
    throw "A branch main ainda não existe no GitHub. Crie com o primeiro commit: git push -u origin main"
}

$url = (git remote get-url origin) -replace '\.git$', '' -replace '^git@github\.com:', 'https://github.com/'
$publicadas = @()

foreach ($a in $areas) {
    $branch = "dev-$a"
    if (-not (git ls-remote --heads origin $branch)) { Saida "origin/$branch não existe; pulando." 'Yellow'; continue }

    $novos = [int](git rev-list --count "origin/main..origin/$branch")
    if ($novos -eq 0) { Saida "$branch não tem nada novo em relação à main." 'Yellow'; continue }

    Saida "`n== ${branch}: $novos commit(s) para a main ==" 'Cyan'
    git log --oneline "origin/main..origin/$branch" | ForEach-Object { Saida "  $_" }

    # Testes locais da área, rodando sobre o que está no GitHub
    Git switch --detach "origin/$branch"
    try {
        if ($a -eq 'backend') {
            Push-Location backend; try { & go test ./...; if ($LASTEXITCODE -ne 0) { throw "Testes do backend falharam." } } finally { Pop-Location }
        } elseif (Test-Path node_modules) {
            foreach ($app in @('passageiro', 'motorista', 'admin')) {
                Push-Location "apps/$app"; try { & npx tsc --noEmit; if ($LASTEXITCODE -ne 0) { throw "Checagem de tipos do app $app falhou." } } finally { Pop-Location }
            }
        } else { Saida "node_modules não existe na raiz: checagem de tipos fica para o CI." 'Yellow' }
    } finally { Git switch $inicio }

    if (-not $temGh) {
        Saida "Abra o PR no navegador: $url/compare/main...$branch" 'Yellow'
        continue
    }

    $pr = gh pr list --head $branch --base main --state open --json number --jq '.[0].number'
    if (-not $pr) {
        $titulo = if ($a -eq 'backend') { 'release(backend): leva dev-backend para main' } else { 'release(apps): leva dev-frontend para main' }
        $corpo = "Commits:`n`n" + ((git log --format='- %s' "origin/main..origin/$branch") -join "`n")
        Gh pr create --base main --head $branch --title $titulo --body $corpo
        $pr = gh pr list --head $branch --base main --state open --json number --jq '.[0].number'
    } else {
        Saida "PR #$pr já estava aberto." 'Gray'
    }
    Saida "PR: $url/pull/$pr" 'Green'

    if ($Mesclar) {
        Saida "Aguardando o CI do PR #$pr..."
        & gh pr checks $pr --watch --fail-fast
        if ($LASTEXITCODE -ne 0) { throw "O CI do PR #$pr falhou. Corrija na $branch e rode de novo." }
        # Merge commit (não squash): preserva os commits convencionais no histórico da main
        Gh pr merge $pr --merge
        $publicadas += $branch
    }
}

if ($Mesclar -and $publicadas.Count -gt 0) {
    Git fetch origin
    # Mantém as duas branches de desenvolvimento alinhadas com a main
    foreach ($b in @('dev-backend', 'dev-frontend')) {
        if (-not (git ls-remote --heads origin $b)) { continue }
        Saida "Alinhando $b com a main..."
        if (git branch --list $b) { Git switch $b } else { Git switch -c $b --track "origin/$b" }
        Git pull --ff-only origin $b
        Git merge --no-edit origin/main
        Git push origin $b
    }
    Git switch $inicio

    if ($Versao) {
        if (git ls-remote --tags origin $Versao) { throw "A tag $Versao já existe." }
        Git tag -a $Versao origin/main -m "release: $Versao"
        Git push origin $Versao
        Saida "Versão $Versao marcada na main." 'Green'
    }
}

Saida "`nConcluído." 'Green'
