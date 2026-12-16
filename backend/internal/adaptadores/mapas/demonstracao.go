package mapas

import (
	"context"
	"strings"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
)

// Demonstracao é usada quando não há chave do Google: alguns pontos de
// Campo Mourão (posições aproximadas) para testar o app sem custo.
type Demonstracao struct{}

var lugaresDemo = []aplicacao.Sugestao{
	{ID: "demo-centro", Principal: "Centro", Secundario: "Campo Mourão - PR (demonstração)"},
	{ID: "demo-catedral", Principal: "Catedral São José", Secundario: "Centro, Campo Mourão - PR (demonstração)"},
	{ID: "demo-rodoviaria", Principal: "Rodoviária de Campo Mourão", Secundario: "Campo Mourão - PR (demonstração)"},
	{ID: "demo-utfpr", Principal: "UTFPR Campo Mourão", Secundario: "Via Rosalina Maria dos Santos, Campo Mourão - PR (demonstração)"},
	{ID: "demo-unespar", Principal: "Unespar Campo Mourão", Secundario: "Campo Mourão - PR (demonstração)"},
	{ID: "demo-lago", Principal: "Parque do Lago", Secundario: "Campo Mourão - PR (demonstração)"},
	{ID: "demo-aeroporto", Principal: "Aeroporto de Campo Mourão", Secundario: "Campo Mourão - PR (demonstração)"},
}

var pontosDemo = map[string]geo.Ponto{
	"demo-centro":     {Lat: -24.0456, Lng: -52.3787},
	"demo-catedral":   {Lat: -24.0465, Lng: -52.3806},
	"demo-rodoviaria": {Lat: -24.0399, Lng: -52.3772},
	"demo-utfpr":      {Lat: -24.0614, Lng: -52.3866},
	"demo-unespar":    {Lat: -24.0521, Lng: -52.3721},
	"demo-lago":       {Lat: -24.0326, Lng: -52.3845},
	"demo-aeroporto":  {Lat: -24.0092, Lng: -52.3561},
}

func (Demonstracao) Sugerir(_ context.Context, busca string, _ geo.Ponto, _ string) ([]aplicacao.Sugestao, error) {
	termo := simplificar(busca)
	out := []aplicacao.Sugestao{}
	for _, lugar := range lugaresDemo {
		if strings.Contains(simplificar(lugar.Principal), termo) {
			out = append(out, lugar)
		}
	}
	return out, nil
}

func (Demonstracao) Detalhar(_ context.Context, id, _ string) (aplicacao.Endereco, error) {
	for _, lugar := range lugaresDemo {
		if lugar.ID == id {
			return aplicacao.Endereco{Texto: lugar.Principal + ", Campo Mourão - PR", Ponto: pontosDemo[id]}, nil
		}
	}
	return aplicacao.Endereco{}, aplicacao.ErrNaoEncontrado
}

func (Demonstracao) DoPonto(_ context.Context, ponto geo.Ponto) (aplicacao.Endereco, error) {
	return aplicacao.Endereco{Texto: "Local atual (demonstração)", Ponto: ponto}, nil
}

var semAcento = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c")

// simplificar deixa minúsculo e sem acento, para "mourao" achar "Mourão".
func simplificar(valor string) string { return semAcento.Replace(strings.ToLower(valor)) }
