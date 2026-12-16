// Regras de negócio que os apps precisam conhecer (as mesmas do backend).
import type { Categoria, Corrida, FormaPagamento, Lancamento, Metas, MotoristaComMetas, Ponto, StatusCorrida } from './tipos';

/** Centro de Campo Mourão, cidade piloto. */
export const CAMPO_MOURAO: Ponto = { lat: -24.0456, lng: -52.3787 };

export const CATEGORIAS: Categoria[] = ['comum', 'executivo', 'premium'];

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
  if (!motorista.aprovado) return { texto: 'Para aprovar', tom: 'dourado' };
  if (motorista.metas.bloqueado) return { texto: 'Bloqueado', tom: 'alerta' };
  if (motorista.ocupado) return { texto: 'Em corrida', tom: 'dourado' };
  if (motorista.online) return { texto: 'Online', tom: 'sucesso' };
  return { texto: 'Offline', tom: 'neutro' };
}
