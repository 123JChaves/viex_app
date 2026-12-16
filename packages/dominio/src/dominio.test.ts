// Rode com: npm test -w @viex/dominio (Node 22 executa TypeScript direto).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { centavosDeTexto, limparValorDigitado, reais, textoDeCentavos } from './dinheiro.ts';
import { pagaNaHoraAoMotorista, passageiroPodeCancelar, saldoCobre, tomDoStatus } from './regras.ts';
import { saudacao } from './rotulos.ts';

test('dinheiro: ida e volta entre texto e centavos', () => {
  assert.equal(centavosDeTexto('45,90'), 4590);
  assert.equal(centavosDeTexto('1.234,56'), 123456);
  assert.equal(centavosDeTexto(''), 0);
  assert.equal(centavosDeTexto('abc'), 0);
  assert.equal(textoDeCentavos(4590), '45,90');
  assert.equal(limparValorDigitado('R$ 12,3a'), '12,3');
  assert.match(reais(1234), /12,34/);
});

test('formas pagas na hora ao motorista', () => {
  assert.ok(pagaNaHoraAoMotorista('pix_motorista'));
  assert.ok(pagaNaHoraAoMotorista('dinheiro'));
  assert.ok(!pagaNaHoraAoMotorista('saldo'));
  assert.ok(!pagaNaHoraAoMotorista('faturada'));
});

test('saldo precisa cobrir o preço só quando a forma é saldo', () => {
  assert.ok(!saldoCobre('saldo', 100, 200));
  assert.ok(saldoCobre('saldo', 200, 200));
  assert.ok(saldoCobre('dinheiro', 0, 200));
});

test('status da corrida', () => {
  assert.ok(passageiroPodeCancelar('aceita'));
  assert.ok(!passageiroPodeCancelar('em_andamento'));
  assert.equal(tomDoStatus('finalizada'), 'sucesso');
  assert.equal(tomDoStatus('cancelada'), 'alerta');
  assert.equal(tomDoStatus('aceita'), 'dourado');
});

test('saudação', () => {
  assert.equal(saudacao(8), 'Bom dia');
  assert.equal(saudacao(14), 'Boa tarde');
  assert.equal(saudacao(20), 'Boa noite');
});

test('extrato e nota do motorista', async () => {
  const { totaisDoExtrato, textoDaNota } = await import('./regras.ts');
  const t = totaisDoExtrato([
    { tipo: 'taxa_corrida', valor: -300, em: '' },
    { tipo: 'taxa_corrida', valor: -200, em: '' },
    { tipo: 'corrida_faturada', valor: 1700, em: '' },
  ]);
  assert.deepEqual(t, { taxas: 500, faturadas: 1700 });
  assert.equal(textoDaNota({ avaliacao: 4.75, numAvaliacoes: 4 }), '4,8');
  assert.equal(textoDaNota({ avaliacao: 0, numAvaliacoes: 0 }), '–');
});
