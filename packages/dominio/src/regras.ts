// Regras de negócio que os apps precisam conhecer (as mesmas do backend).
import type { Categoria, ChaveTarifa, Corrida, FormaPagamento, Lancamento, Metas, Motorista, MotoristaComMetas, Ponto, StatusCorrida, TabelaTarifa } from './tipos';

/** Centro de Campo Mourão, cidade piloto. */
export const CAMPO_MOURAO: Ponto = { lat: -24.0456, lng: -52.3787 };

export const CATEGORIAS: Categoria[] = ['comum', 'executivo', 'premium'];

/** Tabelas de preço na ordem do painel. */
export const CHAVES_TARIFA: ChaveTarifa[] = ['comum', 'executivo', 'premium', 'empresas'];

const NIVEL: Record<Categoria, number> = { comum: 1, executivo: 2, premium: 3 };

/** Premium faz premium, executivo e comum; executivo faz executivo e comum; comum só comum. */
export const categoriaAtende = (doMotorista: Categoria, pedida: Categoria) => NIVEL[doMotorista] >= NIVEL[pedida];

/** O mesmo cálculo do backend (dominio/tarifa), para a prévia no painel. */
export function estimarTarifa(tabela: TabelaTarifa, metros: number, segundos: number): number {
  if (tabela.modo === 'faixas') {
    const faixa = tabela.faixas.find((faixa) => faixa.ateMetros === 0 || metros <= faixa.ateMetros) ?? tabela.faixas[tabela.faixas.length - 1];
    return faixa?.preco ?? 0;
  }
  if (metros <= tabela.minimaAteMetros) return tabela.tarifaMinima;
  const preco = Math.round(tabela.bandeirada + (metros / 1000) * tabela.porKm + (segundos / 60) * tabela.porMinuto);
  return Math.max(preco, tabela.tarifaMinima);
}

/** O passageiro pode avisar que paga em dinheiro durante a corrida ou, se pagaria ao motorista, depois do fim. */
export const podePagarEmDinheiro = (corrida: Pick<Corrida, 'status' | 'formaPagamento'>) =>
  corrida.formaPagamento !== 'dinheiro' && corrida.formaPagamento !== 'faturada' &&
  (corrida.status === 'aceita' || corrida.status === 'em_andamento' ||
    (corrida.status === 'finalizada' && pagaNaHoraAoMotorista(corrida.formaPagamento)));

/** Abaixo desta pontuação o app do motorista é bloqueado. */
export const PONTUACAO_MINIMA = 70;

/** Formas pagas na hora, direto ao motorista. Nelas o motorista pode oferecer o QR Pix. */
export const pagaNaHoraAoMotorista = (forma: FormaPagamento) =>
  forma === 'pix_motorista' || forma === 'dinheiro' || forma === 'debito' || forma === 'credito';

/** Formas que o passageiro escolhe no app (faturada é só para empresas). */
export const FORMAS_DO_PASSAGEIRO: FormaPagamento[] = ['pix_motorista', 'dinheiro', 'debito', 'credito', 'saldo'];

/** Pagando com saldo, o preço precisa caber no saldo. */
export const saldoCobre = (forma: FormaPagamento, saldo: number, preco: number) => forma !== 'saldo' || saldo >= preco;

/** O passageiro pode cancelar enquanto a viagem não começou. */
export const passageiroPodeCancelar = (status: StatusCorrida) => status === 'procurando' || status === 'aceita' || status === 'sem_motorista';

export const corridaEncerrada = (status: StatusCorrida) => status === 'finalizada' || status === 'cancelada';

/** Situação da corrida em geral: boa, em curso ou com problema (para cores de selo). */
export const tomDoStatus = (status: StatusCorrida): 'sucesso' | 'alerta' | 'dourado' =>
  status === 'finalizada' ? 'sucesso' : status === 'cancelada' || status === 'sem_motorista' ? 'alerta' : 'dourado';

/** Valor que o motorista recebe em créditos quando o passageiro não paga na hora. */
export const creditoAoMotorista = (corrida: Pick<Corrida, 'preco' | 'taxa'>) => corrida.preco - corrida.taxa;

export const motoristaBloqueado = (metas: Pick<Metas, 'pontuacao'>) => metas.pontuacao < PONTUACAO_MINIMA;

/** Totais do extrato do motorista: taxas pagas e corridas faturadas recebidas. */
export function totaisDoExtrato(lancamentos: Lancamento[] | null) {
  const soma = (tipo: string) => (lancamentos ?? []).filter((lancamento) => lancamento.tipo === tipo).reduce((soma, lancamento) => soma + lancamento.valor, 0);
  return { taxas: Math.abs(soma('taxa_corrida')), faturadas: soma('corrida_faturada') };
}

/** Nota média para exibir: "4,8" ou "–" sem avaliações. */
export const textoDaNota = (metas: Pick<Metas, 'avaliacao' | 'numAvaliacoes'>) =>
  metas.numAvaliacoes ? metas.avaliacao.toFixed(1).replace('.', ',') : '–';

export type Tom = 'neutro' | 'dourado' | 'sucesso' | 'alerta';

/** Situação do motorista para a administração. */
export function situacaoDoMotorista(motorista: MotoristaComMetas): { texto: string; tom: Tom } {
  if (!motorista.aprovado && motorista.pendencias.length > 0) return { texto: 'Cadastro incompleto', tom: 'neutro' };
  if (!motorista.aprovado) return { texto: 'Para aprovar', tom: 'dourado' };
  if (motorista.metas.bloqueado) return { texto: 'Bloqueado', tom: 'alerta' };
  if (motorista.ocupado) return { texto: 'Em corrida', tom: 'dourado' };
  if (motorista.online) return { texto: 'Online', tom: 'sucesso' };
  return { texto: 'Offline', tom: 'neutro' };
}

/** "Falta: CPF e foto da CNH" (vazio quando o cadastro está completo). */
export function textoPendencias(pendencias: string[]): string {
  if (pendencias.length === 0) return '';
  const ultima = pendencias[pendencias.length - 1];
  return 'Falta: ' + (pendencias.length === 1 ? ultima : `${pendencias.slice(0, -1).join(', ')} e ${ultima}`);
}

/** O que o admin precisa conferir antes de aprovar. */
export const podeAprovar = (motorista: Pick<Motorista, 'aprovado' | 'pendencias'>) => !motorista.aprovado && motorista.pendencias.length === 0;

/** Categorias de CNH que permitem dirigir carro. */
export const CATEGORIAS_CNH = ['B', 'AB', 'C', 'AC', 'D', 'AD', 'E', 'AE'];

/** Placa no formato antigo (ABC-1234) ou Mercosul (ABC1D23). */
export const placaValida = (placa: string) => /^[A-Z]{3}[0-9][A-Z0-9][0-9]{2}$/.test(placa.toUpperCase().replace(/[^A-Z0-9]/g, ''));

/** "31/12/2027" ou "2027-12-31" para AAAA-MM-DD; null se não for data. */
export function dataIso(texto: string): string | null {
  const limpo = texto.trim();
  const br = /^(\d{2})\/(\d{2})\/(\d{4})$/.exec(limpo);
  const iso = br ? `${br[3]}-${br[2]}-${br[1]}` : limpo;
  if (!/^\d{4}-\d{2}-\d{2}$/.test(iso)) return null;
  const data = new Date(iso + 'T12:00:00Z');
  return !Number.isNaN(data.getTime()) && data.toISOString().slice(0, 10) === iso ? iso : null;
}

/** AAAA-MM-DD para DD/MM/AAAA. */
export const dataBr = (iso?: string) => (iso ? iso.split('-').reverse().join('/') : '');

/** Corrida aberta pelo motorista: até 3 paradas e até 4 passageiros (lotação do carro). */
export const MAX_PARADAS = 3;
export const MAX_PASSAGEIROS = 4;
/** Na corrida aberta pelo motorista o passageiro paga na hora. */
export const FORMAS_DA_RUA = ['pix_motorista', 'dinheiro', 'debito', 'credito'] as const;
