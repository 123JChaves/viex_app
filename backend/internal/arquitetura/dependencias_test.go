// Package arquitetura verifica a regra de dependência da clean architecture:
// as camadas de dentro nunca importam as de fora.
//
//	dominio  <-  aplicacao  <-  adaptadores  <-  cmd
package arquitetura

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const modulo = "github.com/123JChaves/viex_app/backend/internal/"

// proibidos: o que cada camada não pode importar (código de produção).
var proibidos = map[string][]string{
	"dominio":   {modulo + "aplicacao", modulo + "adaptadores", "net/http", "encoding/json", "database/sql"},
	"aplicacao": {modulo + "adaptadores", "net/http", "encoding/json", "database/sql"},
}

func TestRegraDeDependencia(teste *testing.T) {
	for camada, lista := range proibidos {
		raiz := filepath.Join("..", camada)
		err := filepath.WalkDir(raiz, func(caminho string, entrada fs.DirEntry, err error) error {
			if err != nil || entrada.IsDir() || !strings.HasSuffix(caminho, ".go") || strings.HasSuffix(caminho, "_test.go") {
				return err
			}
			arquivo, err := parser.ParseFile(token.NewFileSet(), caminho, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, imp := range arquivo.Imports {
				caminhoImport, _ := strconv.Unquote(imp.Path.Value)
				for _, proibido := range lista {
					if caminhoImport == proibido || strings.HasPrefix(caminhoImport, proibido+"/") {
						teste.Errorf("%s importa %s: a camada %s não pode depender disso", caminho, caminhoImport, camada)
					}
				}
			}
			return nil
		})
		if err != nil {
			teste.Fatal(err)
		}
	}
}
