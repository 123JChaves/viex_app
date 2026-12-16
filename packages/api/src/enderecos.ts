import type { Endereco, Ponto, SugestaoEndereco } from '@viex/dominio';
import { chamar } from './http';

const consulta = (valores: Record<string, string | number>) =>
  new URLSearchParams(Object.entries(valores).map(([chave, valor]) => [chave, String(valor)])).toString();

/**
 * Busca de endereço (Google Places no backend; a chave nunca vem para o app).
 * sessao: o mesmo texto aleatório do começo da digitação até escolher o endereço.
 */
export const enderecos = {
  sugestoes: (texto: string, perto: Ponto, sessao: string) =>
    chamar<SugestaoEndereco[]>(`/v1/enderecos/sugestoes?${consulta({ texto, lat: perto.lat, lng: perto.lng, sessao })}`),
  detalhe: (id: string, sessao: string) => chamar<Endereco>(`/v1/enderecos/detalhe?${consulta({ id, sessao })}`),
  doPonto: (ponto: Ponto) => chamar<Endereco>(`/v1/enderecos/do-ponto?${consulta({ lat: ponto.lat, lng: ponto.lng })}`),
};
