// Rode com: npm test -w @viex/dominio (Node 22 executa TypeScript direto).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { centavosDeTexto, limparValorDigitado, reais, textoDeCentavos } from './dinheiro.ts';
import { categoriaAtende, dataBr, dataIso, estimarTarifa, placaValida, textoPendencias, pagaNaHoraAoMotorista, passageiroPodeCancelar, podePagarEmDinheiro, saldoCobre, tomDoStatus } from './regras.ts';
import { saudacao } from './rotulos.ts';
import { decodificarPolilinha, regiaoDosPontos } from './mapa.ts';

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

test('categoria maior atende corrida menor', () => {
  assert.ok(categoriaAtende('premium', 'comum'));
  assert.ok(categoriaAtende('executivo', 'comum'));
  assert.ok(!categoriaAtende('comum', 'executivo'));
  assert.ok(!categoriaAtende('executivo', 'premium'));
});

test('tarifa por km e minuto, mínima até uma distância e por faixas', () => {
  const kmMinuto = { modo: 'km_minuto' as const, bandeirada: 400, porKm: 200, porMinuto: 30, tarifaMinima: 1500, minimaAteMetros: 4000, faixas: [] };
  assert.equal(estimarTarifa(kmMinuto, 4000, 1200), 1500);
  assert.equal(estimarTarifa(kmMinuto, 6000, 600), 400 + 1200 + 300);
  const faixas = { ...kmMinuto, modo: 'faixas' as const, faixas: [{ ateMetros: 9000, preco: 1500 }, { ateMetros: 15000, preco: 2500 }, { ateMetros: 0, preco: 4000 }] };
  assert.equal(estimarTarifa(faixas, 9000, 0), 1500);
  assert.equal(estimarTarifa(faixas, 12000, 0), 2500);
  assert.equal(estimarTarifa(faixas, 30000, 0), 4000);
});

test('quando o passageiro pode passar para dinheiro', () => {
  assert.ok(podePagarEmDinheiro({ status: 'finalizada', formaPagamento: 'pix_motorista' }));
  assert.ok(podePagarEmDinheiro({ status: 'em_andamento', formaPagamento: 'saldo' }));
  assert.ok(!podePagarEmDinheiro({ status: 'finalizada', formaPagamento: 'saldo' }));
  assert.ok(!podePagarEmDinheiro({ status: 'em_andamento', formaPagamento: 'faturada' }));
  assert.ok(!podePagarEmDinheiro({ status: 'finalizada', formaPagamento: 'dinheiro' }));
});

test('lê o desenho da rota do Google', () => {
  // Exemplo oficial da documentação do Google.
  const pontos = decodificarPolilinha('_p~iF~ps|U_ulLnnqC_mqNvxq`@');
  assert.deepEqual(pontos, [{ lat: 38.5, lng: -120.2 }, { lat: 40.7, lng: -120.95 }, { lat: 43.252, lng: -126.453 }]);
  assert.deepEqual(decodificarPolilinha('_p~iF'), []);
  const regiao = regiaoDosPontos(pontos);
  assert.ok(regiao && regiao.latitude > 40 && regiao.latitude < 41);
});

test('cadastro do motorista: datas, placa e pendências', () => {
  assert.equal(dataIso('31/12/2027'), '2027-12-31');
  assert.equal(dataIso('2027-12-31'), '2027-12-31');
  assert.equal(dataIso('31/02/2027'), null);
  assert.equal(dataBr('2027-12-31'), '31/12/2027');
  assert.ok(placaValida('abc-1234') && placaValida('ABC1D23'));
  assert.ok(!placaValida('AB12345'));
  assert.equal(textoPendencias([]), '');
  assert.equal(textoPendencias(['CPF']), 'Falta: CPF');
  assert.equal(textoPendencias(['CPF', 'foto da CNH', 'foto do CRLV']), 'Falta: CPF, foto da CNH e foto do CRLV');
});
