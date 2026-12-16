package empresa

import (
	"errors"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

var (
	ErrVinculoEncerrado = errors.New("este vínculo já foi encerrado")
	ErrSemVinculo       = errors.New("só funcionário de empresa cliente pode pedir corrida faturada")
)

// Vinculo liga um passageiro a uma empresa enquanto ele trabalha lá. Fica
// separado do cadastro pessoal: aqui só entram os dados que a empresa usa
// (matrícula, centro de custo) e o período. Ao desligar, o vínculo é
// encerrado e não apagado, para o histórico das corridas faturadas.
type Vinculo struct {
	ID           string
	EmpresaID    string
	PassageiroID string
	Matricula    string
	CentroCusto  string
	Inicio       time.Time
	Fim          time.Time // zero enquanto está ativo
}

// NovoVinculo começa um vínculo ativo. Matrícula e centro de custo são opcionais.
func NovoVinculo(id, empresaID, passageiroID, matricula, centroCusto string, agora time.Time) (Vinculo, error) {
	matricula, err := texto.Simples(matricula, 40)
	if err != nil {
		return Vinculo{}, err
	}
	centroCusto, err = texto.Simples(centroCusto, 60)
	if err != nil {
		return Vinculo{}, err
	}
	return Vinculo{ID: id, EmpresaID: empresaID, PassageiroID: passageiroID,
		Matricula: matricula, CentroCusto: centroCusto, Inicio: agora}, nil
}

func (vinculo Vinculo) Ativo() bool { return vinculo.Fim.IsZero() }

// Encerrar desliga o funcionário da empresa a partir de agora.
func (vinculo *Vinculo) Encerrar(agora time.Time) error {
	if !vinculo.Ativo() {
		return ErrVinculoEncerrado
	}
	vinculo.Fim = agora
	return nil
}
