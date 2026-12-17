// Package motorista é a entidade Motorista e as regras que ela garante:
// aprovação, ficar online, receber corrida, pontuação e carteira de créditos.
package motorista

import (
	"errors"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/carteira"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/cnh"
	"github.com/123JChaves/viex_app/backend/internal/dominio/cpf"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pontuacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
	"github.com/123JChaves/viex_app/backend/internal/dominio/veiculo"
)

var (
	ErrNaoAprovado = errors.New("motorista ainda não aprovado pela administração")
	ErrBloqueado   = errors.New("motorista bloqueado: pontuação abaixo de 70")
	ErrOffline     = errors.New("fique online para abrir uma corrida")
	ErrOcupado     = errors.New("termine a corrida atual antes de abrir outra")
	ErrSemCreditos = errors.New("créditos insuficientes para a taxa do VIEX: recarregue a carteira")
	ErrCategoria   = errors.New("a categoria do seu carro não atende esta chamada")
	ErrNomeVazio   = errors.New("informe o nome do motorista")

	ErrChavePixInvalida = errors.New("chave Pix inválida")

	ErrCadastroIncompleto = errors.New("cadastro incompleto: faltam dados ou fotos do motorista")
	ErrFotoDesconhecida   = errors.New("foto desconhecida: use cnh, crlv ou perfil")
)

// Foto é um documento enviado pelo motorista.
type Foto string

const (
	FotoCNH    Foto = "cnh"
	FotoCRLV   Foto = "crlv"
	FotoPerfil Foto = "perfil" // rosto do motorista, mostrado no app
)

// ParseFoto valida o tipo de documento recebido da API.
func ParseFoto(texto string) (Foto, error) {
	switch foto := Foto(texto); foto {
	case FotoCNH, FotoCRLV, FotoPerfil:
		return foto, nil
	}
	return "", ErrFotoDesconhecida
}

// Cadastro são os dados que a VIEX confere antes de aprovar o motorista.
type Cadastro struct {
	CPF     string
	Veiculo veiculo.Veiculo
	CNH     cnh.CNH
	// Chaves dos arquivos das fotos (vazias enquanto não enviadas).
	FotoCNH    string
	FotoCRLV   string
	FotoPerfil string
}

type Motorista struct {
	ID        string
	Nome      string
	Categoria categoria.Categoria
	Aprovado  bool
	Online    bool
	Ocupado   bool
	CriadoEm  time.Time
	ChavePix  string
	Carteira  carteira.Carteira
	Pontuacao pontuacao.Pontuacao
	Cadastro  Cadastro

	SomaNotas         int
	NumAvaliacoes     int
	CorridasFaturadas int
}

// Novo cadastra um motorista. Todo cadastro começa pendente de aprovação.
func Novo(id, nome string, categoriaAtual categoria.Categoria, agora time.Time) (Motorista, error) {
	nome, err := texto.Nome(nome)
	if err != nil {
		return Motorista{}, err
	}
	if nome == "" {
		return Motorista{}, ErrNomeVazio
	}
	return Motorista{ID: id, Nome: nome, Categoria: categoriaAtual, CriadoEm: agora, Pontuacao: pontuacao.Nova()}, nil
}

// Aprovar libera o motorista; só com o cadastro completo.
func (motorista *Motorista) Aprovar() error {
	if len(motorista.Pendencias()) > 0 {
		return ErrCadastroIncompleto
	}
	motorista.Aprovado = true
	return nil
}

// Pendencias lista o que falta no cadastro, em palavras para o painel e o app.
func (motorista Motorista) Pendencias() []string {
	cadastro := motorista.Cadastro
	var faltam []string
	if cadastro.CPF == "" {
		faltam = append(faltam, "CPF")
	}
	if cadastro.Veiculo.Placa == "" {
		faltam = append(faltam, "dados do veículo")
	}
	if cadastro.CNH.Numero == "" {
		faltam = append(faltam, "dados da CNH")
	}
	if cadastro.FotoCNH == "" {
		faltam = append(faltam, "foto da CNH")
	}
	if cadastro.FotoCRLV == "" {
		faltam = append(faltam, "foto do CRLV")
	}
	return faltam
}

// DadosDoCadastro é o que o motorista preenche no app.
type DadosDoCadastro struct {
	CPF                       string
	Placa, Marca, Modelo, Cor string
	Ano                       int
	CNHNumero, CNHCategoria   string
	CNHValidade               time.Time
	CNHEAR                    bool
}

// AtualizarCadastro valida e grava os dados. Se o motorista já estava
// aprovado e algo mudou, ele volta para a análise (sai do ar).
func (motorista *Motorista) AtualizarCadastro(dados DadosDoCadastro, agora time.Time) error {
	cpfLimpo, err := cpf.Normalizar(dados.CPF)
	if err != nil {
		return err
	}
	carro, err := veiculo.Novo(dados.Placa, dados.Marca, dados.Modelo, dados.Cor, dados.Ano, motorista.Categoria, agora.Year())
	if err != nil {
		return err
	}
	habilitacao, err := cnh.Nova(dados.CNHNumero, dados.CNHCategoria, dados.CNHValidade, dados.CNHEAR, agora)
	if err != nil {
		return err
	}
	novo := motorista.Cadastro
	novo.CPF, novo.Veiculo, novo.CNH = cpfLimpo, carro, habilitacao
	if novo != motorista.Cadastro {
		motorista.Cadastro = novo
		motorista.voltarParaAnalise()
	}
	return nil
}

// DefinirFoto guarda a chave do arquivo enviado; foto nova também volta para a análise.
func (motorista *Motorista) DefinirFoto(foto Foto, chave string) {
	switch foto {
	case FotoCNH:
		motorista.Cadastro.FotoCNH = chave
	case FotoCRLV:
		motorista.Cadastro.FotoCRLV = chave
	case FotoPerfil:
		// A foto do perfil não é documento: não tira a aprovação.
		motorista.Cadastro.FotoPerfil = chave
		return
	}
	motorista.voltarParaAnalise()
}

// voltarParaAnalise: dados novos precisam ser conferidos de novo pela VIEX.
// Durante uma corrida o motorista segue até o fim; só não recebe a próxima.
func (motorista *Motorista) voltarParaAnalise() {
	if motorista.Aprovado {
		motorista.Aprovado = false
		motorista.Online = false
	}
}

// Suspender tira a aprovação e o motorista sai do ar.
func (motorista *Motorista) Suspender() {
	motorista.Aprovado = false
	motorista.Online = false
}

// FicarOnline só é possível para quem está aprovado e não bloqueado.
func (motorista *Motorista) FicarOnline() error {
	if !motorista.Aprovado {
		return ErrNaoAprovado
	}
	if motorista.Pontuacao.Bloqueado() {
		return ErrBloqueado
	}
	motorista.Online = true
	return nil
}

func (motorista *Motorista) FicarOffline() { motorista.Online = false }

// PodeReceberCorrida reúne as condições para receber uma oferta. A categoria
// do motorista precisa atender a da corrida (premium também faz executivo e comum). Sem crédito
// para a taxa, o motorista não recebe corrida, seja qual for a forma de pagamento.
func (motorista Motorista) PodeReceberCorrida(categoriaAtual categoria.Categoria, taxa int64) bool {
	return motorista.Online && !motorista.Ocupado && motorista.Categoria.Atende(categoriaAtual) &&
		!motorista.Pontuacao.Bloqueado() && motorista.Carteira.Cobre(taxa)
}

// PodeAssumir diz por que o motorista não pode pegar uma chamada pendente (nil se pode).
func (motorista Motorista) PodeAssumir(categoriaAtual categoria.Categoria, taxa int64) error {
	switch {
	case !motorista.Aprovado:
		return ErrNaoAprovado
	case motorista.Pontuacao.Bloqueado():
		return ErrBloqueado
	case !motorista.Online:
		return ErrOffline
	case motorista.Ocupado:
		return ErrOcupado
	case !motorista.Categoria.Atende(categoriaAtual):
		return ErrCategoria
	case !motorista.Carteira.Cobre(taxa):
		return ErrSemCreditos
	}
	return nil
}

// AbrirCorridaDaRua ocupa o motorista na corrida que ele mesmo abriu
// (passageiro no carro). Precisa estar online, livre e com créditos para a taxa.
func (motorista *Motorista) AbrirCorridaDaRua(taxa int64) error {
	switch {
	case !motorista.Aprovado:
		return ErrNaoAprovado
	case motorista.Pontuacao.Bloqueado():
		return ErrBloqueado
	case !motorista.Online:
		return ErrOffline
	case motorista.Ocupado:
		return ErrOcupado
	case !motorista.Carteira.Cobre(taxa):
		return ErrSemCreditos
	}
	motorista.Ocupado = true
	return nil
}

// AceitarCorrida soma pontos e ocupa o motorista.
func (motorista *Motorista) AceitarCorrida() {
	motorista.Pontuacao.Aplicar(pontuacao.Aceitou)
	motorista.Ocupado = true
}

// RejeitarCorrida tira pontos; abaixo de 70 o motorista sai do ar.
func (motorista *Motorista) RejeitarCorrida() {
	motorista.Pontuacao.Aplicar(pontuacao.Rejeitou)
	motorista.sairDoArSeBloqueado()
}

// CancelarCorridaAceita tira 10 pontos e libera o motorista.
func (motorista *Motorista) CancelarCorridaAceita() {
	motorista.Pontuacao.Aplicar(pontuacao.CancelouAposAceitar)
	motorista.Ocupado = false
	motorista.sairDoArSeBloqueado()
}

// Liberar é usado quando o passageiro cancela a corrida.
func (motorista *Motorista) Liberar() { motorista.Ocupado = false }

// LiquidarCorrida movimenta os créditos ao fim da corrida:
//   - Pago na hora (Pix, dinheiro ou maquininha): o motorista já recebeu,
//     então a taxa sai dos créditos.
//   - Saldo VIEX ou faturada: o valor entra em créditos, já sem a taxa.
func (motorista *Motorista) LiquidarCorrida(corridaID string, forma pagamento.Forma, preco, taxa int64, agora time.Time) error {
	var err error
	switch forma {
	case pagamento.Faturada:
		err = motorista.Carteira.Creditar(carteira.CorridaFaturada, corridaID, preco-taxa, agora)
		if err == nil {
			motorista.CorridasFaturadas++
		}
	case pagamento.Saldo:
		err = motorista.Carteira.Creditar(carteira.CorridaPagaSaldo, corridaID, preco-taxa, agora)
	default:
		err = motorista.Carteira.Debitar(carteira.TaxaCorrida, corridaID, taxa, agora)
	}
	if err != nil {
		return err
	}
	motorista.Ocupado = false
	return nil
}

func (motorista *Motorista) ReceberAvaliacao(nota int) {
	motorista.SomaNotas += nota
	motorista.NumAvaliacoes++
}

func (motorista *Motorista) RecarregarCreditos(valor int64, agora time.Time) error {
	return motorista.Carteira.Creditar(carteira.Recarga, "", valor, agora)
}

// DefinirChavePix aceita CPF, telefone, e-mail ou chave aleatória (até 77
// caracteres, o maior tamanho de chave Pix), sem caracteres estranhos.
func (motorista *Motorista) DefinirChavePix(chave string) error {
	chaveLimpa, err := texto.Simples(chave, 77)
	if err != nil || chaveLimpa == "" {
		return ErrChavePixInvalida
	}
	motorista.ChavePix = chaveLimpa
	return nil
}

// Metas é o que a tela "Carteira e metas" mostra.
type Metas struct {
	Avaliacao         float64
	NumAvaliacoes     int
	CorridasFaturadas int
	Pontuacao         int
	Bloqueado         bool
	SaldoCreditos     int64
}

func (motorista Motorista) Metas() Metas {
	var media float64
	if motorista.NumAvaliacoes > 0 {
		media = float64(motorista.SomaNotas) / float64(motorista.NumAvaliacoes)
	}
	return Metas{
		Avaliacao:         media,
		NumAvaliacoes:     motorista.NumAvaliacoes,
		CorridasFaturadas: motorista.CorridasFaturadas,
		Pontuacao:         motorista.Pontuacao.Pontos,
		Bloqueado:         motorista.Pontuacao.Bloqueado(),
		SaldoCreditos:     motorista.Carteira.Saldo,
	}
}

// Copia devolve um motorista independente (para repositórios e leituras).
func (motorista Motorista) Copia() Motorista {
	motorista.Carteira = motorista.Carteira.Copia()
	return motorista
}

func (motorista *Motorista) sairDoArSeBloqueado() {
	if motorista.Pontuacao.Bloqueado() {
		motorista.Online = false
	}
}
