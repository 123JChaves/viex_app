// Package categoria define as categorias de serviço do VIEX.
package categoria

import "fmt"

type Categoria string

const (
	Comum     Categoria = "comum"
	Executivo Categoria = "executivo"
	Premium   Categoria = "premium"
)

// Todas lista as categorias na ordem em que aparecem no app.
var Todas = []Categoria{Comum, Executivo, Premium}

// Info descreve os requisitos de veículo de cada categoria.
type Info struct {
	Categoria Categoria
	Nome      string
	Veiculo   string
}

var info = map[Categoria]Info{
	Comum:     {Comum, "Comum", "A definir"},
	Executivo: {Executivo, "Executivo", "Sedã completo, 4 portas"},
	Premium:   {Premium, "Premium", "Alto padrão, até 5 anos de uso, banco de couro"},
}

func (categoria Categoria) Info() Info { return info[categoria] }

// Parse valida o texto recebido da API.
func Parse(texto string) (Categoria, error) {
	categoria := Categoria(texto)
	if _, ok := info[categoria]; !ok {
		return "", fmt.Errorf("categoria inválida: %q", texto)
	}
	return categoria, nil
}
