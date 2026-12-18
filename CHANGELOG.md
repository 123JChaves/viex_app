# Changelog

Mudanças do VIEX, das mais novas para as mais antigas. Montado a partir das mensagens de commit (padrão `tipo(escopo): descrição`); o hash leva ao commit no git.

## 2026-12-18

### Novidades

- **ui**: abertura animada segue o tema (`7e0abfc`)

### Correções

- **motorista**: título da tela de corrida da rua: Maçaneta (`f2a64ae`)

### Documentação

- temas, pendências, corrida aberta pelo motorista, portas do Metro e Redis (`2ba75a1`)

### Manutenção

- **deps**: atualiza package-lock (remove yaml opcional) (`f1b3949`)

## 2026-12-17

### Novidades

- **tema**: tema Mapa com a paleta clássica do mapa do Google (`9e47b7f`)
- **tema**: tema "Mapa" nos tons do mapa claro do Google (`3f9726b`)
- **tema**: botões, ícones do topo e mapa mais escuros no Escuro azul (`3f33858`)
- **tema**: ícones do topo no mesmo azul dos botões (Escuro azul) (`d077d22`)
- **tema**: azul do botão e ruas do mapa mais escuros no Escuro azul (`b68a62c`)
- **tema**: azuis mais densos no Escuro azul (`613984c`)
- **tema**: Escuro azul mais azulado e ícones do topo em azul (`5c53ec5`)
- **tema**: Escuro azul vira escuro com detalhes em azul (`0df9a43`)
- **tema**: Escuro azul invertido, sem dourado; ícones da tela inicial fixos (`bbcce53`)
- **corrida**: chamadas pendentes do motorista (5 min) (`a7bece2`)
- **tema**: "Escuro azul" em tons mais escuros, com o mapa junto (`a80dcca`)
- **tema**: tema escuro azul (navy do protótipo) com mapa azulado (`6ac0815`)
- **ui**: mapa do Google escuro quando o tema é escuro (`52e0390`)
- **motorista**: tela de Configurações com tema escuro (`948ddb4`)
- **motorista**: tira a escolha de passageiros da tela de abrir corrida (`ea82f47`)
- **motorista**: sino de notificações em círculo cor gelo (`cfb4387`)
- **motorista**: fundo branco e caixas cor gelo (`6fb6835`)
- **motorista**: botão "Abrir maçaneta" no mapa e endereços digitados na tela (`7655487`)
- motorista abre a corrida com o passageiro no carro (taxímetro) (`b673db3`)
- camada de pagamentos independente do provedor (`551395c`)

### Correções

- **dev**: Metro do VIEX fora da porta 8081 (`fd1ff61`)
- **ui**: mapa padrão do Google no tema claro (`b246eee`)
- **tema**: Claro do motorista volta às cores do site (`ff4addf`)
- log diz por que o Google Maps recusou o pedido (`1965dbb`)
- **dev**: menos memória no Expo e app acha o túnel da API sem o túnel do Expo (`36df5c6`)
- túnel da API pelo Cloudflare, sem disputar o ngrok com o app-moove (`1257e55`)
- app com túnel avisa e para quando o túnel da API está desligado (`8c7fa2c`)
- túnel do VIEX com endereço próprio, sem disputar com o app-moove (`400060e`)
- Redis do VIEX na porta 6380 do Windows (`9abaddb`)

### Desfeito

- fix(tema): Claro do motorista volta às cores do site (`53bac22`)

## 2026-12-16

### Novidades

- menu do motorista desce do topo com a foto do perfil (`a054a9f`)
- menu do motorista vira caixa suspensa sob a marca VIEX (`e477ece`)
- teste de botão redondo de ligar/desligar no app do motorista (`5ade3e6`)
- categoria do motorista sai do menu e vai para Meu cadastro (`e55849f`)
- nova tela inicial do motorista (mapa cheio, botão online e menu) (`327ea51`)
- mapa com a posição do motorista na tela inicial (`7241a72`)
- cadastro completo do motorista (CPF, veículo, CNH e fotos) (`02fa39c`)
- busca de endereço, rota real e mapa com o motorista (`01f3763`)
- tarifas editáveis no painel, hierarquia de categorias e dinheiro no fim (`1aa9205`)
- relatório de corridas por empresa e endereços na corrida (`1d77132`)
- empresas clientes, funcionários e validador de CNPJ (`6315ee7`)
- CPF obrigatório no cadastro do passageiro e limpeza das entradas (`f4c18ff`)
- **admin-web**: painel web do admin (`1fa2e07`)
- **admin**: app do admin no celular (`dc2c42a`)
- **motorista**: app do motorista (`d6d58dc`)
- **passageiro**: app do passageiro (`cf7b9f7`)
- **pacotes**: domínio, cliente da API, UI e casos do admin compartilhados (`d2f3ec5`)
- **api**: inicialização, configuração e Dockerfile da API (`ef4b8cc`)
- **adaptadores**: API HTTP, Postgres, memória, Pix, segurança e rotas (`d8b329a`)
- **aplicacao**: casos de uso e portas do backend (`c016166`)
- **dominio**: regras de negócio do backend (corrida, carteira, tarifa, pontuação, conta) (`fcb37d4`)

### Correções

- limita os processos do Metro para o Expo não ficar sem memória (`e12308d`)

### Documentação

- diagramas de arquitetura, corrida, CI e fluxo de git (`8eef718`)
- README, arquitetura, protótipo e marca (`2fcdc26`)

### Manutenção

- botão de ligar/desligar menor (`b793c81`)
- botão redondo de ligar/desligar com cor lisa (`71378f4`)
- degradê do botão mais claro nas pontas e denso no centro (`c51858a`)
- botão online/offline só com degradê, sem brilho (`232ef6f`)
- botão online/offline com degradê, reflexo e brilho animado (`e353864`)
- botão online/offline arredondado e cores mais escuras (`80517f1`)
- nomes claros no lugar de variáveis de uma letra (`c114560`)
- vínculo com a empresa em tabela própria (empresa_funcionarios) (`85f0de0`)
- pipeline de testes, build e deploy (`70d421d`)
- docker compose, nginx, banco, ngrok e scripts (`f6cefcc`)
- configura o monorepo, husky e padrão de commits (`0315ad1`)
