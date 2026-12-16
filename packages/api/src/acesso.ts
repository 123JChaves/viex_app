import type { Categoria } from '@viex/dominio';
import { chamar, enviar } from './http';

export type Papel = 'passageiro' | 'motorista' | 'admin';
/** O que a API devolve ao entrar: o token e quem está logado (id do passageiro ou do motorista). */
export type Acesso = { token: string; papel: Papel; id: string; nome: string };
export type Usuario = Omit<Acesso, 'token'>;

export const acesso = {
  entrar: (papel: Papel, telefone: string, senha: string) => enviar<Acesso>('/v1/acesso/entrar', { papel, telefone, senha }),
  cadastrarPassageiro: (dados: { nome: string; telefone: string; cpf: string; senha: string }) => enviar<Acesso>('/v1/acesso/passageiro', dados),
  cadastrarMotorista: (dados: { nome: string; telefone: string; senha: string; categoria: Categoria }) =>
    enviar<Acesso>('/v1/acesso/motorista', dados),
  /** Confere o token salvo e devolve quem está logado. */
  eu: () => chamar<Usuario>('/v1/acesso/eu'),
};
