# Arquitetura do código

O VIEX segue clean architecture: as regras do negócio ficam no centro e não sabem nada de HTTP, banco, React ou celular. Quem está fora depende de quem está dentro, nunca o contrário. Assim dá para trocar o banco, o gateway de cartão ou a tela sem mexer nas regras, e testar as regras sem subir servidor.

## Backend (Go)

```
backend/
  cmd/api/                 montagem: lê o .env, escolhe os adaptadores e liga tudo
  internal/
    dominio/               entidades e regras puras
      geo/ categoria/ tarifa/ pontuacao/ carteira/ pagamento/
      motorista/ passageiro/ corrida/ conta/
    aplicacao/             casos de uso e portas (interfaces)
    adaptadores/           implementações das portas
      httpapi/             rotas HTTP, DTOs (JSON), login exigido por papel e mapeamento de erros
      postgres/            repositórios, transações e localizador no PostgreSQL (com migrações)
      memoria/             os mesmos, em memória (sem DATABASE_URL e nos testes)
      pix/                 BR Code (Pix copia e cola)
      gateway/             cobrança de cartão simulada
      rotas/               distância e tempo estimados (linha reta x fator de ruas)
      seguranca/           senhas (PBKDF2-SHA256) e tokens de login (JWT HS256)
      sistema/             relógio e gerador de ids
    arquitetura/           teste que garante as regras de dependência
```

**Domínio** (`internal/dominio`). Cada entidade guarda seu estado e só muda por métodos com nome do negócio: `corrida.Aceitar`, `motorista.FicarOnline`, `carteira.Debitar`, `passageiro.ReservarCorrida`. As regras ficam ali (por exemplo: motorista sem créditos ou com pontuação abaixo de 70 não recebe corrida). Não há tags JSON, banco ou HTTP.

**Aplicação** (`internal/aplicacao`). Os casos de uso orquestram as entidades: `Corridas.Solicitar`, `Corridas.Finalizar`, `Passageiros.Recarregar`, `Admin.Resumo`, e assim por diante. Tudo que vem de fora entra por uma porta (interface em `portas.go`):

| Porta | Para quê | Adaptador hoje | Depois |
| --- | --- | --- | --- |
| `RepositorioCorridas`, `RepositorioMotoristas`, `RepositorioPassageiros`, `RepositorioContas` | guardar e buscar | `postgres` (ou `memoria` sem `DATABASE_URL`) | |
| `Transacoes` | executar um caso de uso de forma atômica | transação do Postgres (ou mutex em memória) | travas por linha |
| `Localizador` | motoristas online perto de um ponto | tabela `posicoes` no Postgres (ou memória) | Redis GEO |
| `Rotas` | distância e duração da viagem | `rotas.Provisoria` | API de mapas |
| `GatewayPagamento` | cobrar (cartão e Pix), estornar, split e cadastrar o motorista como recebedor; ler os webhooks | `gateway.Simulado` | adaptador do provedor escolhido ([ADR 0008](adr/0008-pagamentos-independentes-do-provedor.md)) |
| `RepositorioFinanceiro` | registro financeiro próprio: cobranças e recebedores | `postgres` (ou `memoria`) | |
| `PublicadorEventos` | avisar o resto do sistema (pagamento confirmado, estornado...) | Redis Pub/Sub, canal `viex:eventos:pagamentos` (ou só log sem `REDIS_URL`) | |
| `GeradorPix` | QR code Pix | `pix.BRCode` | Pix dinâmico do gateway |
| `Senhas`, `Tokens` | guardar senha só como hash; emitir e conferir o login | `seguranca` | |
| `Relogio`, `GeradorID` | hora e ids | `sistema` | |

Os valores de negócio que ainda podem mudar (taxa do VIEX, custo do cartão, raio de busca) ficam em `Regras`, preenchidas pelo `.env` em `cmd/api/config.go`.

**Adaptadores** (`internal/adaptadores`). Implementam as portas. O `httpapi` converte JSON em chamadas aos casos de uso e as entidades em DTOs; o formato das respostas não mudou com a reorganização.

**Montagem** (`cmd/api`). É o único lugar que conhece todos os adaptadores. Com `DATABASE_URL` ela liga os adaptadores do Postgres; sem, os de memória. Os casos de uso não mudaram nada quando o Postgres entrou.

### Regras de dependência

```mermaid
flowchart LR
    CMD["cmd/api<br/>montagem"] --> AD["adaptadores<br/>HTTP, Postgres, Pix, segurança"]
    AD --> AP["aplicacao<br/>casos de uso e portas"]
    AP --> DO["dominio<br/>regras puras"]
    CMD --> AP
    AD -. implementa as portas .-> AP
```

- `dominio` não importa `aplicacao`, `adaptadores`, `net/http`, `encoding/json` nem `database/sql`.
- `aplicacao` não importa `adaptadores` nem essas bibliotecas.

O teste `internal/arquitetura/dependencias_test.go` confere isso a cada `go test`. Uma importação na direção errada quebra o build no CI e no husky.

### Testes

- Domínio: cada pacote tem testes das suas regras, sem dependências.
- Aplicação: os casos de uso rodam com os adaptadores em memória, relógio fixo e ids em sequência. Com `VIEX_TEST_DATABASE_URL`, os mesmos testes rodam no PostgreSQL (o CI faz isso).
- Adaptadores: BR Code, gateway simulado, repositórios e servidor HTTP.

## Apps (TypeScript)

```
packages/
  dominio/       @viex/dominio: tipos, regras e textos do negócio (sem React, sem rede)
  api/           @viex/api: chamadas HTTP por assunto e os ganchos useConsulta e useAcao
  casos-admin/   @viex/casos-admin: casos de uso da administração (celular e web usam os mesmos)
  ui/            @viex/ui: tema, fontes e componentes dos apps Expo (só apresentação)
apps/
  passageiro/ motorista/ admin/     Expo (React Native)
  admin-web/                        Vite + React (computador)
```

Dentro de cada app:

- `src/config.ts`: montagem. Diz ao `@viex/api` onde está o servidor. É carregado uma vez em `app/_layout.tsx` (ou em `main.tsx` no painel web).
- `src/casos/`: casos de uso do app, como ganchos (`usePedirCorrida`, `useCarteira`, `useCobranca`, `usePainel`). Juntam as chamadas à API com as regras do `@viex/dominio` e guardam o estado da tela.
- `src/componentes/`: peças de tela do app.
- `src/app/` (Expo Router) ou `src/paginas/` (painel web): as telas. Só apresentam o que os casos de uso entregam; não chamam a API nem decidem regra.

### Regras de dependência

```mermaid
flowchart LR
    T["telas"] --> C["casos<br/>(ganchos do app)"]
    C --> API["@viex/api"]
    API --> D["@viex/dominio"]
    C --> D
    T --> UI["@viex/ui<br/>só apresentação"]
    UI --> D
```

- `@viex/dominio` não depende de nenhum outro pacote.
- `@viex/api` depende só do `@viex/dominio` e do React (para os ganchos genéricos).
- `@viex/ui` não chama a API.
- Uma tela não importa `@viex/api` diretamente para buscar dados: usa um caso de uso.

Regra nova do negócio que os apps precisam saber (por exemplo, quando o passageiro pode cancelar) vai em `@viex/dominio`, com teste em `dominio.test.ts`. Rode com `npm run test:dominio`.
