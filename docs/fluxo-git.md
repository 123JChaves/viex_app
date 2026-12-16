# Fluxo de git do VIEX

## Branches

```mermaid
gitGraph
    commit id: "v0.1.0"
    branch dev-backend
    branch dev-frontend
    checkout dev-backend
    commit id: "feat(corrida)"
    checkout dev-frontend
    commit id: "feat(passageiro)"
    checkout main
    merge dev-backend id: "PR backend" tag: "v0.2.0"
    merge dev-frontend id: "PR frontend"
    checkout dev-backend
    merge main
    checkout dev-frontend
    merge main
```

| Branch | Para quê | Quem escreve nela |
| --- | --- | --- |
| `main` | Produção. Tudo aqui pode ir para o ar. | Só Pull Request, com CI verde |
| `dev-backend` | Desenvolvimento da API (`backend/`) | `scripts/publicar-dev.ps1 -Area backend` |
| `dev-frontend` | Desenvolvimento dos três apps (`apps/`) e do pacote compartilhado (`packages/`) | `scripts/publicar-dev.ps1 -Area frontend` |

Arquivos comuns (README, docker-compose, nginx, CI) vão por qualquer uma das duas, com `-IncluirComuns`.

Depois de cada merge na `main`, o `publicar-main.ps1 -Mesclar` traz a `main` de volta para as duas branches de desenvolvimento, para que elas não se afastem.

## Mensagens de commit (Conventional Commits)

Formato: `tipo(escopo): descrição no presente, em minúsculas`

| Tipo | Quando usar | Efeito na versão |
| --- | --- | --- |
| `feat` | Funcionalidade nova | sobe o número do meio (0.**2**.0) |
| `fix` | Correção de erro | sobe o último número (0.2.**1**) |
| `docs` | Só documentação | nenhum |
| `style` | Formatação, sem mudar comportamento | nenhum |
| `refactor` | Reorganização de código, sem mudar comportamento | nenhum |
| `test` | Testes | nenhum |
| `perf` | Desempenho | último número |
| `build` / `ci` | Dependências, Docker, pipeline | nenhum |
| `chore` | Tarefas gerais | nenhum |

Mudança que quebra compatibilidade (por exemplo, rota da API que muda de formato): `feat(api)!: ...`. Isso sobe o primeiro número da versão.

Escopos sugeridos: `carteira`, `pontuacao`, `corrida`, `despacho`, `tarifa`, `api`, `passageiro`, `motorista`, `admin`, `ui`, `tema`, `infra`.

Exemplos:
- `feat(carteira): desconta taxa ao finalizar corrida`
- `fix(motorista): corrige saldo negativo no extrato`
- `ci: valida nginx no pipeline`

O hook `commit-msg` do Husky recusa mensagens fora desse padrão.

## Versões

Versão semântica com tag na `main`: `v0.1.0`, `v0.2.0`... Até o lançamento, fique em `0.x`. O lançamento em Campo Mourão é a `v1.0.0`.

## Configuração no GitHub (uma vez, em Settings)

1. **Branches > Add branch ruleset** para `main`:
   - Exigir Pull Request antes de mesclar.
   - Exigir que os checks do CI passem (Backend, os três Apps e Docker).
   - Bloquear force push e exclusão da branch.
2. Faça o mesmo para `dev-backend` e `dev-frontend`, mas só bloqueando force push e exclusão (sem exigir PR, para o fluxo do dia a dia ser rápido).
3. **Environments > New environment > `producao`**: adicione você como revisor obrigatório. É o que segura o deploy até a sua aprovação.
4. **Secrets and variables > Actions**: `DEPLOY_HOST`, `DEPLOY_USER` e `DEPLOY_SSH_KEY`, quando houver servidor.

## Primeiro envio para o GitHub

```powershell
git add -A
git commit -m "chore: estrutura inicial do VIEX"
git branch -M main
git remote add origin https://github.com/123JChaves/viex_app.git
git push -u origin main
git switch -c dev-backend;  git push -u origin dev-backend
git switch -c dev-frontend; git push -u origin dev-frontend
git switch dev-backend
```

## Ferramentas

- Git for Windows (traz o Git Bash, que o Husky usa para rodar os hooks).
- GitHub CLI para o `publicar-main.ps1`: `winget install GitHub.cli` e depois `gh auth login`.
- Se o PowerShell recusar rodar scripts: `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned`.
