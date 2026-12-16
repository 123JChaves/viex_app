import type { Corrida, DadosDoVinculo, Empresa, FotoDocumento, Funcionario, Motorista, MotoristaComMetas, NovoFuncionario, Periodo, RelatorioEmpresa, Resumo, ResumoEmpresas, ChaveTarifa, TabelaTarifa, Tarifa } from '@viex/dominio';
import { baixar, chamar, enviar } from './http';

export const admin = {
  resumo: () => chamar<Resumo>('/v1/admin/resumo'),
  motoristas: () => chamar<MotoristaComMetas[]>('/v1/admin/motoristas'),
  corridas: () => chamar<Corrida[]>('/v1/admin/corridas'),
  tarifas: () => chamar<Tarifa[]>('/v1/admin/tarifas'),
  /** Grava a tabela de uma categoria ou das empresas; vale para as próximas corridas. */
  definirTarifa: (chave: ChaveTarifa, tabela: TabelaTarifa) => chamar<Tarifa>(`/v1/admin/tarifas/${chave}`, { method: 'PUT', body: tabela }),
  aprovar: (id: string) => enviar<Motorista>(`/v1/admin/motoristas/${id}/aprovar`),
  suspender: (id: string) => enviar<Motorista>(`/v1/admin/motoristas/${id}/suspender`),
  /** Imagem da CNH ou do CRLV enviada pelo motorista. */
  fotoMotorista: (id: string, foto: FotoDocumento) => baixar(`/v1/admin/motoristas/${id}/documentos/${foto}`),
  empresas: () => chamar<Empresa[]>('/v1/admin/empresas'),
  cadastrarEmpresa: (nome: string, cnpj: string) => enviar<Empresa>('/v1/admin/empresas', { nome, cnpj }),
  ativarEmpresa: (id: string) => enviar<Empresa>(`/v1/admin/empresas/${id}/ativar`),
  desativarEmpresa: (id: string) => enviar<Empresa>(`/v1/admin/empresas/${id}/desativar`),
  funcionarios: (empresaId: string) => chamar<Funcionario[]>(`/v1/admin/empresas/${empresaId}/funcionarios`),
  cadastrarFuncionario: (empresaId: string, novoFuncionario: NovoFuncionario) =>
    enviar<Funcionario>(`/v1/admin/empresas/${empresaId}/funcionarios`, novoFuncionario),
  vincularFuncionario: (empresaId: string, cpf: string, dados: DadosDoVinculo = {}) =>
    enviar<Funcionario>(`/v1/admin/empresas/${empresaId}/funcionarios/vincular`, { cpf, ...dados }),
  /** Corridas faturadas e valor de cada empresa no período (sem período: mês atual). */
  resumoEmpresas: (periodo?: Periodo) => chamar<ResumoEmpresas>(`/v1/admin/empresas/corridas${consultaPeriodo(periodo)}`),
  /** Corridas da empresa no período, com totais por funcionário. */
  relatorioEmpresa: (empresaId: string, periodo?: Periodo, funcionarioId = '') =>
    chamar<RelatorioEmpresa>(`/v1/admin/empresas/${encodeURIComponent(empresaId)}/corridas${consultaPeriodo(periodo, funcionarioId)}`),
  /** Encerra o vínculo: o passageiro volta a ser comum e o histórico fica guardado. */
  desligarFuncionario: (vinculoId: string) => enviar<void>(`/v1/admin/vinculos/${vinculoId}/encerrar`),
};

function consultaPeriodo(periodo?: Periodo, funcionario = '') {
  const parametros = new URLSearchParams();
  if (periodo?.de) parametros.set('de', periodo.de);
  if (periodo?.ate) parametros.set('ate', periodo.ate);
  if (funcionario) parametros.set('funcionario', funcionario);
  const consulta = parametros.toString();
  return consulta ? `?${consulta}` : '';
}
