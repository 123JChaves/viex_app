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
	ErrTransicaoInvalida = errors.New("ação não permitida no status atual da corrida")
	ErrNaoOfertada       = errors.New("esta corrida não foi oferecida a este motorista")
	ErrNotaInvalida      = errors.New("nota deve ser de 1 a 5")
)

// Trajeto é o resultado do cálculo de rota.
type Trajeto struct {
	Origem     geo.Ponto
	Destino    geo.Ponto
	DistanciaM int64
	DuracaoS   int64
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
	MotoristaID     string
	Nota            int
	CriadaEm        time.Time
	RejeitadaPor    []string
}

// Nova cria a corrida procurando motorista.
func Nova(id, passageiroID string, c categoria.Categoria, t Trajeto, preco, taxa int64, forma pagamento.Forma, agora time.Time) Corrida {
	return Corrida{
		ID: id, PassageiroID: passageiroID, Categoria: c, Trajeto: t,
		Preco: preco, Taxa: taxa, Pagamento: forma, Status: Procurando, CriadaEm: agora,
	}
}

// TaxaVIEX calcula a taxa do VIEX sobre o preço, em pontos-base (1500 = 15%).
func TaxaVIEX(preco, pontosBase int64) int64 { return preco * pontosBase / 10000 }

// OfertarPara registra a oferta ao motorista escolhido pelo despacho.
func (c *Corrida) OfertarPara(motoristaID string) {
	c.OfertadaA = motoristaID
	c.Status = Procurando
}

// MarcarSemMotorista é usado quando ninguém elegível está por perto.
func (c *Corrida) MarcarSemMotorista() {
	c.OfertadaA = ""
	c.Status = SemMotorista
}

func (c Corrida) FoiRejeitadaPor(motoristaID string) bool {
	return slices.Contains(c.RejeitadaPor, motoristaID)
}

func (c *Corrida) Aceitar(motoristaID string) error {
	if err := c.exigirOfertaPara(motoristaID); err != nil {
		return err
	}
	c.MotoristaID, c.OfertadaA, c.Status = motoristaID, "", Aceita
	return nil
}

// Rejeitar marca a recusa; o despacho oferece ao próximo em seguida.
func (c *Corrida) Rejeitar(motoristaID string) error {
	if err := c.exigirOfertaPara(motoristaID); err != nil {
		return err
	}
	c.RejeitadaPor = append(c.RejeitadaPor, motoristaID)
	c.OfertadaA = ""
	return nil
}

// CancelarPeloMotorista devolve a corrida aceita para a fila de despacho.
func (c *Corrida) CancelarPeloMotorista(motoristaID string) error {
	if err := c.exigir(Aceita, motoristaID); err != nil {
		return err
	}
	c.RejeitadaPor = append(c.RejeitadaPor, motoristaID)
	c.MotoristaID = ""
	c.Status = Procurando
	return nil
}

func (c *Corrida) CancelarPeloPassageiro() error {
	if c.Status != Procurando && c.Status != SemMotorista && c.Status != Aceita {
		return ErrTransicaoInvalida
	}
	c.Status, c.OfertadaA = Cancelada, ""
	return nil
}

func (c *Corrida) Iniciar(motoristaID string) error {
	if err := c.exigir(Aceita, motoristaID); err != nil {
		return err
	}
	c.Status = EmAndamento
	return nil
}

func (c *Corrida) Finalizar(motoristaID string) error {
	if err := c.exigir(EmAndamento, motoristaID); err != nil {
		return err
	}
	c.Status = Finalizada
	return nil
}

// Avaliar aceita uma única nota, de 1 a 5, depois de finalizada.
func (c *Corrida) Avaliar(nota int) error {
	if nota < 1 || nota > 5 {
		return ErrNotaInvalida
	}
	if c.Status != Finalizada || c.Nota != 0 {
		return ErrTransicaoInvalida
	}
	c.Nota = nota
	return nil
}

// EmCurso diz se o motorista já está com o passageiro ou indo buscá-lo.
func (c Corrida) EmCurso() bool { return c.Status == Aceita || c.Status == EmAndamento }

// Copia devolve uma corrida independente (para repositórios e leituras).
func (c Corrida) Copia() Corrida {
	c.RejeitadaPor = slices.Clone(c.RejeitadaPor)
	return c
}

func (c Corrida) exigirOfertaPara(motoristaID string) error {
	if c.Status != Procurando {
		return ErrTransicaoInvalida
	}
	if c.OfertadaA != motoristaID {
		return ErrNaoOfertada
	}
	return nil
}

func (c Corrida) exigir(s Status, motoristaID string) error {
	if c.Status != s || c.MotoristaID != motoristaID {
		return ErrTransicaoInvalida
	}
	return nil
}

// DefinirEnderecos guarda o endereço em texto do embarque e do destino.
// Aceita vazio; recusa texto longo demais ou com caracteres estranhos.
func (c *Corrida) DefinirEnderecos(origem, destino string) error {
	o, err := texto.Simples(origem, 200)
	if err != nil {
		return err
	}
	d, err := texto.Simples(destino, 200)
	if err != nil {
		return err
	}
	c.EnderecoOrigem, c.EnderecoDestino = o, d
	return nil
}
