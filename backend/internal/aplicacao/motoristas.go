package aplicacao

import (
	"context"
	"strings"

	"github.com/123JChaves/viex_app/backend/internal/dominio/carteira"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

// CasosMotorista são os casos de uso do app do motorista.
type CasosMotorista struct{ dependencias Dependencias }

func (casos *CasosMotorista) Cadastrar(ctx context.Context, nome string, categoriaAtual categoria.Categoria) (motorista.Motorista, error) {
	motoristaAtual, err := motorista.Novo(casos.dependencias.IDs.Novo(), nome, categoriaAtual, casos.dependencias.Relogio.Agora())
	if err != nil {
		return motorista.Motorista{}, err
	}
	return motoristaAtual, casos.dependencias.Motoristas.Salvar(ctx, motoristaAtual)
}

func (casos *CasosMotorista) Consultar(ctx context.Context, id string) (motorista.Motorista, error) {
	return casos.dependencias.Motoristas.Buscar(ctx, id)
}

func (casos *CasosMotorista) Metas(ctx context.Context, id string) (motorista.Metas, error) {
	motoristaAtual, err := casos.dependencias.Motoristas.Buscar(ctx, id)
	return motoristaAtual.Metas(), err
}

func (casos *CasosMotorista) Carteira(ctx context.Context, id string) (carteira.Carteira, error) {
	motorista, err := casos.dependencias.Motoristas.Buscar(ctx, id)
	return motorista.Carteira, err
}

// RecarregarCreditos: protótipo. Depois a recarga vem confirmada pelo gateway (Pix).
func (casos *CasosMotorista) RecarregarCreditos(ctx context.Context, id string, valor int64) (carteira.Carteira, error) {
	var motoristaAtual motorista.Motorista
	err := casos.alterar(ctx, id, func(motoristaEmEdicao *motorista.Motorista) error {
		err := motoristaEmEdicao.RecarregarCreditos(valor, casos.dependencias.Relogio.Agora())
		motoristaAtual = *motoristaEmEdicao
		return err
	})
	return motoristaAtual.Carteira, err
}

// DefinirOnline coloca o motorista no mapa de despacho ou tira dele.
func (casos *CasosMotorista) DefinirOnline(ctx context.Context, id string, online bool, posicao geo.Ponto) error {
	return casos.alterar(ctx, id, func(motoristaAtual *motorista.Motorista) error {
		if !online {
			motoristaAtual.FicarOffline()
			return casos.dependencias.Localizador.Remover(ctx, motoristaAtual.ID)
		}
		if err := motoristaAtual.FicarOnline(); err != nil {
			return err
		}
		return casos.dependencias.Localizador.Atualizar(ctx, motoristaAtual.ID, posicao)
	})
}

// AtualizarLocalizacao recebe o GPS do app; só vale para quem está online.
func (casos *CasosMotorista) AtualizarLocalizacao(ctx context.Context, id string, posicao geo.Ponto) error {
	motorista, err := casos.dependencias.Motoristas.Buscar(ctx, id)
	if err != nil || !motorista.Online {
		return err
	}
	return casos.dependencias.Localizador.Atualizar(ctx, id, posicao)
}

// DefinirChavePix guarda a chave em que o motorista recebe os Pix das corridas.
func (casos *CasosMotorista) DefinirChavePix(ctx context.Context, id, chave string) (motorista.Motorista, error) {
	var motoristaAtual motorista.Motorista
	err := casos.alterar(ctx, id, func(motoristaEmEdicao *motorista.Motorista) error {
		if err := motoristaEmEdicao.DefinirChavePix(chave); err != nil {
			return err
		}
		motoristaAtual = *motoristaEmEdicao
		return nil
	})
	return motoristaAtual, err
}

// alterar carrega, aplica a mudança e grava, numa transação.
func (casos *CasosMotorista) alterar(ctx context.Context, id string, mudanca func(*motorista.Motorista) error) error {
	return alterarMotorista(ctx, casos.dependencias, id, mudanca)
}

func alterarMotorista(ctx context.Context, dependencias Dependencias, id string, mudanca func(*motorista.Motorista) error) error {
	return dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		motorista, err := dependencias.Motoristas.Buscar(ctx, id)
		if err != nil {
			return err
		}
		if err := mudanca(&motorista); err != nil {
			return err
		}
		return dependencias.Motoristas.Salvar(ctx, motorista)
	})
}

// TamanhoMaximoFoto limita cada foto de documento (5 MB).
const TamanhoMaximoFoto = 5 << 20

// AtualizarCadastro grava CPF, veículo e CNH. Se o motorista estava aprovado e
// algo mudou, ele volta para a análise.
func (casos *CasosMotorista) AtualizarCadastro(ctx context.Context, id string, dados motorista.DadosDoCadastro) (motoristaAtual motorista.Motorista, err error) {
	err = casos.alterar(ctx, id, func(motoristaEmEdicao *motorista.Motorista) error {
		if err := motoristaEmEdicao.AtualizarCadastro(dados, casos.dependencias.Relogio.Agora()); err != nil {
			return err
		}
		emUso, err := casos.dependencias.Motoristas.CPFEmUso(ctx, motoristaEmEdicao.Cadastro.CPF, id)
		if err != nil {
			return err
		}
		if emUso {
			return ErrCPFDeOutroMotorista
		}
		motoristaAtual = *motoristaEmEdicao
		return nil
	})
	return motoristaAtual, err
}

// EnviarFoto guarda a foto da CNH ou do CRLV. tipo é o formato detectado nos
// próprios bytes (image/jpeg ou image/png), não o que o app declarou.
func (casos *CasosMotorista) EnviarFoto(ctx context.Context, id string, foto motorista.Foto, tipo string, dados []byte) (motoristaAtual motorista.Motorista, err error) {
	extensao, ok := extensaoDaFoto[tipo]
	if !ok || len(dados) == 0 || len(dados) > TamanhoMaximoFoto {
		return motorista.Motorista{}, ErrFotoInvalida
	}
	if _, err := casos.dependencias.Motoristas.Buscar(ctx, id); err != nil {
		return motorista.Motorista{}, err
	}
	// Nome novo a cada envio: a foto anterior fica guardada como histórico.
	chave := "motoristas/" + id + "/" + string(foto) + "-" + casos.dependencias.IDs.Novo() + extensao
	if err := casos.dependencias.Arquivos.Salvar(ctx, chave, dados); err != nil {
		return motorista.Motorista{}, err
	}
	err = casos.alterar(ctx, id, func(motoristaEmEdicao *motorista.Motorista) error {
		motoristaEmEdicao.DefinirFoto(foto, chave)
		motoristaAtual = *motoristaEmEdicao
		return nil
	})
	return motoristaAtual, err
}

var extensaoDaFoto = map[string]string{"image/jpeg": ".jpg", "image/png": ".png"}

// TipoDaFoto devolve o formato pelo nome do arquivo guardado.
func TipoDaFoto(chave string) string {
	for tipo, extensao := range extensaoDaFoto {
		if strings.HasSuffix(chave, extensao) {
			return tipo
		}
	}
	return "application/octet-stream"
}
