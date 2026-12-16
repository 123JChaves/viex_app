package aplicacao_test

import (
	"errors"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/adaptadores/exemplo"
	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

func TestCadastroDoMotorista(teste *testing.T) {
	casos := novosCasos(teste)
	id := motoristaOnline(teste, casos, "Ana Souza", categoria.Comum, centro, 0)

	// O mesmo CPF não pode estar em dois motoristas.
	outro, err := casos.Motoristas.Cadastrar(ctx, "Bruno Lima", categoria.Comum)
	exigir(teste, err)
	ana, err := casos.Motoristas.Consultar(ctx, id)
	exigir(teste, err)
	dados := exemplo.Dados(9001, time.Now())
	dados.CPF = ana.Cadastro.CPF
	if _, err := casos.Motoristas.AtualizarCadastro(ctx, outro.ID, dados); !errors.Is(err, aplicacao.ErrCPFDeOutroMotorista) {
		teste.Fatalf("esperava CPF de outro motorista, veio %v", err)
	}

	// Foto que não é JPEG nem PNG é recusada.
	if _, err := casos.Motoristas.EnviarFoto(ctx, id, motorista.FotoCNH, "image/gif", []byte("GIF89a")); !errors.Is(err, aplicacao.ErrFotoInvalida) {
		teste.Fatalf("esperava foto inválida, veio %v", err)
	}

	// Foto do perfil não é documento: quem está aprovado continua aprovado.
	comFoto, err := casos.Motoristas.EnviarFoto(ctx, id, motorista.FotoPerfil, "image/png", exemplo.Foto(motorista.FotoCNH))
	exigir(teste, err)
	if !comFoto.Aprovado || comFoto.Cadastro.FotoPerfil == "" {
		teste.Fatal("foto do perfil não deveria tirar a aprovação")
	}

	// Foto nova de quem já estava aprovado: volta para a análise e sai do ar.
	atual, err := casos.Motoristas.EnviarFoto(ctx, id, motorista.FotoCRLV, "image/png", exemplo.Foto(motorista.FotoCRLV))
	exigir(teste, err)
	if atual.Aprovado || atual.Online {
		teste.Fatal("foto nova deveria tirar a aprovação até o admin conferir")
	}
	imagem, tipo, err := casos.Admin.FotoDoMotorista(ctx, id, motorista.FotoCRLV)
	exigir(teste, err)
	if tipo != "image/png" || len(imagem) == 0 {
		teste.Fatalf("foto para o admin: %q, %d bytes", tipo, len(imagem))
	}
	if _, _, err := casos.Admin.FotoDoMotorista(ctx, outro.ID, motorista.FotoCNH); !errors.Is(err, aplicacao.ErrSemFoto) {
		teste.Fatalf("esperava sem foto, veio %v", err)
	}
	if _, err := casos.Admin.Aprovar(ctx, outro.ID); !errors.Is(err, motorista.ErrCadastroIncompleto) {
		teste.Fatalf("aprovar incompleto: %v", err)
	}
}
