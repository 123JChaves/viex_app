package aplicacao

import (
	"context"
	"errors"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
	"github.com/123JChaves/viex_app/backend/internal/dominio/tarifa"
)

// CasosCorrida são os casos de uso do ciclo de vida da corrida.
type CasosCorrida struct{ d Dependencias }

// Estimativa é o preço de um trajeto numa categoria.
type Estimativa struct {
	Categoria categoria.Categoria
	Trajeto   corrida.Trajeto
	Preco     int64
}

// Estimar calcula o preço do trajeto em todas as categorias.
func (uc *CasosCorrida) Estimar(ctx context.Context, origem, destino geo.Ponto) ([]Estimativa, error) {
	t, err := uc.d.Rotas.Calcular(ctx, origem, destino)
	if err != nil {
		return nil, err
	}
	out := make([]Estimativa, 0, len(categoria.Todas))
	for _, c := range categoria.Todas {
		out = append(out, Estimativa{c, t, uc.preco(c, t)})
	}
	return out, nil
}

// PedidoCorrida é o que o passageiro envia ao pedir uma corrida.
type PedidoCorrida struct {
	PassageiroID string
	Categoria    categoria.Categoria
	Origem       geo.Ponto
	Destino      geo.Ponto
	Pagamento    pagamento.Forma
	// Endereços em texto (opcionais), para relatórios e para o motorista.
	EnderecoOrigem  string
	EnderecoDestino string
}

// Solicitar cria a corrida e a oferece ao motorista elegível mais próximo.
// Paga com saldo, o preço fica reservado na carteira do passageiro desde já.
func (uc *CasosCorrida) Solicitar(ctx context.Context, p PedidoCorrida) (corrida.Corrida, error) {
	t, err := uc.d.Rotas.Calcular(ctx, p.Origem, p.Destino)
	if err != nil {
		return corrida.Corrida{}, err
	}
	preco := uc.preco(p.Categoria, t)
	agora := uc.d.Relogio.Agora()
	c := corrida.Nova(uc.d.IDs.Novo(), p.PassageiroID, p.Categoria, t, preco, corrida.TaxaVIEX(preco, uc.d.Regras.TaxaBP), p.Pagamento, agora)
	if err := c.DefinirEnderecos(p.EnderecoOrigem, p.EnderecoDestino); err != nil {
		return corrida.Corrida{}, err
	}

	err = uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if c.Pagamento == pagamento.Faturada {
			empresaID, err := uc.empresaQueFatura(ctx, p.PassageiroID)
			if err != nil {
				return err
			}
			c.EmpresaID = empresaID
		}
		if c.Pagamento == pagamento.Saldo {
			if err := uc.reservarNoSaldo(ctx, c); err != nil {
				return err
			}
		}
		if err := uc.d.despachar(ctx, &c); err != nil {
			return err
		}
		return uc.d.Corridas.Salvar(ctx, c)
	})
	return c, err
}

func (uc *CasosCorrida) Consultar(ctx context.Context, id string) (corrida.Corrida, error) {
	return uc.d.Corridas.Buscar(ctx, id)
}

// DoMotorista devolve a corrida em curso do motorista ou, se não houver, a
// oferta pendente para ele. ok é falso quando não há nenhuma.
func (uc *CasosCorrida) DoMotorista(ctx context.Context, motoristaID string) (c corrida.Corrida, ok bool, err error) {
	if _, err := uc.d.Motoristas.Buscar(ctx, motoristaID); err != nil {
		return corrida.Corrida{}, false, err
	}
	if c, ok, err = uc.d.Corridas.EmCursoDoMotorista(ctx, motoristaID); ok || err != nil {
		return c, ok, err
	}
	return uc.d.Corridas.OfertadaA(ctx, motoristaID)
}

func (uc *CasosCorrida) Aceitar(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error) {
	return uc.acaoDoMotorista(ctx, corridaID, motoristaID, func(c *corrida.Corrida, m *motorista.Motorista) error {
		if err := c.Aceitar(m.ID); err != nil {
			return err
		}
		m.AceitarCorrida()
		return nil
	})
}

// Rejeitar tira 2 pontos do motorista e oferece a corrida ao próximo.
func (uc *CasosCorrida) Rejeitar(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error) {
	return uc.acaoDoMotorista(ctx, corridaID, motoristaID, func(c *corrida.Corrida, m *motorista.Motorista) error {
		if err := c.Rejeitar(m.ID); err != nil {
			return err
		}
		m.RejeitarCorrida()
		return uc.tirarDoArSeOffline(ctx, *m)
	})
}

// CancelarPeloMotorista tira 10 pontos e devolve a corrida para a fila.
func (uc *CasosCorrida) CancelarPeloMotorista(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error) {
	return uc.acaoDoMotorista(ctx, corridaID, motoristaID, func(c *corrida.Corrida, m *motorista.Motorista) error {
		if err := c.CancelarPeloMotorista(m.ID); err != nil {
			return err
		}
		m.CancelarCorridaAceita()
		return uc.tirarDoArSeOffline(ctx, *m)
	})
}

func (uc *CasosCorrida) Iniciar(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error) {
	return uc.acaoDoMotorista(ctx, corridaID, motoristaID, func(c *corrida.Corrida, _ *motorista.Motorista) error {
		return c.Iniciar(motoristaID)
	})
}

// Finalizar encerra a corrida e movimenta os créditos do motorista conforme
// a forma de pagamento (ver motorista.LiquidarCorrida).
func (uc *CasosCorrida) Finalizar(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error) {
	return uc.acaoDoMotorista(ctx, corridaID, motoristaID, func(c *corrida.Corrida, m *motorista.Motorista) error {
		if err := c.Finalizar(m.ID); err != nil {
			return err
		}
		return m.LiquidarCorrida(c.ID, c.Pagamento, c.Preco, c.Taxa, uc.d.Relogio.Agora())
	})
}

// CancelarPeloPassageiro libera o motorista e devolve a reserva do saldo.
func (uc *CasosCorrida) CancelarPeloPassageiro(ctx context.Context, corridaID string) (c corrida.Corrida, err error) {
	err = uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if c, err = uc.d.Corridas.Buscar(ctx, corridaID); err != nil {
			return err
		}
		motoristaID := c.MotoristaID
		if err := c.CancelarPeloPassageiro(); err != nil {
			return err
		}
		if err := uc.liberarMotorista(ctx, motoristaID); err != nil {
			return err
		}
		if c.Pagamento == pagamento.Saldo {
			if err := uc.estornarSaldo(ctx, c); err != nil {
				return err
			}
		}
		return uc.d.Corridas.Salvar(ctx, c)
	})
	return c, err
}

// Avaliar registra a nota do passageiro e soma na média do motorista.
func (uc *CasosCorrida) Avaliar(ctx context.Context, corridaID string, nota int) (c corrida.Corrida, err error) {
	err = uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if c, err = uc.d.Corridas.Buscar(ctx, corridaID); err != nil {
			return err
		}
		if err := c.Avaliar(nota); err != nil {
			return err
		}
		m, err := uc.d.Motoristas.Buscar(ctx, c.MotoristaID)
		if err != nil {
			return err
		}
		m.ReceberAvaliacao(nota)
		if err := uc.d.Motoristas.Salvar(ctx, m); err != nil {
			return err
		}
		return uc.d.Corridas.Salvar(ctx, c)
	})
	return c, err
}

// PixDaCorrida gera o Pix Copia e Cola com a chave do motorista: o dinheiro
// vai direto para a conta dele. valor 0 usa o preço da corrida; outro valor
// (editado pelo motorista) entra no QR, mas a taxa do VIEX continua sobre o
// preço oficial.
func (uc *CasosCorrida) PixDaCorrida(ctx context.Context, corridaID string, valor int64) (string, error) {
	if valor < 0 {
		return "", ErrValorInvalido
	}
	c, err := uc.d.Corridas.Buscar(ctx, corridaID)
	if err != nil {
		return "", err
	}
	if !c.Pagamento.PagaNaHoraAoMotorista() {
		return "", ErrSemPix
	}
	if c.MotoristaID == "" {
		return "", ErrSemMotorista
	}
	m, err := uc.d.Motoristas.Buscar(ctx, c.MotoristaID)
	if err != nil {
		return "", err
	}
	if m.ChavePix == "" {
		return "", ErrSemChavePix
	}
	if valor == 0 {
		valor = c.Preco
	}
	return uc.d.Pix.CopiaECola(CobrancaPix{
		Chave: m.ChavePix, Nome: m.Nome, Cidade: uc.d.Regras.CidadePix,
		Centavos: valor, TxID: "VIEX" + c.ID, Descricao: "Corrida VIEX",
	})
}

// acaoDoMotorista carrega corrida e motorista, aplica a regra e grava os dois.
// Se a corrida voltou para a fila, despacha para o próximo motorista.
func (uc *CasosCorrida) acaoDoMotorista(ctx context.Context, corridaID, motoristaID string, regra func(*corrida.Corrida, *motorista.Motorista) error) (c corrida.Corrida, err error) {
	err = uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if c, err = uc.d.Corridas.Buscar(ctx, corridaID); err != nil {
			return err
		}
		m, err := uc.d.Motoristas.Buscar(ctx, motoristaID)
		if err != nil {
			return err
		}
		if err := regra(&c, &m); err != nil {
			return err
		}
		if c.Status == corrida.Procurando && c.OfertadaA == "" {
			if err := uc.d.despachar(ctx, &c); err != nil {
				return err
			}
		}
		if err := uc.d.Motoristas.Salvar(ctx, m); err != nil {
			return err
		}
		return uc.d.Corridas.Salvar(ctx, c)
	})
	return c, err
}

func (uc *CasosCorrida) preco(c categoria.Categoria, t corrida.Trajeto) int64 {
	return tarifa.Estimar(uc.d.Regras.Tarifas[c], t.DistanciaM, t.DuracaoS)
}

func (uc *CasosCorrida) tirarDoArSeOffline(ctx context.Context, m motorista.Motorista) error {
	if m.Online {
		return nil
	}
	return uc.d.Localizador.Remover(ctx, m.ID)
}

func (uc *CasosCorrida) liberarMotorista(ctx context.Context, motoristaID string) error {
	if motoristaID == "" {
		return nil
	}
	m, err := uc.d.Motoristas.Buscar(ctx, motoristaID)
	if err != nil {
		return err
	}
	m.Liberar()
	return uc.d.Motoristas.Salvar(ctx, m)
}

func (uc *CasosCorrida) reservarNoSaldo(ctx context.Context, c corrida.Corrida) error {
	p, err := passageiroOuNovo(ctx, uc.d.Passageiros, c.PassageiroID)
	if err != nil {
		return err
	}
	if err := p.ReservarCorrida(c.ID, c.Preco, uc.d.Relogio.Agora()); err != nil {
		return err
	}
	return uc.d.Passageiros.Salvar(ctx, p)
}

func (uc *CasosCorrida) estornarSaldo(ctx context.Context, c corrida.Corrida) error {
	p, err := passageiroOuNovo(ctx, uc.d.Passageiros, c.PassageiroID)
	if err != nil {
		return err
	}
	if err := p.EstornarCorrida(c.ID, c.Preco, uc.d.Relogio.Agora()); err != nil {
		return err
	}
	return uc.d.Passageiros.Salvar(ctx, p)
}

// passageiroOuNovo: enquanto não há cadastro de passageiro, o primeiro uso cria.
func passageiroOuNovo(ctx context.Context, repo RepositorioPassageiros, id string) (passageiro.Passageiro, error) {
	p, err := repo.Buscar(ctx, id)
	if errors.Is(err, ErrNaoEncontrado) {
		return passageiro.Passageiro{ID: id}, nil
	}
	return p, err
}

// empresaQueFatura confere que o passageiro é funcionário de uma empresa
// ativa e devolve o id dela, que fica gravado na corrida.
func (uc *CasosCorrida) empresaQueFatura(ctx context.Context, passageiroID string) (string, error) {
	v, ok, err := uc.d.Vinculos.AtivoDoPassageiro(ctx, passageiroID)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", empresa.ErrSemVinculo
	}
	e, err := uc.d.Empresas.Buscar(ctx, v.EmpresaID)
	if err != nil {
		return "", err
	}
	if !e.Ativa {
		return "", empresa.ErrInativa
	}
	return e.ID, nil
}
