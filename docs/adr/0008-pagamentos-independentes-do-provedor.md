# ADR 0008: pagamentos independentes do provedor

- **Situação:** aceita
- **Data:** 17/12/2026

## Contexto

O VIEX vai cobrar no cartão e no Pix, dividir o valor da corrida entre o motorista e a plataforma (split) e devolver dinheiro quando preciso (estorno). O provedor ainda não foi escolhido: Mercado Pago, Pagar.me, Asaas e Stripe estão na mesa, com preço, prazo de repasse e exigências de cadastro diferentes. Trocar de provedor depois, ou usar dois ao mesmo tempo, não pode obrigar a reescrever corridas, recargas e o painel.

## Decisão

1. **Porta própria.** Os casos de uso falam só com a interface `GatewayPagamento` (`internal/aplicacao/portas.go`):
   - `Cobrar` (cartão por token ou Pix), com a divisão (split) já calculada pelo VIEX;
   - `Estornar` (parcial ou total);
   - `CadastrarRecebedor` (o motorista vira conta de recebimento no provedor);
   - `LerWebhook` (confere a assinatura e traduz o aviso do provedor para `AvisoDoProvedor`).

   Cada provedor é um adaptador em `internal/adaptadores/gateway`. Nada fora dele conhece os nomes, status ou formatos do provedor.

2. **Registro financeiro próprio.** Toda cobrança é gravada no banco do VIEX (`cobrancas`, migração 011) antes de ir ao provedor, com finalidade (recarga ou corrida), referência, método, valor, divisão, status, valor estornado e o id do provedor. Os motoristas cadastrados como recebedores ficam em `recebedores`. As regras de status (pendente, aprovada, recusada, estornada parcial ou total) ficam no domínio `financeiro`, e repetir um aviso não muda nada (idempotente). O VIEX consegue conciliar com qualquer provedor a partir desse registro.

3. **Webhooks viram eventos internos.** O aviso chega em `POST /v1/pagamentos/webhook/{provedor}`, rota pública protegida pela assinatura. O adaptador traduz, o caso de uso aplica no registro e, só se algo mudou, publica um `financeiro.Evento` (`pagamento.confirmado`, `pagamento.recusado`, `pagamento.estornado`, `recebedor.ativado`, `recebedor.recusado`) pela porta `PublicadorEventos`. Hoje ela publica no Redis Pub/Sub, canal `viex:eventos:pagamentos`, em JSON. Push, painel e conciliação ouvem esses eventos, nunca o provedor.

4. **Sem dados de cartão no servidor.** O app tokeniza o cartão com o componente do provedor; a API recebe e guarda só o token. Número, validade e CVV nunca passam pelo VIEX.

5. **Split e recebedor isolados.** O split só é montado se o motorista tiver recebedor ativo no mesmo provedor (senão `ErrRecebedorInativo`). Cadastrar o recebedor pede CPF e chave Pix do cadastro do motorista e é ação do admin (`POST /v1/admin/motoristas/{id}/recebedor`).

6. **Adaptador falso para desenvolvimento e testes.** `gateway.Simulado`: tokens `tok_teste*` passam, `tok_teste_recusado` é recusado, Pix fica pendente até um webhook assinado com HMAC-SHA256 no cabeçalho `x-viex-assinatura` (segredo em `PAGAMENTO_WEBHOOK_SECRET`). Os testes usam o mesmo caminho do provedor real.

## Consequências

- Escolher o provedor vira escrever um adaptador e trocar uma linha em `cmd/api/main.go`.
- O Redis fora do ar não derruba um pagamento: o registro já está no banco e a falha vai para o log. Um evento pode se perder nesse caso. Se isso pesar, o próximo passo é uma tabela de saída (outbox) lida por um publicador.
- O evento é publicado assim que o registro é salvo; numa cobrança feita dentro de uma transação que depois falha, quem ouve pode receber um evento de algo desfeito. A outbox também resolve isso.
- Endpoints novos do painel: `GET /v1/admin/cobrancas?referencia=`, `GET /v1/admin/cobrancas/{id}`, `POST /v1/admin/cobrancas/{id}/estornar`.
