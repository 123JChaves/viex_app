import type { Corrida, Motorista, MotoristaComMetas, Resumo, Tarifa } from '@viex/dominio';
import { chamar, enviar } from './http';

export const admin = {
  resumo: () => chamar<Resumo>('/v1/admin/resumo'),
  motoristas: () => chamar<MotoristaComMetas[]>('/v1/admin/motoristas'),
  corridas: () => chamar<Corrida[]>('/v1/admin/corridas'),
  tarifas: () => chamar<Tarifa[]>('/v1/admin/tarifas'),
  aprovar: (id: string) => enviar<Motorista>(`/v1/admin/motoristas/${id}/aprovar`),
  suspender: (id: string) => enviar<Motorista>(`/v1/admin/motoristas/${id}/suspender`),
};
