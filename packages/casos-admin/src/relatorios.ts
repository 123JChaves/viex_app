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

export function passaNoFiltro(motorista: MotoristaComMetas, filtro: FiltroMotoristas) {
  switch (filtro) {
    case 'pendentes': return !motorista.aprovado;
    case 'aprovados': return motorista.aprovado;
    case 'online': return motorista.online;
    case 'bloqueados': return motorista.metas.bloqueado;
    default: return true;
  }
}

const FORMAS_RELATORIO: FormaPagamento[] = ['pix_motorista', 'dinheiro', 'debito', 'credito', 'saldo', 'faturada'];

/** Quantas corridas por forma de pagamento. */
export function corridasPorForma(corridas: Corrida[]) {
  return FORMAS_RELATORIO.map((forma) => ({ forma, quantidade: corridas.filter((corrida) => corrida.formaPagamento === forma).length }));
}

/** Faturamento das corridas finalizadas por categoria, em centavos. */
export function faturamentoPorCategoria(corridas: Corrida[]) {
  const finalizadas = corridas.filter((corrida) => corrida.status === 'finalizada');
  return CATEGORIAS.map((categoria) => ({
    categoria,
    valor: finalizadas.filter((corrida) => corrida.categoria === categoria).reduce((soma, corrida) => soma + corrida.preco, 0),
  }));
}
