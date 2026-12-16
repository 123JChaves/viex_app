package aplicacao

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

// CasosMapa são as buscas de endereço do app do passageiro.
type CasosMapa struct{ dependencias Dependencias }

var (
	ErrBuscaCurta  = errors.New("digite pelo menos 3 letras do endereço")
	ErrPontoForaBR = errors.New("ponto fora do Brasil")
	ErrSessaoMapa  = errors.New("sessão de busca inválida")
)

// SugerirEnderecos devolve endereços parecidos com o texto, perto do ponto.
func (casos *CasosMapa) SugerirEnderecos(ctx context.Context, busca string, perto geo.Ponto, sessao string) ([]Sugestao, error) {
	buscaLimpa, err := texto.Simples(busca, 120)
	if err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(buscaLimpa) < 3 {
		return nil, ErrBuscaCurta
	}
	if err := validarSessao(sessao); err != nil {
		return nil, err
	}
	if !dentroDoBrasil(perto) {
		return nil, ErrPontoForaBR
	}
	return casos.dependencias.Enderecos.Sugerir(ctx, buscaLimpa, perto, sessao)
}

// DetalharEndereco devolve o texto completo e o ponto de uma sugestão.
func (casos *CasosMapa) DetalharEndereco(ctx context.Context, id, sessao string) (Endereco, error) {
	idLimpo, err := texto.Simples(id, 300)
	if err != nil || idLimpo == "" {
		return Endereco{}, ErrNaoEncontrado
	}
	if err := validarSessao(sessao); err != nil {
		return Endereco{}, err
	}
	return casos.dependencias.Enderecos.Detalhar(ctx, idLimpo, sessao)
}

// EnderecoDoPonto devolve o endereço de onde o passageiro está.
func (casos *CasosMapa) EnderecoDoPonto(ctx context.Context, ponto geo.Ponto) (Endereco, error) {
	if !dentroDoBrasil(ponto) {
		return Endereco{}, ErrPontoForaBR
	}
	return casos.dependencias.Enderecos.DoPonto(ctx, ponto)
}

// validarSessao aceita vazio ou um identificador simples (letras, números e hífen).
func validarSessao(sessao string) error {
	if len(sessao) > 64 {
		return ErrSessaoMapa
	}
	for _, letra := range sessao {
		if !(letra == '-' || letra >= '0' && letra <= '9' || letra >= 'a' && letra <= 'z' || letra >= 'A' && letra <= 'Z') {
			return ErrSessaoMapa
		}
	}
	return nil
}

// dentroDoBrasil é uma caixa grosseira em volta do país: barra pontos
// trocados (lat/lng invertidos) ou vazios antes de gastar uma busca paga.
func dentroDoBrasil(ponto geo.Ponto) bool {
	return ponto.Lat >= -34 && ponto.Lat <= 6 && ponto.Lng >= -74 && ponto.Lng <= -34
}
