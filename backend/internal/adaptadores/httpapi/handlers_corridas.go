package httpapi

import (
	"context"
	"net/http"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

func (servidor *Servidor) categorias(resposta http.ResponseWriter, _ *http.Request) {
	out := make([]categoriaDTO, 0, len(categoria.Todas))
	for _, categoriaAtual := range categoria.Todas {
		out = append(out, paraCategoria(categoriaAtual.Info()))
	}
	responder(resposta, http.StatusOK, out)
}

func (servidor *Servidor) estimar(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		Origem  pontoDTO `json:"origem"`
		Destino pontoDTO `json:"destino"`
		// Opcional: "faturada" usa a tabela das empresas.
		FormaPagamento string `json:"formaPagamento"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	forma, err := pagamento.ParseForma(entrada.FormaPagamento)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	estimativas, err := servidor.casos.Corridas.Estimar(requisicao.Context(), entrada.Origem.dominio(), entrada.Destino.dominio(), forma)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraEstimativas(estimativas))
}

func (servidor *Servidor) solicitar(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		Categoria       string   `json:"categoria"`
		Origem          pontoDTO `json:"origem"`
		Destino         pontoDTO `json:"destino"`
		FormaPagamento  string   `json:"formaPagamento"`
		Faturada        bool     `json:"faturada"` // formato antigo de "faturada"
		EnderecoOrigem  string   `json:"enderecoOrigem"`
		EnderecoDestino string   `json:"enderecoDestino"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	cat, err := categoria.Parse(entrada.Categoria)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	if entrada.Faturada && entrada.FormaPagamento == "" {
		entrada.FormaPagamento = string(pagamento.Faturada)
	}
	forma, err := pagamento.ParseForma(entrada.FormaPagamento)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	corrida, err := servidor.casos.Corridas.Solicitar(requisicao.Context(), aplicacao.PedidoCorrida{
		PassageiroID: sessaoDe(requisicao).DonoID, Categoria: cat,
		EnderecoOrigem: entrada.EnderecoOrigem, EnderecoDestino: entrada.EnderecoDestino,
		Origem: entrada.Origem.dominio(), Destino: entrada.Destino.dominio(), Pagamento: forma,
	})
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusCreated, paraCorrida(corrida))
}

// abrirNaRua: o motorista liga a bandeira com o passageiro no carro.
func (servidor *Servidor) abrirNaRua(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		Origem          pontoDTO    `json:"origem"`
		Destino         pontoDTO    `json:"destino"`
		Paradas         []paradaDTO `json:"paradas"`
		Passageiros     int         `json:"passageiros"`
		FormaPagamento  string      `json:"formaPagamento"`
		EnderecoOrigem  string      `json:"enderecoOrigem"`
		EnderecoDestino string      `json:"enderecoDestino"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	forma, err := pagamento.ParseForma(entrada.FormaPagamento)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	if len(entrada.Paradas) > corrida.MaxParadas {
		responderErro(resposta, corrida.ErrParadas)
		return
	}
	paradas := make([]corrida.Parada, 0, len(entrada.Paradas))
	for _, parada := range entrada.Paradas {
		paradas = append(paradas, corrida.Parada{Ponto: parada.Ponto.dominio(), Endereco: parada.Endereco})
	}
	corridaAtual, err := servidor.casos.Corridas.AbrirNaRua(requisicao.Context(), aplicacao.PedidoDaRua{
		MotoristaID: requisicao.PathValue("id"), Origem: entrada.Origem.dominio(), Destino: entrada.Destino.dominio(),
		Paradas: paradas, Passageiros: entrada.Passageiros, Pagamento: forma,
		EnderecoOrigem: entrada.EnderecoOrigem, EnderecoDestino: entrada.EnderecoDestino,
	})
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusCreated, paraCorrida(corridaAtual))
}

func (servidor *Servidor) corrida(resposta http.ResponseWriter, requisicao *http.Request) {
	responderCorrida(resposta)(servidor.casos.Corridas.Consultar(requisicao.Context(), requisicao.PathValue("id")))
}

type acaoMotorista func(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error)

// acaoDoMotorista usa o motorista logado (o token), nunca um id vindo do corpo.
func (servidor *Servidor) acaoDoMotorista(acao acaoMotorista) http.HandlerFunc {
	return func(resposta http.ResponseWriter, requisicao *http.Request) {
		responderCorrida(resposta)(acao(requisicao.Context(), requisicao.PathValue("id"), sessaoDe(requisicao).DonoID))
	}
}

func (servidor *Servidor) cancelarPeloPassageiro(resposta http.ResponseWriter, requisicao *http.Request) {
	responderCorrida(resposta)(servidor.casos.Corridas.CancelarPeloPassageiro(requisicao.Context(), requisicao.PathValue("id")))
}

func (servidor *Servidor) avaliar(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		Nota int `json:"nota"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	responderCorrida(resposta)(servidor.casos.Corridas.Avaliar(requisicao.Context(), requisicao.PathValue("id"), entrada.Nota))
}

// pagarEmDinheiro: o passageiro avisa que vai pagar em dinheiro ao motorista.
func (servidor *Servidor) pagarEmDinheiro(resposta http.ResponseWriter, requisicao *http.Request) {
	responderCorrida(resposta)(servidor.casos.Corridas.PagarEmDinheiro(requisicao.Context(), requisicao.PathValue("id")))
}

// pixDaCorrida devolve o Pix Copia e Cola. ?valor= (centavos) troca o valor;
// sem ele, vale o preço final da corrida.
func (servidor *Servidor) pixDaCorrida(resposta http.ResponseWriter, requisicao *http.Request) {
	valor, err := centavosDaQuery(requisicao)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	codigo, err := servidor.casos.Corridas.PixDaCorrida(requisicao.Context(), requisicao.PathValue("id"), valor)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, map[string]string{"copiaECola": codigo})
}

// responderCorrida evita repetir o "se deu erro responde erro, senão a corrida".
func responderCorrida(resposta http.ResponseWriter) func(corrida.Corrida, error) {
	return func(corridaAtual corrida.Corrida, err error) {
		if err != nil {
			responderErro(resposta, err)
			return
		}
		responder(resposta, http.StatusOK, paraCorrida(corridaAtual))
	}
}
