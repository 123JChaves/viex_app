// Entidades do VIEX como os apps as enxergam (o contrato JSON da API).
// Valores em dinheiro sempre em centavos.

export type Categoria = 'comum' | 'executivo' | 'premium';
export type Ponto = { lat: number; lng: number };

export type FormaPagamento = 'pix_motorista' | 'dinheiro' | 'debito' | 'credito' | 'saldo' | 'faturada';

export type StatusCorrida = 'procurando' | 'sem_motorista' | 'aceita' | 'em_andamento' | 'finalizada' | 'cancelada';

/** polilinha: desenho da rota ("encoded polyline" do Google); vazia na estimativa em linha reta. */
export type Estimativa = { categoria: Categoria; distanciaM: number; duracaoS: number; polilinha?: string; preco: number };

/** Endereço sugerido enquanto a pessoa digita; o id busca o ponto exato. */
export type SugestaoEndereco = { id: string; principal: string; secundario: string };

export type Endereco = { texto: string; ponto: Ponto };

export type Corrida = {
  id: string;
  passageiroId: string;
  categoria: Categoria;
  origem: Ponto;
  destino: Ponto;
  distanciaM: number;
  duracaoS: number;
  polilinha?: string;
  preco: number;
  taxa: number;
  faturada: boolean;
  /** Empresa que paga, quando a corrida é faturada. */
  empresaId?: string;
  /** Endereço em texto, como o passageiro viu no app. */
  enderecoOrigem?: string;
  enderecoDestino?: string;
  formaPagamento: FormaPagamento;
  status: StatusCorrida;
  ofertadaA?: string;
  motoristaId?: string;
  nota?: number;
  criadaEm: string;
  /** Paradas no caminho, na ordem (até 3). */
  paradas?: Parada[];
  /** Passageiros no carro (1 a 4), nas corridas abertas pelo motorista. */
  passageiros?: number;
  /** O motorista abriu a corrida (bandeira), com o passageiro no carro. */
  daRua?: boolean;
};

export type Parada = { ponto: Ponto; endereco?: string };

/** O que o motorista envia ao abrir a corrida com o passageiro no carro. */
export type PedidoCorridaDaRua = {
  origem: Ponto;
  destino: Ponto;
  paradas: Parada[];
  passageiros: number;
  formaPagamento: FormaPagamento;
  enderecoOrigem?: string;
  enderecoDestino?: string;
};

export type Lancamento = { tipo: string; valor: number; corridaId?: string; em: string };
export type Carteira = { saldo: number; lancamentos: Lancamento[] | null };

export type Metas = {
  avaliacao: number;
  numAvaliacoes: number;
  corridasFaturadas: number;
  pontuacao: number;
  bloqueado: boolean;
  saldoCreditos: number;
};

export type Motorista = {
  id: string;
  nome: string;
  categoria: Categoria;
  aprovado: boolean;
  online: boolean;
  ocupado: boolean;
  criadoEm: string;
  chavePix?: string;
  carteira: Carteira;
  pontuacao: { pontos: number };
  cadastro: CadastroMotorista;
  /** O que falta para a VIEX poder aprovar; vazio = cadastro completo. */
  pendencias: string[];
};

/** Foto enviada pelo motorista: documentos (cnh, crlv) ou o rosto (perfil). */
export type FotoDocumento = 'cnh' | 'crlv' | 'perfil';

/** Cadastro como a API devolve (só para o próprio motorista e o admin). */
export type CadastroMotorista = {
  cpf: string;
  placa: string;
  marca: string;
  modelo: string;
  cor: string;
  ano?: number;
  cnhNumero: string;
  cnhCategoria: string;
  /** AAAA-MM-DD */
  cnhValidade?: string;
  cnhEar: boolean;
  temFotoCnh: boolean;
  temFotoCrlv: boolean;
  temFotoPerfil: boolean;
};

/** O que o motorista preenche no app. cnhValidade: DD/MM/AAAA ou AAAA-MM-DD. */
export type DadosCadastro = {
  cpf: string;
  placa: string;
  marca: string;
  modelo: string;
  cor: string;
  ano: number;
  cnhNumero: string;
  cnhCategoria: string;
  cnhValidade: string;
  cnhEar: boolean;
};
export type MotoristaComMetas = Motorista & { metas: Metas };

export type CartaoPagamento = { id: string; bandeira: string; final: string };
export type Passageiro = { id: string; carteira: Carteira; cartoes: CartaoPagamento[] };
export type Recarga = { cobrado: number; custoCartao: number; creditado: number; cobrancaId?: string; saldo: number };

export type Empresa = { id: string; nome: string; cnpj: string; ativa: boolean; criadaEm: string };

/**
 * Vínculo ativo de um passageiro com uma empresa. O CPF vem mascarado
 * (***.***.***-25). Desligar encerra o vínculo pelo vinculoId.
 */
export type Funcionario = {
  vinculoId: string;
  id: string;
  nome: string;
  telefone: string;
  cpf: string;
  matricula: string;
  centroCusto: string;
  desde: string;
};

/** Dados que a empresa usa; ambos opcionais. */
export type DadosDoVinculo = { matricula?: string; centroCusto?: string };

export type NovoFuncionario = { nome: string; telefone: string; cpf: string; senha: string } & DadosDoVinculo;

/** Cada categoria tem sua tabela de preço; "empresas" vale nas corridas faturadas. */
export type ChaveTarifa = Categoria | 'empresas';

/** km_minuto: bandeirada + km + minuto. faixas: preço fixo por distância, sem minutos. */
export type ModoTarifa = 'km_minuto' | 'faixas';

/** Preço fixo até ateMetros. Na última faixa ateMetros é 0: "acima da anterior". */
export type FaixaTarifa = { ateMetros: number; preco: number };

/** Valores em centavos e distâncias em metros. */
export type TabelaTarifa = {
  modo: ModoTarifa;
  bandeirada: number;
  porKm: number;
  porMinuto: number;
  tarifaMinima: number;
  /** Corridas até esta distância pagam a tarifa mínima (0 = desligado). */
  minimaAteMetros: number;
  faixas: FaixaTarifa[];
};

/** Tabela em uso; taxaBP em pontos-base (1500 = 15%). provisoria: o painel ainda não gravou. */
export type Tarifa = TabelaTarifa & { chave: ChaveTarifa; taxaBP: number; provisoria: boolean };

export type Resumo = {
  corridasHoje: number;
  corridasEmCurso: number;
  motoristasOnline: number;
  faturamentoHoje: number;
  taxasHoje: number;
  aprovacoesPendentes: number;
};

/** Totais de corridas faturadas. O valor conta só as finalizadas (as que a empresa paga). */
export type TotaisCorridas = { corridas: number; finalizadas: number; canceladas: number; valor: number };

/** Período do relatório, em dias (AAAA-MM-DD); os dois dias entram. */
export type Periodo = { de: string; ate: string };

export type ResumoEmpresa = TotaisCorridas & { empresaId: string; nome: string; ativa: boolean };
export type ResumoEmpresas = { periodo: Periodo; empresas: ResumoEmpresa[] };

export type FuncionarioNoRelatorio = TotaisCorridas & { id: string; nome: string };
export type CorridaDaEmpresa = Corrida & { funcionario: string };

export type RelatorioEmpresa = {
  empresa: Empresa;
  periodo: Periodo;
  totais: TotaisCorridas;
  porFuncionario: FuncionarioNoRelatorio[];
  corridas: CorridaDaEmpresa[];
};
