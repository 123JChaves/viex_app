// Package corrida é a entidade Corrida e a sua máquina de estados:
//
//	procurando ─┬─> aceita ──> em_andamento ──> finalizada
//	            └─> sem_motorista
//	(procurando, sem_motorista e aceita podem ser canceladas pelo passageiro)
package corrida

import (
	"errors"
	"slices"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

type Status string

const (
	Procurando   Status = "procurando"
	SemMotorista Status = "sem_motorista"
	Aceita       Status = "aceita"
	EmAndamento  Status = "em_andamento"
	Finalizada   Status = "finalizada"
	Cancelada    Status = "cancelada"
)

var (
	ErrTransicaoInvalida     = errors.New("ação não permitida no status atual da corrida")
	ErrNaoOfertada           = errors.New("esta corrida não foi oferecida a este motorista")
	ErrNotaInvalida          = errors.New("nota deve ser de 1 a 5")
	ErrDinheiroNaoPermitido  = errors.New("esta corrida não pode passar para dinheiro")
	ErrParadas               = errors.New("a corrida aceita no máximo 3 paradas")
	ErrLotacao               = errors.New("o carro leva de 1 a 4 passageiros")
	ErrPagamentoDaRua        = errors.New("na corrida aberta pelo motorista o passageiro paga na hora: Pix, dinheiro, débito ou crédito")
	ErrPendenciaIndisponivel = errors.New("esta chamada não está mais disponível")
)

// MaxParadas e MaxPassageiros valem para a corrida aberta pelo motorista.
const (
	MaxParadas     = 3
	MaxPassageiros = 4
)

// Parada é um ponto no meio do caminho, entre a origem e o destino.
type Parada struct {
	Ponto    geo.Ponto
	Endereco string
}

// Trajeto é o resultado do cálculo de rota.
type Trajeto struct {
	Origem     geo.Ponto
	Destino    geo.Ponto
	DistanciaM int64
	DuracaoS   int64
	// Polilinha é o desenho da rota no formato "encoded polyline" do Google
	// (vazia quando a rota é estimada em linha reta).
	Polilinha string
}

type Corrida struct {
	ID           string
	PassageiroID string
	Categoria    categoria.Categoria
	Trajeto      Trajeto
	Preco        int64
	Taxa         int64
	Pagamento    pagamento.Forma
	// EmpresaID é a empresa que paga, nas corridas faturadas.
	EmpresaID string
	// Endereços em texto, como o passageiro escolheu (podem vir vazios).
	EnderecoOrigem  string
	EnderecoDestino string
	Status          Status
	OfertadaA       string
	// OfertadaEm: quando a oferta atual chegou ao motorista (para o prazo de resposta).
	OfertadaEm   time.Time
	MotoristaID  string
	Nota         int
	CriadaEm     time.Time
	RejeitadaPor []string
	// Paradas no caminho, na ordem (até 3).
	Paradas []Parada
	// Passageiros no carro (1 a 4). Zero nas corridas antigas.
	Passageiros int
	// DaRua: o motorista abriu a corrida (bandeira) com o passageiro no carro,
	// sem pedido pelo app. Não tem conta de passageiro.
	DaRua bool
}

// Nova cria a corrida procurando motorista.
func Nova(id, passageiroID string, categoriaAtual categoria.Categoria, trajeto Trajeto, preco, taxa int64, forma pagamento.Forma, agora time.Time) Corrida {
	return Corrida{
		ID: id, PassageiroID: passageiroID, Categoria: categoriaAtual, Trajeto: trajeto,
		Preco: preco, Taxa: taxa, Pagamento: forma, Status: Procurando, CriadaEm: agora,
	}
}

// NovaDaRua cria a corrida aberta pelo motorista, já em andamento: o
// passageiro está no carro e paga na hora.
func NovaDaRua(id, motoristaID string, categoriaAtual categoria.Categoria, trajeto Trajeto, paradas []Parada, passageiros int, preco, taxa int64, forma pagamento.Forma, agora time.Time) (Corrida, error) {
	if len(paradas) > MaxParadas {
		return Corrida{}, ErrParadas
	}
	if passageiros < 1 || passageiros > MaxPassageiros {
		return Corrida{}, ErrLotacao
	}
	if !forma.PagaNaHoraAoMotorista() {
		return Corrida{}, ErrPagamentoDaRua
	}
	limpas := make([]Parada, 0, len(paradas))
	for _, parada := range paradas {
		endereco, err := texto.Simples(parada.Endereco, 200)
		if err != nil {
			return Corrida{}, err
		}
		limpas = append(limpas, Parada{Ponto: parada.Ponto, Endereco: endereco})
	}
	return Corrida{
		ID: id, MotoristaID: motoristaID, Categoria: categoriaAtual, Trajeto: trajeto, Paradas: limpas, Passageiros: passageiros,
		Preco: preco, Taxa: taxa, Pagamento: forma, Status: EmAndamento, CriadaEm: agora, DaRua: true,
	}, nil
}

// JuntarTrechos soma os trechos origem → paradas → destino num trajeto só.
// O desenho só é juntado se todos os trechos tiverem desenho.
func JuntarTrechos(trechos []Trajeto) Trajeto {
	if len(trechos) == 0 {
		return Trajeto{}
	}
	total := Trajeto{Origem: trechos[0].Origem, Destino: trechos[len(trechos)-1].Destino}
	pontos := []geo.Ponto{}
	comDesenho := true
	for _, trecho := range trechos {
		total.DistanciaM += trecho.DistanciaM
		total.DuracaoS += trecho.DuracaoS
		if !comDesenho || trecho.Polilinha == "" {
			comDesenho = false
			continue
		}
		pedaco, err := geo.DecodificarPolilinha(trecho.Polilinha)
		if err != nil {
			comDesenho = false
			continue
		}
		if len(pontos) > 0 && len(pedaco) > 0 && pontos[len(pontos)-1] == pedaco[0] {
			pedaco = pedaco[1:]
		}
		pontos = append(pontos, pedaco...)
	}
	if comDesenho {
		total.Polilinha = geo.CodificarPolilinha(pontos)
	}
	return total
}

// TaxaVIEX calcula a taxa do VIEX sobre o preço, em pontos-base (1500 = 15%).
func TaxaVIEX(preco, pontosBase int64) int64 { return preco * pontosBase / 10000 }

// OfertarPara registra a oferta ao motorista escolhido pelo despacho.
func (corrida *Corrida) OfertarPara(motoristaID string, agora time.Time) {
	corrida.OfertadaA, corrida.OfertadaEm = motoristaID, agora
	corrida.Status = Procurando
}

// OfertaVencida diz se o motorista deixou a oferta sem resposta além do prazo.
func (corrida Corrida) OfertaVencida(agora time.Time, prazo time.Duration) bool {
	return corrida.Status == Procurando && corrida.OfertadaA != "" && !corrida.OfertadaEm.IsZero() && agora.Sub(corrida.OfertadaEm) > prazo
}

// DeixarPassar: o motorista não respondeu a tempo. A chamada vai para as
// pendências dele (sem perder pontos) e o despacho oferece ao próximo.
func (corrida *Corrida) DeixarPassar(motoristaID string) error {
	return corrida.Rejeitar(motoristaID)
}

// PendenteDe diz se a chamada passou pelo motorista, ele não a assumiu, ela
// ainda está sem motorista e foi feita há no máximo validade.
func (corrida Corrida) PendenteDe(motoristaID string, agora time.Time, validade time.Duration) bool {
	semMotorista := corrida.Status == SemMotorista || (corrida.Status == Procurando && corrida.OfertadaA != motoristaID)
	return semMotorista && corrida.FoiRejeitadaPor(motoristaID) && agora.Sub(corrida.CriadaEm) <= validade
}

// AssumirPendente: o motorista pega uma chamada das pendências dele.
func (corrida *Corrida) AssumirPendente(motoristaID string, agora time.Time, validade time.Duration) error {
	if !corrida.PendenteDe(motoristaID, agora, validade) {
		return ErrPendenciaIndisponivel
	}
	corrida.MotoristaID, corrida.OfertadaA, corrida.Status = motoristaID, "", Aceita
	return nil
}

// MarcarSemMotorista é usado quando ninguém elegível está por perto.
func (corrida *Corrida) MarcarSemMotorista() {
	corrida.OfertadaA = ""
	corrida.Status = SemMotorista
}

func (corrida Corrida) FoiRejeitadaPor(motoristaID string) bool {
	return slices.Contains(corrida.RejeitadaPor, motoristaID)
}

func (corrida *Corrida) Aceitar(motoristaID string) error {
	if err := corrida.exigirOfertaPara(motoristaID); err != nil {
		return err
	}
	corrida.MotoristaID, corrida.OfertadaA, corrida.Status = motoristaID, "", Aceita
	return nil
}

// Rejeitar marca a recusa; o despacho oferece ao próximo em seguida.
func (corrida *Corrida) Rejeitar(motoristaID string) error {
	if err := corrida.exigirOfertaPara(motoristaID); err != nil {
		return err
	}
	corrida.RejeitadaPor = append(corrida.RejeitadaPor, motoristaID)
	corrida.OfertadaA = ""
	return nil
}

// CancelarPeloMotorista devolve a corrida aceita para a fila de despacho.
func (corrida *Corrida) CancelarPeloMotorista(motoristaID string) error {
	if err := corrida.exigir(Aceita, motoristaID); err != nil {
		return err
	}
	corrida.RejeitadaPor = append(corrida.RejeitadaPor, motoristaID)
	corrida.MotoristaID = ""
	corrida.Status = Procurando
	return nil
}

func (corrida *Corrida) CancelarPeloPassageiro() error {
	if corrida.Status != Procurando && corrida.Status != SemMotorista && corrida.Status != Aceita {
		return ErrTransicaoInvalida
	}
	corrida.Status, corrida.OfertadaA = Cancelada, ""
	return nil
}

func (corrida *Corrida) Iniciar(motoristaID string) error {
	if err := corrida.exigir(Aceita, motoristaID); err != nil {
		return err
	}
	corrida.Status = EmAndamento
	return nil
}

func (corrida *Corrida) Finalizar(motoristaID string) error {
	if err := corrida.exigir(EmAndamento, motoristaID); err != nil {
		return err
	}
	corrida.Status = Finalizada
	return nil
}

// PagarEmDinheiro troca a forma de pagamento para dinheiro, entregue ao
// motorista no fim da corrida. Vale com a corrida aceita ou em andamento e,
// depois de finalizada, para quem pagaria direto ao motorista (Pix ou
// maquininha), porque aí a taxa do VIEX já foi cobrada do mesmo jeito.
// Corrida faturada nunca muda: quem paga é a empresa.
// Devolve a forma anterior, para o caso de uso desfazer reservas de saldo.
func (corrida *Corrida) PagarEmDinheiro() (anterior pagamento.Forma, err error) {
	anterior = corrida.Pagamento
	switch {
	case anterior == pagamento.Faturada:
		return anterior, ErrDinheiroNaoPermitido
	case corrida.EmCurso():
	case corrida.Status == Finalizada && anterior.PagaNaHoraAoMotorista():
	default:
		return anterior, ErrDinheiroNaoPermitido
	}
	corrida.Pagamento = pagamento.Dinheiro
	return anterior, nil
}

// Avaliar aceita uma única nota, de 1 a 5, depois de finalizada.
func (corrida *Corrida) Avaliar(nota int) error {
	if nota < 1 || nota > 5 {
		return ErrNotaInvalida
	}
	if corrida.Status != Finalizada || corrida.Nota != 0 {
		return ErrTransicaoInvalida
	}
	corrida.Nota = nota
	return nil
}

// EmCurso diz se o motorista já está com o passageiro ou indo buscá-lo.
func (corrida Corrida) EmCurso() bool {
	return corrida.Status == Aceita || corrida.Status == EmAndamento
}

// Copia devolve uma corrida independente (para repositórios e leituras).
func (corrida Corrida) Copia() Corrida {
	corrida.RejeitadaPor = slices.Clone(corrida.RejeitadaPor)
	corrida.Paradas = slices.Clone(corrida.Paradas)
	return corrida
}

func (corrida Corrida) exigirOfertaPara(motoristaID string) error {
	if corrida.Status != Procurando {
		return ErrTransicaoInvalida
	}
	if corrida.OfertadaA != motoristaID {
		return ErrNaoOfertada
	}
	return nil
}

func (corrida Corrida) exigir(status Status, motoristaID string) error {
	if corrida.Status != status || corrida.MotoristaID != motoristaID {
		return ErrTransicaoInvalida
	}
	return nil
}

// DefinirEnderecos guarda o endereço em texto do embarque e do destino.
// Aceita vazio; recusa texto longo demais ou com caracteres estranhos.
func (corrida *Corrida) DefinirEnderecos(origem, destino string) error {
	origemLimpa, err := texto.Simples(origem, 200)
	if err != nil {
		return err
	}
	destinoLimpo, err := texto.Simples(destino, 200)
	if err != nil {
		return err
	}
	corrida.EnderecoOrigem, corrida.EnderecoDestino = origemLimpa, destinoLimpo
	return nil
}
