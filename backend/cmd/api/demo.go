package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
)

const creditosDemo = 10000 // R$ 100

var centroCampoMourao = geo.Ponto{Lat: -24.0456, Lng: -52.3787}

// Logins de demonstração. Só existem com VIEX_DEMO ligado: em produção use VIEX_DEMO=0.
const (
	senhaDemo              = "viex1234"
	telefonePassageiroDemo = "44900000010"
	// CPF fictício (só passa na conta dos dígitos), para o passageiro de teste.
	cpfPassageiroDemo = "123.456.789-09"
)

func telefoneMotoristaDemo(indice int) string { return fmt.Sprintf("4490000000%d", indice+1) }

func loginsDemo() map[string]string {
	logins := map[string]string{"senha": senhaDemo, "passageiro": telefonePassageiroDemo}
	for indice, categoriaAtual := range categoria.Todas {
		logins["motorista "+string(categoriaAtual)] = telefoneMotoristaDemo(indice)
	}
	return logins
}

// ignorarJaExiste: a conta de demonstração já foi criada numa vez anterior.
func ignorarJaExiste(err error) error {
	if errors.Is(err, aplicacao.ErrTelefoneEmUso) {
		return nil
	}
	return err
}

// semearDemonstracao coloca online um motorista aprovado de cada categoria no
// centro de Campo Mourão, mais dois cadastros esperando aprovação. Usa os
// próprios casos de uso, então as regras valem também para os dados de teste.
// Com banco de dados, reaproveita o que já foi criado antes (pelo nome) em
// vez de duplicar a cada vez que a API sobe.
func semearDemonstracao(ctx context.Context, casos aplicacao.Casos) error {
	existentes, err := casos.Admin.ListarMotoristas(ctx)
	if err != nil {
		return err
	}
	porNome := map[string]string{}
	for _, motorista := range existentes {
		porNome[motorista.Nome] = motorista.ID
	}

	for indice, categoriaAtual := range categoria.Todas {
		nome := "Motorista " + categoriaAtual.Info().Nome
		id, ok := porNome[nome]
		if !ok {
			if id, err = criarMotoristaDemo(ctx, casos, nome, categoriaAtual); err != nil {
				return err
			}
		}
		if err := ignorarJaExiste(casos.Acesso.CriarContaParaMotorista(ctx, id, telefoneMotoristaDemo(indice), senhaDemo)); err != nil {
			return err
		}
		deslocamento := float64(indice) * 0.002
		posicao := geo.Ponto{Lat: centroCampoMourao.Lat + deslocamento, Lng: centroCampoMourao.Lng + deslocamento}
		if err := casos.Motoristas.DefinirOnline(ctx, id, true, posicao); err != nil && !ok {
			return err
		} // um motorista de demonstração já existente pode estar bloqueado ou suspenso: fica como está
	}
	for _, pendente := range []struct {
		nome string
		cat  categoria.Categoria
	}{{"Carlos Andrade", categoria.Premium}, {"Fernanda Lima", categoria.Executivo}} {
		if _, ok := porNome[pendente.nome]; ok {
			continue
		}
		if _, err := casos.Motoristas.Cadastrar(ctx, pendente.nome, pendente.cat); err != nil {
			return err
		}
	}
	_, err = casos.Acesso.CadastrarPassageiro(ctx, "Passageiro Demonstração", telefonePassageiroDemo, cpfPassageiroDemo, senhaDemo)
	return ignorarJaExiste(err)
}

func criarMotoristaDemo(ctx context.Context, casos aplicacao.Casos, nome string, categoriaAtual categoria.Categoria) (string, error) {
	motorista, err := casos.Motoristas.Cadastrar(ctx, nome, categoriaAtual)
	if err != nil {
		return "", err
	}
	if _, err := casos.Admin.Aprovar(ctx, motorista.ID); err != nil {
		return "", err
	}
	if _, err := casos.Motoristas.RecarregarCreditos(ctx, motorista.ID, creditosDemo); err != nil {
		return "", err
	}
	// Chave fictícia: só para gerar o QR de teste. Não pague este Pix.
	if _, err := casos.Motoristas.DefinirChavePix(ctx, motorista.ID, "motorista."+string(categoriaAtual)+"@exemplo.com.br"); err != nil {
		return "", err
	}
	return motorista.ID, nil
}
