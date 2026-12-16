import type { CartaoPagamento, Passageiro, Recarga } from '@viex/dominio';
import { chamar, enviar } from './http';

export type NovoCartao = { token: string; bandeira: string; final: string };

export const passageiros = {
  consultar: (id: string) => chamar<Passageiro>(`/v1/passageiros/${id}`),
  /** O token vem do componente seguro do gateway; o número do cartão nunca passa por aqui. */
  adicionarCartao: (id: string, cartao: NovoCartao) => enviar<CartaoPagamento>(`/v1/passageiros/${id}/cartoes`, cartao),
  recarregar: (id: string, cartaoId: string, valor: number) => enviar<Recarga>(`/v1/passageiros/${id}/recarga`, { cartaoId, valor }),
  simularRecarga: (valor: number) => chamar<Recarga>(`/v1/recarga/simular?valor=${Math.round(valor)}`),
};
