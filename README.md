# VIEX

App de transporte de passageiros com três categorias (Comum, Executivo e Premium). Cidade piloto: Campo Mourão (PR).

Escopo, arquitetura e stack: documento "VIEX: escopo, arquitetura e stack". Organização do código (camadas e regras de dependência): [docs/arquitetura.md](docs/arquitetura.md).

## Visão geral

```mermaid
flowchart LR
    subgraph Celular
        P["App do passageiro"]
        M["App do motorista"]
        A["App do admin"]
    end
    W["Painel web do admin<br/>(computador)"]
    N["Nginx<br/>HTTPS e limites"]
    API["API em Go"]
    DB[("PostgreSQL")]
    GW["Gateway de pagamento<br/>(simulado por enquanto)"]
    PIX["Pix BR Code"]

    P --> N
    M --> N
    A --> N
    W --> N
    N --> API
    API --> DB
    API --> GW
    API --> PIX
```

No desenvolvimento não há Nginx: a API roda no Docker (`npm run api`) e o celular chega nela por um túnel (`npm run tunel`).

## Estrutura

| Pasta | O que tem |
| --- | --- |
| `backend/` | API em Go em camadas: `internal/dominio` (regras), `internal/aplicacao` (casos de uso e portas), `internal/adaptadores` (HTTP, memória, Pix, gateway), `cmd/api` (montagem) |
| `apps/passageiro/` | App do passageiro (React Native, Expo Router) |
| `apps/motorista/` | App do motorista |
| `apps/admin/` | App da administração no celular: visão geral, aprovação de motoristas, corridas |
| `apps/admin-web/` | Painel web do admin para o computador (Vite + React): visão geral, motoristas e corridas |
| `packages/dominio/` | Pacote `@viex/dominio`: tipos, regras e textos do negócio, sem React nem rede |
| `packages/api/` | Pacote `@viex/api`: chamadas à API e ganchos `useConsulta`/`useAcao`, sem React Native |
| `packages/casos-admin/` | Pacote `@viex/casos-admin`: casos de uso da administração, usados pelo app do admin e pelo painel web |
| `packages/ui/` | Pacote `@viex/ui` usado pelos três apps Expo: tema, fontes, componentes e gráfico (só apresentação) |
| `public/` | Logo e símbolo do VIEX, versões para fundo claro e escuro |
| `docs/prototipo/` | Imagens do protótipo navegável, modo claro e modo escuro |
| `.github/workflows/` | Pipeline de CI/CD (GitHub Actions) |
| `.husky/` | Hooks de git: barra segredos, roda testes e valida a mensagem de commit |
| `nginx/` | Proxy reverso na frente da API |
| `scripts/` | Deploy, rollback e validação de commit |

## Identidade visual

Segue o site viexapp.com.br.

- Azul-marinho `#001B38`, `#06264A`, `#0C3260`, `#00122A`
- Dourado `#A18A54`, `#C9AD6E`, `#E6D3A3`, `#F5EFE1`
- Creme `#F8F5EE`, texto `#0B1F38`, texto suave `#5D6B7D`, borda `#EBE6DA`
- Fontes: Sora (títulos) e Inter (texto)
- Passageiro e admin seguem o modo claro ou escuro do celular (`packages/ui/src/tema.ts`). Mudou ali, muda nos apps.
- O app do motorista tem a tela **Configurações** (pelo menu), com quatro temas: **Claro** (branco e caixas gelo, padrão), **Escuro**, **Escuro azul** e **Mapa** (paleta clássica do mapa do Google). A escolha fica salva no celular. Cada tema está num bloco do `tema.ts` (`gelo`, `noite`, `abismo`, `mapa`); o estilo do mapa de cada um fica em `packages/ui/src/MapaCorrida.tsx`, e os círculos do sino e do carrinho em `apps/motorista/src/componentes/IconePendencias.tsx`.
- A abertura animada segue o tema escolhido. A tela de abertura do sistema, que aparece antes do app carregar, continua branca.

## Regras de negócio já implementadas

**Carteira de créditos do motorista** (`backend/internal/dominio/carteira`)
- O motorista recarrega créditos. A cada corrida finalizada, a taxa do VIEX é descontada do saldo.
- Sem saldo para a taxa, o motorista não recebe **nenhuma** corrida, qualquer que seja a forma de pagamento.
- Corrida faturada (paga por empresa) ou paga com saldo VIEX entra como crédito ao motorista, já descontada a taxa.
- Taxa provisória: 15% (`TaxaBP` em `backend/internal/aplicacao/regras.go`, ou `VIEX_TAXA_BP` no .env). Valor a definir.

**Formas de pagamento** (`backend/internal/dominio/pagamento`, `backend/internal/aplicacao/corridas.go`, `backend/internal/adaptadores/pix`)
- O passageiro escolhe ao pedir: Pix ao motorista (padrão), dinheiro, cartão de débito ou crédito na maquininha do motorista (sem cartão cadastrado), saldo VIEX ou faturada.
- **Pix ao motorista**: ao finalizar, o motorista tem a opção "Receber por QR code" (não aparece sozinho). O QR (BR Code estático) cai direto na chave Pix dele. O valor padrão é o valor final da corrida; ele pode editar e gerar outro QR. A opção vale para qualquer corrida paga na hora (Pix, dinheiro ou maquininha), caso o passageiro mude de ideia. O passageiro também tem o botão "Pagar por QR code". A taxa do VIEX continua calculada sobre o valor oficial.
- Pix estático não tem confirmação automática: quem confirma é o banco do motorista. Com o gateway escolhido, dá para trocar por Pix dinâmico com confirmação.
- **Saldo VIEX**: o passageiro cadastra um cartão e recarrega saldo. Entra no saldo o valor menos o custo do cartão (provisório: 3,99% + R$ 0,39). Ao pedir a corrida, o preço fica reservado; se cancelar, volta ao saldo.
- O VIEX nunca recebe o número do cartão: guarda só o token do gateway, a bandeira e os 4 últimos dígitos. Até escolher o gateway, a cobrança é simulada (`gateway.Simulado`: tokens `tok_teste…`).

**Pontuação de aceitação** (`backend/internal/dominio/pontuacao`)
- Vai de 0 a 100 e começa em 100.
- Corrida aceita: +2. Corrida rejeitada: −2. Corrida cancelada depois de aceita: −10.
- Abaixo de 70 pontos o motorista fica offline e não consegue voltar.

**Metas de bonificação**: avaliação média (0 a 5,0), número de corridas faturadas e pontuação de aceitação, em `GET /v1/motoristas/{id}/metas`.

**Aprovação de motoristas**: todo cadastro novo começa pendente e só fica online depois que o admin aprova. Suspender tira o motorista do ar.

**Despacho**: oferece a corrida ao motorista online mais próximo da categoria pedida, pulando quem está bloqueado, ocupado, sem saldo ou já recusou. O motorista tem 20 segundos para responder (`PrazoOferta` em `regras.go`); sem resposta, a chamada passa para o próximo, sem tirar pontos. Hoje fica em memória; depois vira Redis GEO.

**Chamadas pendentes**: a chamada que o motorista recusou ou deixou passar, e que continua sem motorista, fica 5 minutos nas pendências dele (`ValidadePendencia`). No app, o ícone de carrinho ao lado do sino mostra quantas são e abre a lista, onde ele pode assumir a chamada se ainda estiver livre e ele estiver online, livre e com créditos.

**Corrida aberta pelo motorista** (maçaneta/taxímetro): com o passageiro já no carro, o motorista toca em "Abrir Corrida" no mapa, confirma a origem (vem do GPS, pode editar), digita o destino e até 3 paradas e escolhe a forma de pagamento (paga na hora: Pix, dinheiro, débito ou crédito). A corrida já começa em andamento; o preço segue a tabela da categoria do motorista.

**Tarifas**: bandeirada + km + minuto, com tarifa mínima. Os valores em `backend/internal/dominio/tarifa` são provisórios.

## Primeira vez

1. Variáveis de ambiente (o `.env` real nunca vai para o git):
   - Na raiz: `copy .env.example .env` (Linux/Mac: `cp`). Um arquivo só para a API, os apps, o painel e o túnel.
   - Preencha pelo menos `POSTGRES_PASSWORD` e `JWT_SECRET`.
2. Certificados do Nginx (HTTPS local, fora do git): instale o mkcert (`winget install FiloSottile.mkcert`) e rode `.\scripts\gerar-certs.ps1`. Detalhes em `nginx/certs/LEIA-ME.md`.
3. Hooks de git e dependências dos apps: na raiz, rode `npm install`. Isso instala os três apps de uma vez (npm workspaces) e ativa o Husky.
   - **pre-commit**: bloqueia `.env`, chaves e certificados; roda `gofmt`, `go vet` e `go test` se o backend mudou; roda a checagem de tipos dos apps que mudaram (dos três, se mudou o `@viex/ui`).
   - **commit-msg**: exige o padrão `tipo(escopo): descrição`, por exemplo `feat(carteira): desconta taxa ao finalizar corrida`.

## Como rodar

### Backend

No Docker (recomendado, não precisa de Go no Windows):

```bash
npm run banco            # uma vez: cria o .env com as senhas e sobe o Postgres
npm run api              # sobe a API em http://localhost:8000 (com o Postgres)
npm run api:logs         # acompanha o log
npm run api:reiniciar    # depois de mudar um arquivo .go
npm run api:parar
```

O código de `backend/` entra no container por volume, e os módulos e o cache do Go ficam nos volumes `go_modulos` e `go_cache`. A porta no Windows é a do `PORT` do `.env` (8000 se estiver vazio).

Sem Docker (precisa do Go 1.24 ou mais novo): `npm run backend` (é o `go run ./cmd/api`). Nesse caso, para o túnel, ponha `TUNEL_ALVO=host.docker.internal:8000` no `.env`.

A API sobe em http://localhost:8000 e cria três motoristas de demonstração aprovados e online no centro de Campo Mourão, um por categoria, com R$ 100 de créditos, mais dois cadastros aguardando aprovação. Para desligar, use `VIEX_DEMO=0`.

Sem banco configurado, os dados ficam em memória e somem quando a API reinicia.

### Banco de dados (PostgreSQL)

Precisa do Docker Desktop aberto. Uma vez:

```bash
npm run banco
```

Isso cria o `.env` (se não existir), gera uma senha aleatória, preenche `POSTGRES_PASSWORD` e `DATABASE_URL` e sobe o PostgreSQL e o Adminer. Depois é só rodar a API normalmente: ela conecta no banco e cria as tabelas sozinha (migrações em `backend/internal/adaptadores/postgres/migracoes`).

- Ver os dados no navegador (Adminer): http://localhost:8090. Sistema PostgreSQL, servidor `postgres`, usuário `viex`, senha do `POSTGRES_PASSWORD` no `.env`, base `viex`.
- Ver os dados no DBeaver: host `127.0.0.1`, porta **5440** (só do VIEX, para não confundir com outro PostgreSQL na 5432), banco do `POSTGRES_DB`, usuário do `POSTGRES_USER`, senha do `POSTGRES_PASSWORD`.
- Parar o banco (os dados ficam): `npm run banco:parar`
- Apagar o banco e começar do zero: `npm run banco:apagar`
- Os motoristas de demonstração são criados uma vez só; nas próximas vezes a API reaproveita os mesmos.

Com Docker completo (API atrás do Nginx, mais Postgres, Redis e NATS): `docker compose up --build`. A API fica em http://localhost/health.

O Redis do VIEX fica na porta **6380** do Windows (`REDIS_URL=redis://localhost:6380/0`), para não disputar a 6379 com o Redis de outro projeto. Ele recebe os eventos de pagamento (canal `viex:eventos:pagamentos`); sem `REDIS_URL`, os eventos só vão para o log.

### Apps (precisa do Node 22 ou mais novo)

Na raiz, uma vez: `npm install`. Depois, um terminal por app:

```bash
npm run passageiro
npm run motorista
npm run admin
```

- Cada app sobe o Metro numa porta própria: motorista 8082, passageiro 8083, admin 8084. A 8081 (padrão do Expo) fica livre para outros projetos, como o frontend do app-moove. Para trocar, `VIEX_METRO_PORT` no `.env`.
- No navegador: tecla `w` em cada um.
- No celular com Expo Go: leia o QR code. Antes, aponte os apps para o computador no `.env` da raiz (`EXPO_PUBLIC_API_URL=http://SEU_IP:8000`, ou o endereço do túnel), porque `localhost` no celular é o próprio celular.

### Login

Passageiro e motorista entram com telefone e senha, e criam a conta no próprio app. O motorista novo fica "em análise" até o admin aprovar. O login fica salvo no celular (no lugar seguro do aparelho) por 30 dias.

O admin não tem cadastro no app. O primeiro admin pode ser criado de dois jeitos:

- Pelo EchoAPI (ou Postman), no próprio computador: `POST http://localhost:8000/v1/acesso/admin` com `{"nome": "...", "telefone": "44999998888", "senha": "..."}`. Só funciona enquanto não existir nenhum admin e só para pedidos feitos do próprio computador (pelo túnel, pelo Nginx ou de outro aparelho a resposta é 403).
- Ou pelo `.env`, com `ADMIN_TELEFONE` e `ADMIN_SENHA` (a API cria a conta ao subir, ou troca a senha se ela já existir).

Depois do primeiro, novos admins são criados na mesma rota, mas com o token de um admin (`Authorization: Bearer <token>`). O login do admin vale 12 horas.

Logins de teste (só com `VIEX_DEMO=1`, senha `viex1234`):

| Quem | Telefone |
| --- | --- |
| Passageiro | 44900000010 |
| Motorista Comum | 44900000001 |
| Motorista Executivo | 44900000002 |
| Motorista Premium | 44900000003 |

Em produção, use `VIEX_DEMO=0`.

### Variáveis de ambiente

Um `.env` só, na raiz (`copy .env.example .env`), vale para tudo: a API (`go run` lê `../.env`), o Docker, os apps Expo, o painel web e o túnel. Variáveis já definidas no sistema têm prioridade. O `.env` nunca vai para o git.

### Celular com túnel

O túnel da API roda no Docker com o túnel rápido do Cloudflare (`cloudflare/cloudflared`): não precisa de conta, de token nem de instalar nada no Windows. Ele não usa o ngrok, então não disputa o domínio do app-moove e os dois funcionam ao mesmo tempo.

1. Suba a API: `npm run api`.
2. Ligue o túnel: `npm run tunel`. Para desligar: `npm run tunel:parar`. Para ver o log: `npm run tunel:logs`. (`npm run ngrok` continua funcionando e faz o mesmo.)
3. Rode o app com túnel: `npm run passageiro:tunnel` (ou `npm run motorista:tunnel`). O comando descobre sozinho o endereço do túnel (`https://<nome>.trycloudflare.com`), o app usa esse endereço para falar com a API, e o comando avisa se a API não responder por lá. Se religar o túnel, rode o app de novo, porque o endereço muda.

### Testes

```bash
npm test   # backend (Go, inclui o teste de arquitetura) e regras dos apps (@viex/dominio)
```

### Painel web do admin (computador)

```bash
npm run admin-web
```

Abre em http://localhost:5180/admin/ e conversa com a API em http://localhost:8000 (o Vite repassa `/v1`). Tem visão geral com indicadores e gráficos, motoristas (filtros, busca, aprovar e suspender) e corridas (filtros por situação, categoria e forma de pagamento, com totais). Atualiza sozinho a cada 5 segundos.

Em produção: `npm run admin-web:build` gera `apps/admin-web/dist`, que o Nginx serve em `https://<domínio>/admin/`, no mesmo domínio da API. O painel pede o login do admin.

Para testar o fluxo completo: no passageiro, peça uma corrida Executivo; no motorista, a oferta aparece em até 2 segundos; no admin, a corrida aparece na lista e os números da visão geral mudam. O admin também mostra dois cadastros de demonstração para aprovar.

Cada app tem nome e identificador próprios para as lojas: `br.com.viexapp.passageiro`, `br.com.viexapp.motorista` e `br.com.viexapp.admin` (ajuste se o domínio for outro).

## Vida de uma corrida

```mermaid
stateDiagram-v2
    [*] --> procurando: passageiro pede
    procurando --> procurando: motorista recusa ou não responde em 20 s<br/>(oferece ao próximo; fica nas pendências dele por 5 min)
    procurando --> aceita: motorista assume pelas pendências
    sem_motorista --> aceita: motorista assume pelas pendências
    [*] --> em_andamento: motorista abre a corrida<br/>(passageiro no carro)
    procurando --> sem_motorista: ninguém disponível
    procurando --> aceita: motorista aceita
    aceita --> procurando: motorista cancela (−10 pontos)
    aceita --> em_andamento: motorista inicia
    em_andamento --> finalizada: motorista finaliza
    procurando --> cancelada: passageiro cancela
    sem_motorista --> cancelada: passageiro cancela
    aceita --> cancelada: passageiro cancela
    finalizada --> [*]: passageiro avalia (1 a 5)
    cancelada --> [*]
```

```mermaid
sequenceDiagram
    autonumber
    actor Pa as Passageiro
    participant API
    actor Mo as Motorista
    Pa->>API: estimativa (origem e destino)
    API-->>Pa: preço por categoria
    Pa->>API: pedir corrida (categoria e forma de pagamento)
    Note over API: despacho: motorista online mais perto,<br/>da categoria, com créditos e pontuação ≥ 70
    API-->>Mo: oferta
    Mo->>API: aceitar (+2 pontos)
    Mo->>API: iniciar
    Mo->>API: finalizar
    Note over API: desconta a taxa do VIEX<br/>dos créditos do motorista
    API-->>Pa: corrida finalizada
    Pa->>API: avaliar
```

## Fluxo de git

- `dev-backend` recebe só mudanças de `backend/`; `dev-frontend` só de `apps/` e `packages/`.
- `main` é produção: só recebe código por Pull Request, depois do CI passar.
- Jeito rápido: clique duas vezes em `publicar.bat` (na raiz), escreva o que mudou e ele faz add, commit e push na branch atual.
- Publicar na branch de desenvolvimento: `.\scripts\publicar-dev.ps1 -Area backend -Tipo feat -Mensagem "descrição" -Escopo carteira`
- Levar para a main: `.\scripts\publicar-main.ps1 -Area backend` (abre o PR) ou `-Mesclar -Versao v0.2.0` (mescla e marca a versão).
- Regras completas e configuração do GitHub: `docs/fluxo-git.md`.

## CI/CD

O pipeline em `.github/workflows/ci-cd.yml` roda em todo push para `main`, `dev-backend` e `dev-frontend` e em todo Pull Request para a `main`:

```mermaid
flowchart LR
    push(["push ou PR"]) --> B["Backend<br/>gofmt, vet, testes, build"]
    push --> AP["Apps<br/>tipos e bundle"]
    push --> AW["Painel web<br/>tipos e build"]
    B --> D["Docker<br/>compose, Nginx, imagem"]
    AP --> D
    AW --> D
    D -->|só na main| DP["Deploy<br/>com aprovação manual"]
    DP -->|saúde falhou| RB["Volta para a versão anterior"]
```

1. **Backend**: gofmt, go vet, testes com detector de corrida e build.
2. **Apps**: `npm ci` e, para cada um dos três apps, checagem de tipos e bundle web.
3. **Docker**: valida o `docker-compose.yml` e o Nginx, constrói a imagem da API e, na `main`, publica no GitHub Container Registry.
4. **Deploy**: só na `main`, com aprovação manual. Configure o ambiente `producao` em Settings > Environments e os secrets `DEPLOY_HOST`, `DEPLOY_USER` e `DEPLOY_SSH_KEY`. Sem eles, o passo é pulado com um aviso. No servidor, `scripts/deploy.sh` sobe a versão nova e volta para a anterior se a saúde falhar.

## Rotas da API

| Método | Rota | Uso |
| --- | --- | --- |
| GET | `/health` | Saúde |
| POST | `/v1/acesso/passageiro` | Criar conta de passageiro (`{"nome","telefone","senha"}`) |
| POST | `/v1/acesso/motorista` | Criar conta de motorista (`{"nome","telefone","senha","categoria"}`) |
| POST | `/v1/acesso/admin` | Criar admin (o primeiro: sem token, só do localhost; os outros: com token de admin) |
| POST | `/v1/acesso/entrar` | Entrar (`{"papel","telefone","senha"}`), devolve o token |
| GET | `/v1/acesso/eu` | Quem é o dono do token |
| GET | `/v1/categorias` | Categorias e requisitos de veículo |
| POST | `/v1/corridas/estimativa` | Preço por categoria para um trajeto |
| POST | `/v1/corridas` | Pedir corrida (`formaPagamento`: `pix_motorista`, `dinheiro`, `debito`, `credito`, `saldo` ou `faturada`) |
| GET | `/v1/corridas/{id}` | Acompanhar corrida |
| POST | `/v1/corridas/{id}/aceitar` · `rejeitar` · `assumir` · `cancelar-motorista` · `iniciar` · `finalizar` | Ações do motorista logado (`assumir`: pegar uma chamada das pendências) |
| POST | `/v1/corridas/{id}/cancelar` | Passageiro cancela |
| POST | `/v1/corridas/{id}/avaliar` | Nota de 1 a 5 |
| GET | `/v1/motoristas/{id}/corrida` | Oferta pendente ou corrida em curso |
| GET | `/v1/motoristas/{id}/pendencias` | Chamadas que o motorista não assumiu e ainda estão livres (5 min) |
| POST | `/v1/motoristas/{id}/corridas` | Motorista abre a corrida com o passageiro no carro (origem, destino, até 3 paradas, forma de pagamento) |
| GET | `/v1/enderecos/sugestoes` · `detalhe` · `do-ponto` | Busca de endereço (passageiro e motorista) |
| GET | `/v1/motoristas/{id}/metas` | Metas de bonificação e saldo |
| GET | `/v1/motoristas/{id}/carteira` | Saldo e extrato |
| POST | `/v1/motoristas/{id}/carteira/recarga` | Recarga de créditos (centavos) |
| POST | `/v1/motoristas/{id}/online` | Ficar online ou offline |
| POST | `/v1/motoristas/{id}/localizacao` | Enviar posição GPS |
| GET | `/v1/corridas/{id}/pix?valor=` | Pix Copia e Cola da corrida (sem valor: preço final; com valor em centavos: valor editado) |
| GET | `/v1/motoristas/{id}` | Dados do motorista |
| POST | `/v1/motoristas/{id}/pix` | Definir chave Pix (`{"chave": "..."}`) |
| GET | `/v1/passageiros/{id}` | Saldo e cartões do passageiro |
| POST | `/v1/passageiros/{id}/cartoes` | Cadastrar cartão (`{"token","bandeira","final"}`) |
| POST | `/v1/passageiros/{id}/recarga` | Recarregar saldo com cartão (`{"cartaoId","valor"}`) |
| GET | `/v1/recarga/simular?valor=` | Quanto entra no saldo, já descontado o custo do cartão |
| GET | `/v1/admin/resumo` | Números da visão geral do dia |
| GET | `/v1/admin/motoristas` | Motoristas, pendentes primeiro |
| POST | `/v1/admin/motoristas/{id}/aprovar` · `suspender` | Aprovar ou suspender motorista |
| GET | `/v1/admin/corridas` | Últimas 50 corridas |
| GET | `/v1/admin/cobrancas?referencia=` · `/v1/admin/cobrancas/{id}` | Cobranças do gateway |
| POST | `/v1/admin/cobrancas/{id}/estornar` | Estornar cobrança |
| POST | `/v1/admin/motoristas/{id}/recebedor` | Cadastrar o motorista como recebedor no gateway |
| POST | `/v1/pagamentos/webhook/{provedor}` | Aviso do gateway (assinado; ver ADR 0008) |

Valores de dinheiro sempre em centavos. Fora saúde, categorias, estimativa, simulação de recarga, cadastro e entrar, todas as rotas pedem `Authorization: Bearer <token>`. Cada passageiro e motorista só vê os próprios dados e as próprias corridas; as rotas `/v1/admin` são só do admin. Depois de 10 senhas erradas seguidas, o login daquele telefone fica bloqueado por 15 minutos.

## Ainda não feito (próximas etapas)

- Recuperar senha esquecida (código pelo WhatsApp ou SMS).
- Mover a posição dos motoristas para o Redis GEO e trocar a trava global das transações por travas por linha (hoje o banco atende um caso de uso por vez, suficiente para o piloto).
- GPS em tempo real por WebSocket e Redis GEO (hoje o app consulta a cada 2 segundos).
- Escolha do gateway de pagamento: formulário seguro de cartão, cobrança real, Pix dinâmico com confirmação automática e recarga de créditos do motorista por Pix.
- Confirmação do pagamento em dinheiro ou maquininha pelo motorista (hoje a corrida termina ao finalizar).
- Agregação de ganhos por dia, semana, mês e ano (a tela de extrato usa dados ilustrativos).
- Regras de repasse e valores de bonificação.
- No admin: conferência de documentos, tarifas, repasses e suporte.
