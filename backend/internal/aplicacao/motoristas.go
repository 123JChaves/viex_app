package aplicacao

import (
	"context"

	"github.com/123JChaves/viex_app/backend/internal/dominio/carteira"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

// CasosMotorista são os casos de uso do app do motorista.
type CasosMotorista struct{ d Dependencias }

func (uc *CasosMotorista) Cadastrar(ctx context.Context, nome string, c categoria.Categoria) (motorista.Motorista, error) {
	m, err := motorista.Novo(uc.d.IDs.Novo(), nome, c, uc.d.Relogio.Agora())
	if err != nil {
		return motorista.Motorista{}, err
	}
	return m, uc.d.Motoristas.Salvar(ctx, m)
}

func (uc *CasosMotorista) Consultar(ctx context.Context, id string) (motorista.Motorista, error) {
	return uc.d.Motoristas.Buscar(ctx, id)
}

func (uc *CasosMotorista) Metas(ctx context.Context, id string) (motorista.Metas, error) {
	m, err := uc.d.Motoristas.Buscar(ctx, id)
	return m.Metas(), err
}

func (uc *CasosMotorista) Carteira(ctx context.Context, id string) (carteira.Carteira, error) {
	m, err := uc.d.Motoristas.Buscar(ctx, id)
	return m.Carteira, err
}

// RecarregarCreditos: protótipo. Depois a recarga vem confirmada pelo gateway (Pix).
func (uc *CasosMotorista) RecarregarCreditos(ctx context.Context, id string, valor int64) (carteira.Carteira, error) {
	var m motorista.Motorista
	err := uc.alterar(ctx, id, func(mm *motorista.Motorista) error {
		err := mm.RecarregarCreditos(valor, uc.d.Relogio.Agora())
		m = *mm
		return err
	})
	return m.Carteira, err
}

// DefinirOnline coloca o motorista no mapa de despacho ou tira dele.
func (uc *CasosMotorista) DefinirOnline(ctx context.Context, id string, online bool, posicao geo.Ponto) error {
	return uc.alterar(ctx, id, func(m *motorista.Motorista) error {
		if !online {
			m.FicarOffline()
			return uc.d.Localizador.Remover(ctx, m.ID)
		}
		if err := m.FicarOnline(); err != nil {
			return err
		}
		return uc.d.Localizador.Atualizar(ctx, m.ID, posicao)
	})
}

// AtualizarLocalizacao recebe o GPS do app; só vale para quem está online.
func (uc *CasosMotorista) AtualizarLocalizacao(ctx context.Context, id string, posicao geo.Ponto) error {
	m, err := uc.d.Motoristas.Buscar(ctx, id)
	if err != nil || !m.Online {
		return err
	}
	return uc.d.Localizador.Atualizar(ctx, id, posicao)
}

// DefinirChavePix guarda a chave em que o motorista recebe os Pix das corridas.
func (uc *CasosMotorista) DefinirChavePix(ctx context.Context, id, chave string) (motorista.Motorista, error) {
	var m motorista.Motorista
	err := uc.alterar(ctx, id, func(mm *motorista.Motorista) error {
		if err := mm.DefinirChavePix(chave); err != nil {
			return err
		}
		m = *mm
		return nil
	})
	return m, err
}

// alterar carrega, aplica a mudança e grava, numa transação.
func (uc *CasosMotorista) alterar(ctx context.Context, id string, mudanca func(*motorista.Motorista) error) error {
	return alterarMotorista(ctx, uc.d, id, mudanca)
}

func alterarMotorista(ctx context.Context, d Dependencias, id string, mudanca func(*motorista.Motorista) error) error {
	return d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		m, err := d.Motoristas.Buscar(ctx, id)
		if err != nil {
			return err
		}
		if err := mudanca(&m); err != nil {
			return err
		}
		return d.Motoristas.Salvar(ctx, m)
	})
}
