// Casos de uso da administração. Não dependem de tela: o app do admin no
// celular (React Native) e o painel web (React DOM) usam os mesmos.
import { useCallback, useMemo, useState } from 'react';
import { admin, useAcao, useConsulta } from '@viex/api';
import type { Categoria, FormaPagamento, StatusCorrida } from '@viex/dominio';
import { corridasPorForma, faturamentoPorCategoria, passaNoFiltro, type FiltroMotoristas } from './relatorios';

export * from './relatorios';

/** O admin acompanha ao vivo. */
export const INTERVALO_ADMIN_MS = 5000;

const buscarResumo = () => admin.resumo();
const buscarMotoristas = () => admin.motoristas();
const buscarCorridas = () => admin.corridas();
const buscarTarifas = () => admin.tarifas();

/** Tarifas em uso por categoria (mudam pouco: sem atualização automática). */
export function useTarifas() {
  return useConsulta(buscarTarifas);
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
    const q = busca.trim().toLowerCase();
    return todos.filter((m) => passaNoFiltro(m, filtro) && (!q || m.nome.toLowerCase().includes(q)));
  }, [todos, filtro, busca]);

  const quantos = useCallback((f: FiltroMotoristas) => todos.filter((m) => passaNoFiltro(m, f)).length, [todos]);

  const agir = async (id: string, f: (id: string) => Promise<unknown>) => {
    setEmAcao(id);
    await acao.executar(() => f(id));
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
    () => (consulta.dados ?? []).filter((c) =>
      (!filtros.status || c.status === filtros.status) &&
      (!filtros.categoria || c.categoria === filtros.categoria) &&
      (!filtros.forma || c.formaPagamento === filtros.forma)),
    [consulta.dados, filtros],
  );
  const finalizadas = lista.filter((c) => c.status === 'finalizada');

  return {
    carregado: consulta.dados !== null,
    todas: consulta.dados ?? [],
    lista,
    filtros,
    filtrar: (f: Partial<FiltrosCorridas>) => setFiltros((atual) => ({ ...atual, ...f })),
    totais: {
      finalizadas: finalizadas.length,
      valor: finalizadas.reduce((s, c) => s + c.preco, 0),
      taxas: finalizadas.reduce((s, c) => s + c.taxa, 0),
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
    temFinalizadas: lista.some((c) => c.status === 'finalizada'),
    porForma: corridasPorForma(lista),
    porCategoria: faturamentoPorCategoria(lista),
    pendentes: (motoristas.dados ?? []).filter((m) => !m.aprovado).slice(0, 5),
    ultimas: lista.slice(0, 5),
    aprovar: async (id: string) => {
      await acao.executar(() => admin.aprovar(id));
      await Promise.all([motoristas.recarregar(), resumo.recarregar()]);
    },
  };
}
