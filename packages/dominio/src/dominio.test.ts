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

test('CPF: máscara e dígitos verificadores', async () => {
  const { cpfValido, formatarCpf } = await import('./cpf.ts');
  assert.equal(formatarCpf('52998224725'), '529.982.247-25');
  assert.equal(formatarCpf('5299'), '529.9');
  assert.equal(formatarCpf('529982'), '529.982');
  assert.equal(formatarCpf('5299822'), '529.982.2');
  assert.equal(formatarCpf('529982247'), '529.982.247');
  assert.equal(formatarCpf('5299822472'), '529.982.247-2');
  assert.ok(cpfValido('529.982.247-25'));
  assert.ok(!cpfValido('529.982.247-26'));
  assert.ok(!cpfValido('111.111.111-11'));
  assert.ok(!cpfValido('123'));
});

test('CNPJ: máscara e dígitos (também com letras)', async () => {
  const { cnpjValido, formatarCnpj } = await import('./cnpj.ts');
  assert.equal(formatarCnpj('11222333000181'), '11.222.333/0001-81');
  assert.equal(formatarCnpj('12abc34501de35'), '12.ABC.345/01DE-35');
  assert.equal(formatarCnpj('112223'), '11.222.3');
  assert.ok(cnpjValido('11.222.333/0001-81'));
  assert.ok(cnpjValido('12.ABC.345/01DE-35'));
  assert.ok(!cnpjValido('11.222.333/0001-82'));
  assert.ok(!cnpjValido('00.000.000/0000-00'));
});
