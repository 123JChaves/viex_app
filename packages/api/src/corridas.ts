import type { Categoria, Corrida, Estimativa, FormaPagamento, Ponto } from '@viex/dominio';
import { chamar, enviar } from './http';

export type PedidoCorrida = {
  categoria: Categoria;
  origem: Ponto;
  destino: Ponto;
  formaPagamento: FormaPagamento;
  /** Endereço em texto (até 200 caracteres), para o relatório da empresa. */
  enderecoOrigem?: string;
  enderecoDestino?: string;
};
export type AcaoDoMotorista = 'aceitar' | 'rejeitar' | 'assumir' | 'cancelar-motorista' | 'iniciar' | 'finalizar';

export const corridas = {
  /** Com formaPagamento 'faturada', vale a tabela das empresas. */
  estimar: (origem: Ponto, destino: Ponto, formaPagamento?: FormaPagamento) =>
    enviar<Estimativa[]>('/v1/corridas/estimativa', formaPagamento ? { origem, destino, formaPagamento } : { origem, destino }),
  solicitar: (pedido: PedidoCorrida) => enviar<Corrida>('/v1/corridas', pedido),
  consultar: (id: string) => chamar<Corrida>(`/v1/corridas/${id}`),
  cancelar: (id: string) => enviar<Corrida>(`/v1/corridas/${id}/cancelar`),
  /** Onde está o motorista (null quando não há posição ou a corrida não está em curso). */
  posicaoDoMotorista: (id: string) => chamar<Ponto>(`/v1/corridas/${id}/motorista/posicao`),
  /** O passageiro avisa que vai pagar em dinheiro ao motorista (também depois do fim). */
  pagarEmDinheiro: (id: string) => enviar<Corrida>(`/v1/corridas/${id}/pagar-em-dinheiro`),
  avaliar: (id: string, nota: number) => enviar<Corrida>(`/v1/corridas/${id}/avaliar`, { nota }),
  /** O motorista é o que está logado (vem do token). */
  acaoDoMotorista: (id: string, acao: AcaoDoMotorista) => enviar<Corrida>(`/v1/corridas/${id}/${acao}`),
  /** Pix Copia e Cola. Sem valor, usa o preço final; com valor (centavos), cobra outro. */
  pix: (id: string, valor?: number) =>
    chamar<{ copiaECola: string }>(`/v1/corridas/${id}/pix${valor ? `?valor=${Math.round(valor)}` : ''}`),
};
