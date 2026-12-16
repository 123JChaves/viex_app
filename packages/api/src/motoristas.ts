import type { Carteira, Corrida, Metas, Motorista, Ponto } from '@viex/dominio';
import { chamar, enviar } from './http';

export const motoristas = {
  consultar: (id: string) => chamar<Motorista>(`/v1/motoristas/${id}`),
  corridaAtual: (id: string) => chamar<Corrida>(`/v1/motoristas/${id}/corrida`),
  metas: (id: string) => chamar<Metas>(`/v1/motoristas/${id}/metas`),
  carteira: (id: string) => chamar<Carteira>(`/v1/motoristas/${id}/carteira`),
  recarregarCreditos: (id: string, valor: number) => enviar<Carteira>(`/v1/motoristas/${id}/carteira/recarga`, { valor }),
  definirOnline: (id: string, online: boolean, posicao: Ponto) => enviar(`/v1/motoristas/${id}/online`, { online, posicao }),
  /** Posição do GPS enquanto online (o passageiro vê o carro chegando). */
  enviarLocalizacao: (id: string, posicao: Ponto) => chamar<void>(`/v1/motoristas/${id}/localizacao`, { method: 'POST', body: posicao }),
  definirChavePix: (id: string, chave: string) => enviar<{ chavePix: string }>(`/v1/motoristas/${id}/pix`, { chave }),
};
