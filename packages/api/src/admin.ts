import type { Corrida, DadosDoVinculo, Empresa, Funcionario, Motorista, MotoristaComMetas, NovoFuncionario, Periodo, RelatorioEmpresa, Resumo, ResumoEmpresas, Tarifa } from '@viex/dominio';
import { chamar, enviar } from './http';

export const admin = {
  resumo: () => chamar<Resumo>('/v1/admin/resumo'),
  motoristas: () => chamar<MotoristaComMetas[]>('/v1/admin/motoristas'),
  corridas: () => chamar<Corrida[]>('/v1/admin/corridas'),
  tarifas: () => chamar<Tarifa[]>('/v1/admin/tarifas'),
  aprovar: (id: string) => enviar<Motorista>(`/v1/admin/motoristas/${id}/aprovar`),
  suspender: (id: string) => enviar<Motorista>(`/v1/admin/motoristas/${id}/suspender`),
  empresas: () => chamar<Empresa[]>('/v1/admin/empresas'),
  cadastrarEmpresa: (nome: string, cnpj: string) => enviar<Empresa>('/v1/admin/empresas', { nome, cnpj }),
  ativarEmpresa: (id: string) => enviar<Empresa>(`/v1/admin/empresas/${id}/ativar`),
  desativarEmpresa: (id: string) => enviar<Empresa>(`/v1/admin/empresas/${id}/desativar`),
  funcionarios: (empresaId: string) => chamar<Funcionario[]>(`/v1/admin/empresas/${empresaId}/funcionarios`),
  cadastrarFuncionario: (empresaId: string, f: NovoFuncionario) =>
    enviar<Funcionario>(`/v1/admin/empresas/${empresaId}/funcionarios`, f),
  vincularFuncionario: (empresaId: string, cpf: string, dados: DadosDoVinculo = {}) =>
    enviar<Funcionario>(`/v1/admin/empresas/${empresaId}/funcionarios/vincular`, { cpf, ...dados }),
  /** Corridas faturadas e valor de cada empresa no período (sem período: mês atual). */
  resumoEmpresas: (p?: Periodo) => chamar<ResumoEmpresas>(`/v1/admin/empresas/corridas${consultaPeriodo(p)}`),
  /** Corridas da empresa no período, com totais por funcionário. */
  relatorioEmpresa: (empresaId: string, p?: Periodo, funcionarioId = '') =>
    chamar<RelatorioEmpresa>(`/v1/admin/empresas/${encodeURIComponent(empresaId)}/corridas${consultaPeriodo(p, funcionarioId)}`),
  /** Encerra o vínculo: o passageiro volta a ser comum e o histórico fica guardado. */
  desligarFuncionario: (vinculoId: string) => enviar<void>(`/v1/admin/vinculos/${vinculoId}/encerrar`),
};

function consultaPeriodo(p?: Periodo, funcionario = '') {
  const q = new URLSearchParams();
  if (p?.de) q.set('de', p.de);
  if (p?.ate) q.set('ate', p.ate);
  if (funcionario) q.set('funcionario', funcionario);
  const s = q.toString();
  return s ? `?${s}` : '';
}
