// Textos que o usuário vê para cada valor do domínio.
import type { Categoria, ChaveTarifa, FormaPagamento, StatusCorrida } from './tipos';

export const nomeCategoria = (categoria: Categoria) => categoria[0].toUpperCase() + categoria.slice(1);

export const nomeTabelaTarifa = (chave: ChaveTarifa) => (chave === 'empresas' ? 'Empresas' : nomeCategoria(chave));

export const descricaoCategoria: Record<Categoria, string> = {
  comum: 'Carro econômico, menor preço',
  executivo: 'Sedã completo, 4 portas',
  premium: 'Até 5 anos, banco de couro',
};

export const nomeFormaPagamento: Record<FormaPagamento, string> = {
  pix_motorista: 'Pix ao motorista',
  dinheiro: 'Dinheiro',
  debito: 'Cartão de débito',
  credito: 'Cartão de crédito',
  saldo: 'Saldo VIEX',
  faturada: 'Faturada (empresa)',
};

/** Como o passageiro paga, explicado na hora de escolher. */
export const explicacaoFormaPagamento: Record<FormaPagamento, string> = {
  pix_motorista: 'No fim da corrida dá para pagar por QR code. O Pix vai direto para a conta do motorista.',
  dinheiro: 'Pague em dinheiro ao motorista no fim da corrida.',
  debito: 'Pague na maquininha do motorista. Não precisa cadastrar o cartão.',
  credito: 'Pague na maquininha do motorista. Não precisa cadastrar o cartão.',
  saldo: 'O valor sai do seu saldo VIEX, recarregado com cartão de crédito.',
  faturada: 'A empresa paga a corrida depois.',
};

export const textoStatus: Record<StatusCorrida, string> = {
  procurando: 'Procurando motorista',
  sem_motorista: 'Sem motorista',
  aceita: 'Motorista a caminho',
  em_andamento: 'Em viagem',
  finalizada: 'Finalizada',
  cancelada: 'Cancelada',
};

/** Saudação conforme a hora do dia. */
export function saudacao(hora: number) {
  return hora < 12 ? 'Bom dia' : hora < 18 ? 'Boa tarde' : 'Boa noite';
}
