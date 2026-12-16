// Package exemplo preenche o cadastro de motoristas de demonstração e de
// teste com dados válidos e fotos geradas aqui (não são documentos reais).
package exemplo

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/cnh"
	"github.com/123JChaves/viex_app/backend/internal/dominio/cpf"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

// Dados devolve um cadastro válido. numero (1 a 99999) deixa o CPF de cada
// motorista diferente.
func Dados(numero int, agora time.Time) motorista.DadosDoCadastro {
	return motorista.DadosDoCadastro{
		CPF:   cpf.ComVerificadores(fmt.Sprintf("9%03d%05d", numero%1000, numero)),
		Placa: fmt.Sprintf("VIX%d%c%02d", numero%10, 'A'+rune(numero%26), numero%100),
		Marca: "Toyota", Modelo: "Corolla", Cor: "Prata", Ano: agora.Year() - 1,
		CNHNumero: cnh.ComVerificadores(fmt.Sprintf("8%08d", numero)), CNHCategoria: "B",
		CNHValidade: agora.AddDate(3, 0, 0), CNHEAR: true,
	}
}

// CompletarCadastro grava os dados e as duas fotos de exemplo.
func CompletarCadastro(ctx context.Context, casos aplicacao.Casos, id string, numero int, agora time.Time) error {
	if _, err := casos.Motoristas.AtualizarCadastro(ctx, id, Dados(numero, agora)); err != nil {
		return err
	}
	for _, foto := range []motorista.Foto{motorista.FotoCNH, motorista.FotoCRLV} {
		if _, err := casos.Motoristas.EnviarFoto(ctx, id, foto, "image/png", Foto(foto)); err != nil {
			return err
		}
	}
	return nil
}

// Foto gera um cartão colorido de 320x200 (verde para CNH, azul para CRLV).
func Foto(foto motorista.Foto) []byte {
	fundo := color.RGBA{0x2e, 0x7d, 0x32, 0xff}
	if foto == motorista.FotoCRLV {
		fundo = color.RGBA{0x15, 0x65, 0xc0, 0xff}
	}
	imagem := image.NewRGBA(image.Rect(0, 0, 320, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			cor := fundo
			if y > 30 && y < 170 && x > 20 && x < 300 && (y/20)%2 == 0 {
				cor = color.RGBA{0xf5, 0xf5, 0xf5, 0xff}
			}
			imagem.Set(x, y, cor)
		}
	}
	var saida bytes.Buffer
	_ = png.Encode(&saida, imagem)
	return saida.Bytes()
}
