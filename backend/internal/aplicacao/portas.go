// Package aplicacao tem os casos de uso do VIEX. Eles orquestram as entidades
// do domínio e falam com o mundo de fora só pelas portas (interfaces) deste
// arquivo. Banco de dados, HTTP, gateway de cartão e Pix são adaptadores que
// implementam essas portas; nada aqui depende deles.
package aplicacao

import (
	"context"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
	"github.com/123JChaves/viex_app/backend/internal/dominio/tarifa"
)

// Repositórios: devolvem cópias; a mudança só vale depois de Salvar.
// Quando o registro não existe, Buscar devolve ErrNaoEncontrado.

type RepositorioCorridas interface {
	Buscar(ctx context.Context, id string) (corrida.Corrida, error)
	Salvar(ctx context.Context, corridaAtual corrida.Corrida) error
	OfertadaA(ctx context.Context, motoristaID string) (corrida.Corrida, bool, error)
	EmCursoDoMotorista(ctx context.Context, motoristaID string) (corrida.Corrida, bool, error)
	Recentes(ctx context.Context, limite int) ([]corrida.Corrida, error)
	CriadasDesde(ctx context.Context, inicio time.Time) ([]corrida.Corrida, error)
	ContarEmCurso(ctx context.Context) (int, error)
	// DaEmpresa: corridas faturadas para a empresa em [de, ate), mais novas
	// primeiro; só de um funcionário quando passageiroID não é vazio.
	DaEmpresa(ctx context.Context, empresaID string, de, ate time.Time, passageiroID string) ([]corrida.Corrida, error)
}

type RepositorioMotoristas interface {
	Buscar(ctx context.Context, id string) (motorista.Motorista, error)
	Salvar(ctx context.Context, motoristaAtual motorista.Motorista) error
	Listar(ctx context.Context) ([]motorista.Motorista, error)
	// CPFEmUso diz se outro motorista (id diferente de excetoID) já usa o CPF.
	CPFEmUso(ctx context.Context, cpf, excetoID string) (bool, error)
}

// Salvar devolve ErrCPFEmUso se o CPF já é de outro passageiro.
type RepositorioPassageiros interface {
	Buscar(ctx context.Context, id string) (passageiro.Passageiro, error)
	Salvar(ctx context.Context, passageiroAtual passageiro.Passageiro) error
	BuscarPorCPF(ctx context.Context, cpf string) (passageiro.Passageiro, error)
}

// RepositorioVinculos guarda a ligação passageiro-empresa, separada do
// cadastro pessoal. Salvar devolve ErrJaVinculado se o passageiro já tem
// outro vínculo ativo.
type RepositorioVinculos interface {
	Buscar(ctx context.Context, id string) (empresa.Vinculo, error)
	Salvar(ctx context.Context, vinculo empresa.Vinculo) error
	AtivoDoPassageiro(ctx context.Context, passageiroID string) (vinculo empresa.Vinculo, ok bool, err error)
	AtivosDaEmpresa(ctx context.Context, empresaID string) ([]empresa.Vinculo, error)
}

// RepositorioEmpresas guarda as empresas clientes. Salvar devolve
// ErrCNPJEmUso se o CNPJ já é de outra empresa.
type RepositorioEmpresas interface {
	Buscar(ctx context.Context, id string) (empresa.Empresa, error)
	Salvar(ctx context.Context, empresaAtual empresa.Empresa) error
	Listar(ctx context.Context) ([]empresa.Empresa, error)
}

// RepositorioContas guarda as contas de acesso. Criar devolve
// ErrTelefoneEmUso se o telefone já tem conta naquele papel.
// RepositorioTarifas guarda as tabelas de preço definidas no painel.
// ok é falso quando a tabela ainda não foi gravada (vale a provisória).
type RepositorioTarifas interface {
	Buscar(ctx context.Context, chave tarifa.Chave) (tabela tarifa.Tabela, ok bool, err error)
	Salvar(ctx context.Context, chave tarifa.Chave, tabela tarifa.Tabela) error
}

type RepositorioContas interface {
	BuscarPorTelefone(ctx context.Context, papel conta.Papel, telefone string) (conta.Conta, error)
	Criar(ctx context.Context, contaAtual conta.Conta) error
	Salvar(ctx context.Context, contaAtual conta.Conta) error
	ExistePapel(ctx context.Context, papel conta.Papel) (bool, error)
	BuscarPorDono(ctx context.Context, papel conta.Papel, donoID string) (conta.Conta, error)
}

// Senhas gera e confere o resumo (hash) das senhas. A senha em texto nunca é guardada.
type Senhas interface {
	Gerar(senha string) (string, error)
	Conferir(hash, senha string) bool
}

// Sessao é quem está usando o app, lida do token de acesso.
type Sessao struct {
	ContaID string
	Papel   conta.Papel
	DonoID  string // id do passageiro ou do motorista
	Nome    string
}

// Tokens emite e confere os tokens de acesso (JWT).
type Tokens interface {
	Emitir(sessao Sessao) (string, error)
	Ler(token string) (Sessao, error)
}

// Transacoes garante que um caso de uso leia e grave tudo de uma vez.
type Transacoes interface {
	Executar(ctx context.Context, funcao func(ctx context.Context) error) error
}

// Localizador guarda a posição dos motoristas online (hoje em memória,
// depois Redis GEO).
type Localizador interface {
	Atualizar(ctx context.Context, motoristaID string, ponto geo.Ponto) error
	Remover(ctx context.Context, motoristaID string) error
	// MaisProximos devolve os ids dentro do raio, do mais perto ao mais longe.
	MaisProximos(ctx context.Context, origem geo.Ponto, raioM float64) ([]string, error)
	// Posicao devolve a última posição do motorista; ok é falso se não houver.
	Posicao(ctx context.Context, motoristaID string) (ponto geo.Ponto, ok bool, err error)
}

// Arquivos guarda as fotos dos documentos (hoje em disco; depois um
// armazenamento de objetos). Só a API lê: nada fica público.
type Arquivos interface {
	Salvar(ctx context.Context, chave string, dados []byte) error
	Abrir(ctx context.Context, chave string) ([]byte, error)
}

// Sugestao é um endereço sugerido enquanto a pessoa digita.
type Sugestao struct {
	ID         string // usado para buscar o ponto exato (Detalhar)
	Principal  string // ex.: "Rua Harrison José Borges, 50"
	Secundario string // ex.: "Centro, Campo Mourão - PR"
}

// Endereco é um endereço com o ponto no mapa.
type Endereco struct {
	Texto string
	Ponto geo.Ponto
}

// Enderecos busca endereços (Google Places ou a lista de demonstração).
// sessao agrupa as buscas de um mesmo endereço, para o Google cobrar uma vez.
type Enderecos interface {
	Sugerir(ctx context.Context, texto string, perto geo.Ponto, sessao string) ([]Sugestao, error)
	Detalhar(ctx context.Context, id, sessao string) (Endereco, error)
	// DoPonto devolve o endereço de um ponto (ex.: onde o passageiro está).
	DoPonto(ctx context.Context, ponto geo.Ponto) (Endereco, error)
}

// Rotas calcula distância, duração e desenho de um trajeto (Google Routes,
// ou uma estimativa em linha reta quando não há chave do Google).
type Rotas interface {
	Calcular(ctx context.Context, origem, destino geo.Ponto) (corrida.Trajeto, error)
}

// GatewayCartao cobra um cartão já tokenizado. Deve devolver
// ErrCartaoRecusado ou ErrTokenInvalido quando for o caso.
type GatewayCartao interface {
	Cobrar(ctx context.Context, token string, valor int64, descricao string) (cobrancaID string, err error)
}

// CobrancaPix são os dados do QR Pix.
type CobrancaPix struct {
	Chave     string
	Nome      string
	Cidade    string
	Centavos  int64
	TxID      string
	Descricao string
}

// GeradorPix monta o "Pix Copia e Cola" (conteúdo do QR).
type GeradorPix interface {
	CopiaECola(cobrancaPix CobrancaPix) (string, error)
}

type Relogio interface{ Agora() time.Time }

type GeradorID interface{ Novo() string }
