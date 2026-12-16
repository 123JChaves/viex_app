// Casos de uso da administração. Não dependem de tela: o app do admin no
// celular (React Native) e o painel web (React DOM) usam os mesmos.
import { useCallback, useEffect, useMemo, useState } from 'react';
import { admin, useAcao, useConsulta } from '@viex/api';
import type { Categoria, ChaveTarifa, DadosDoVinculo, TabelaTarifa, FormaPagamento, Funcionario, NovoFuncionario, Periodo, StatusCorrida } from '@viex/dominio';
import { corridasPorForma, faturamentoPorCategoria, passaNoFiltro, type FiltroMotoristas } from './relatorios';

export * from './relatorios';

/** O admin acompanha ao vivo. */
export const INTERVALO_ADMIN_MS = 5000;

const buscarResumo = () => admin.resumo();
const buscarMotoristas = () => admin.motoristas();
const buscarCorridas = () => admin.corridas();
const buscarTarifas = () => admin.tarifas();
const buscarEmpresas = () => admin.empresas();

/** Tarifas em uso (mudam pouco: sem atualização automática) e gravação pelo painel. */
export function useTarifas() {
  const consulta = useConsulta(buscarTarifas);
  const acao = useAcao();
  const salvar = async (chave: ChaveTarifa, tabela: TabelaTarifa) => {
    const gravada = await acao.executar(() => admin.definirTarifa(chave, tabela));
    if (gravada) await consulta.recarregar();
    return Boolean(gravada);
  };
  return { ...consulta, salvar, salvando: acao.ocupado, erroAoSalvar: acao.erro };
}

/** Números do dia. */
export function useResumo(intervaloMs = INTERVALO_ADMIN_MS) {
  return useConsulta(buscarResumo, intervaloMs);
}

/** Lista de motoristas com filtro, busca por nome, aprovar e suspender. */
export function useMotoristasAdmin(filtroInicial: FiltroMotoristas = 'todos') {
  const consulta = useConsulta(buscarMotoristas, INTERVALO_ADMIN_MS);
  const [filtro, setFiltro] = useState(filtroInicial);
  const [busca, setBusca] = useState('');
  const [emAcao, setEmAcao] = useState<string | null>(null);
  const acao = useAcao();
  const todos = consulta.dados ?? [];

  const lista = useMemo(() => {
    const termo = busca.trim().toLowerCase();
    return todos.filter((motorista) => passaNoFiltro(motorista, filtro) && (!termo || motorista.nome.toLowerCase().includes(termo)));
  }, [todos, filtro, busca]);

  const quantos = useCallback((filtro: FiltroMotoristas) => todos.filter((motorista) => passaNoFiltro(motorista, filtro)).length, [todos]);

  const agir = async (id: string, tarefa: (id: string) => Promise<unknown>) => {
    setEmAcao(id);
    await acao.executar(() => tarefa(id));
    setEmAcao(null);
    await consulta.recarregar();
  };

  return {
    carregado: consulta.dados !== null,
    lista, quantos,
    filtro, setFiltro,
    busca, setBusca,
    emAcao,
    aprovar: (id: string) => agir(id, admin.aprovar),
    suspender: (id: string) => agir(id, admin.suspender),
    atualizadoEm: consulta.atualizadoEm,
    erro: acao.erro ?? consulta.erro,
  };
}

export type FiltrosCorridas = { status: StatusCorrida | ''; categoria: Categoria | ''; forma: FormaPagamento | '' };

/** Últimas corridas, com filtros e totais das finalizadas. */
export function useCorridasAdmin() {
  const consulta = useConsulta(buscarCorridas, INTERVALO_ADMIN_MS);
  const [filtros, setFiltros] = useState<FiltrosCorridas>({ status: '', categoria: '', forma: '' });

  const lista = useMemo(
    () => (consulta.dados ?? []).filter((corrida) =>
      (!filtros.status || corrida.status === filtros.status) &&
      (!filtros.categoria || corrida.categoria === filtros.categoria) &&
      (!filtros.forma || corrida.formaPagamento === filtros.forma)),
    [consulta.dados, filtros],
  );
  const finalizadas = lista.filter((corrida) => corrida.status === 'finalizada');

  return {
    carregado: consulta.dados !== null,
    todas: consulta.dados ?? [],
    lista,
    filtros,
    filtrar: (mudancas: Partial<FiltrosCorridas>) => setFiltros((atual) => ({ ...atual, ...mudancas })),
    totais: {
      finalizadas: finalizadas.length,
      valor: finalizadas.reduce((soma, corrida) => soma + corrida.preco, 0),
      taxas: finalizadas.reduce((soma, corrida) => soma + corrida.taxa, 0),
    },
    atualizadoEm: consulta.atualizadoEm,
    erro: consulta.erro,
  };
}

/** Cadastros esperando aprovação, para o contador do menu. */
export function usePendentes() {
  return useResumo(10000).dados?.aprovacoesPendentes ?? 0;
}

/** Tudo o que a visão geral mostra: números do dia, gráficos, pendências e últimas corridas. */
export function useVisaoGeral() {
  const resumo = useResumo();
  const corridas = useConsulta(buscarCorridas, INTERVALO_ADMIN_MS);
  const motoristas = useConsulta(buscarMotoristas, INTERVALO_ADMIN_MS);
  const acao = useAcao();
  const lista = corridas.dados ?? [];

  return {
    resumo: resumo.dados,
    atualizadoEm: resumo.atualizadoEm,
    erro: acao.erro ?? resumo.erro,
    temCorridas: lista.length > 0,
    temFinalizadas: lista.some((corrida) => corrida.status === 'finalizada'),
    porForma: corridasPorForma(lista),
    porCategoria: faturamentoPorCategoria(lista),
    pendentes: (motoristas.dados ?? []).filter((motorista) => !motorista.aprovado).slice(0, 5),
    ultimas: lista.slice(0, 5),
    aprovar: async (id: string) => {
      await acao.executar(() => admin.aprovar(id));
      await Promise.all([motoristas.recarregar(), resumo.recarregar()]);
    },
  };
}

/**
 * Empresas clientes e os funcionários da empresa escolhida: cadastrar empresa,
 * ativar/desativar, cadastrar funcionário novo, ligar passageiro pelo CPF e desligar
 * (encerra o vínculo; o histórico fica guardado).
 * As ações devolvem true quando deram certo (para a tela limpar o formulário).
 */
export function useEmpresasAdmin() {
  const empresas = useConsulta(buscarEmpresas);
  const acao = useAcao();
  const [escolhida, setEscolhida] = useState<string | null>(null);
  const [funcionarios, setFuncionarios] = useState<Funcionario[] | null>(null);
  const lista = empresas.dados ?? [];
  const empresa = lista.find((empresa) => empresa.id === escolhida) ?? null;

  const carregarFuncionarios = useCallback(async (id: string) => {
    const encontrados = await acao.executar(() => admin.funcionarios(id));
    setFuncionarios(encontrados ?? []);
  }, [acao.executar]);

  useEffect(() => {
    setFuncionarios(null);
    if (escolhida) void carregarFuncionarios(escolhida);
  }, [escolhida, carregarFuncionarios]);

  const deuCerto = (resultado: unknown) => resultado !== undefined;

  return {
    carregado: empresas.dados !== null,
    lista,
    empresa,
    escolher: setEscolhida,
    funcionarios,
    ocupado: acao.ocupado,
    erro: acao.erro ?? empresas.erro,
    cadastrarEmpresa: async (nome: string, cnpj: string) => {
      const criada = await acao.executar(() => admin.cadastrarEmpresa(nome, cnpj));
      await empresas.recarregar();
      if (criada) setEscolhida(criada.id);
      return deuCerto(criada);
    },
    alternarAtiva: async (id: string, ativa: boolean) => {
      await acao.executar(() => (ativa ? admin.desativarEmpresa(id) : admin.ativarEmpresa(id)));
      await empresas.recarregar();
    },
    cadastrarFuncionario: async (novoFuncionario: NovoFuncionario) => {
      if (!escolhida) return false;
      const funcionario = await acao.executar(() => admin.cadastrarFuncionario(escolhida, novoFuncionario));
      await carregarFuncionarios(escolhida);
      return deuCerto(funcionario);
    },
    vincularPorCpf: async (cpf: string, dados: DadosDoVinculo = {}) => {
      if (!escolhida) return false;
      const funcionario = await acao.executar(() => admin.vincularFuncionario(escolhida, cpf, dados));
      await carregarFuncionarios(escolhida);
      return deuCerto(funcionario);
    },
    desligar: async (vinculoId: string) => {
      if (!escolhida) return;
      await acao.executar(() => admin.desligarFuncionario(vinculoId));
      await carregarFuncionarios(escolhida);
    },
  };
}

/** Do dia 1 do mês atual até hoje, no relógio do computador. */
export function periodoDoMes(hoje = new Date()): Periodo {
  const dia = (data: Date) =>
    `${data.getFullYear()}-${String(data.getMonth() + 1).padStart(2, '0')}-${String(data.getDate()).padStart(2, '0')}`;
  return { de: dia(new Date(hoje.getFullYear(), hoje.getMonth(), 1)), ate: dia(hoje) };
}

/** Corridas faturadas e valor de cada empresa no mês atual (para a lista de empresas). */
export function useResumoEmpresas() {
  const [periodo] = useState(periodoDoMes);
  const buscar = useCallback(() => admin.resumoEmpresas(periodo), [periodo]);
  const consulta = useConsulta(buscar);
  const porEmpresa = useMemo(
    () => new Map((consulta.dados?.empresas ?? []).map((resumoEmpresa) => [resumoEmpresa.empresaId, resumoEmpresa])),
    [consulta.dados],
  );
  return { periodo, porEmpresa, recarregar: consulta.recarregar };
}

/**
 * Relatório de corridas de uma empresa: filtro por período e por funcionário,
 * totais, totais por funcionário e a lista de corridas com os endereços.
 */
export function useRelatorioEmpresa(empresaId: string) {
  const [periodo, setPeriodo] = useState<Periodo>(periodoDoMes);
  const [funcionario, setFuncionario] = useState('');
  const buscar = useCallback(
    () => admin.relatorioEmpresa(empresaId, periodo, funcionario),
    [empresaId, periodo, funcionario],
  );
  const consulta = useConsulta(buscar);
  return {
    carregado: consulta.dados !== null,
    relatorio: consulta.dados,
    periodo,
    mudarPeriodo: (mudancas: Partial<Periodo>) => setPeriodo((atual) => ({ ...atual, ...mudancas })),
    funcionario,
    setFuncionario,
    erro: consulta.erro,
  };
}
