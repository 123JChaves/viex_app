// Regras puras da administração (sem React e sem rede), testadas à parte.
import { CATEGORIAS, type Corrida, type FormaPagamento, type MotoristaComMetas } from '@viex/dominio';

export type FiltroMotoristas = 'todos' | 'pendentes' | 'aprovados' | 'online' | 'bloqueados';

export const FILTROS_MOTORISTAS: { filtro: FiltroMotoristas; nome: string }[] = [
  { filtro: 'todos', nome: 'Todos' },
  { filtro: 'pendentes', nome: 'Para aprovar' },
  { filtro: 'aprovados', nome: 'Aprovados' },
  { filtro: 'online', nome: 'Online' },
  { filtro: 'bloqueados', nome: 'Bloqueados' },
];

export function passaNoFiltro(m: MotoristaComMetas, f: FiltroMotoristas) {
  switch (f) {
    case 'pendentes': return !m.aprovado;
    case 'aprovados': return m.aprovado;
    case 'online': return m.online;
    case 'bloqueados': return m.metas.bloqueado;
    default: return true;
  }
}

const FORMAS_RELATORIO: FormaPagamento[] = ['pix_motorista', 'dinheiro', 'debito', 'credito', 'saldo', 'faturada'];

/** Quantas corridas por forma de pagamento. */
export function corridasPorForma(corridas: Corrida[]) {
  return FORMAS_RELATORIO.map((forma) => ({ forma, quantidade: corridas.filter((c) => c.formaPagamento === forma).length }));
}

/** Faturamento das corridas finalizadas por categoria, em centavos. */
export function faturamentoPorCategoria(corridas: Corrida[]) {
  const finalizadas = corridas.filter((c) => c.status === 'finalizada');
  return CATEGORIAS.map((categoria) => ({
    categoria,
    valor: finalizadas.filter((c) => c.categoria === categoria).reduce((s, c) => s + c.preco, 0),
  }));
}
