package httpapi

import (
	"context"
	"net/http"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

func (s *Servidor) categorias(w http.ResponseWriter, _ *http.Request) {
	out := make([]categoriaDTO, 0, len(categoria.Todas))
	for _, c := range categoria.Todas {
		out = append(out, paraCategoria(c.Info()))
	}
	responder(w, http.StatusOK, out)
}

func (s *Servidor) estimar(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Origem  pontoDTO `json:"origem"`
		Destino pontoDTO `json:"destino"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	estimativas, err := s.casos.Corridas.Estimar(r.Context(), in.Origem.dominio(), in.Destino.dominio())
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, paraEstimativas(estimativas))
}

func (s *Servidor) solicitar(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Categoria       string   `json:"categoria"`
		Origem          pontoDTO `json:"origem"`
		Destino         pontoDTO `json:"destino"`
		FormaPagamento  string   `json:"formaPagamento"`
		Faturada        bool     `json:"faturada"` // formato antigo de "faturada"
		EnderecoOrigem  string   `json:"enderecoOrigem"`
		EnderecoDestino string   `json:"enderecoDestino"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	cat, err := categoria.Parse(in.Categoria)
	if err != nil {
		responderErro(w, err)
		return
	}
	if in.Faturada && in.FormaPagamento == "" {
		in.FormaPagamento = string(pagamento.Faturada)
	}
	forma, err := pagamento.ParseForma(in.FormaPagamento)
	if err != nil {
		responderErro(w, err)
		return
	}
	c, err := s.casos.Corridas.Solicitar(r.Context(), aplicacao.PedidoCorrida{
		PassageiroID: sessaoDe(r).DonoID, Categoria: cat,
		EnderecoOrigem: in.EnderecoOrigem, EnderecoDestino: in.EnderecoDestino,
		Origem: in.Origem.dominio(), Destino: in.Destino.dominio(), Pagamento: forma,
	})
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusCreated, paraCorrida(c))
}

func (s *Servidor) corrida(w http.ResponseWriter, r *http.Request) {
	responderCorrida(w)(s.casos.Corridas.Consultar(r.Context(), r.PathValue("id")))
}

type acaoMotorista func(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error)

// acaoDoMotorista usa o motorista logado (o token), nunca um id vindo do corpo.
func (s *Servidor) acaoDoMotorista(acao acaoMotorista) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		responderCorrida(w)(acao(r.Context(), r.PathValue("id"), sessaoDe(r).DonoID))
	}
}

func (s *Servidor) cancelarPeloPassageiro(w http.ResponseWriter, r *http.Request) {
	responderCorrida(w)(s.casos.Corridas.CancelarPeloPassageiro(r.Context(), r.PathValue("id")))
}

func (s *Servidor) avaliar(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nota int `json:"nota"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	responderCorrida(w)(s.casos.Corridas.Avaliar(r.Context(), r.PathValue("id"), in.Nota))
}

// pixDaCorrida devolve o Pix Copia e Cola. ?valor= (centavos) troca o valor;
// sem ele, vale o preço final da corrida.
func (s *Servidor) pixDaCorrida(w http.ResponseWriter, r *http.Request) {
	valor, err := centavosDaQuery(r)
	if err != nil {
		responderErro(w, err)
		return
	}
	codigo, err := s.casos.Corridas.PixDaCorrida(r.Context(), r.PathValue("id"), valor)
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, map[string]string{"copiaECola": codigo})
}

// responderCorrida evita repetir o "se deu erro responde erro, senão a corrida".
func responderCorrida(w http.ResponseWriter) func(corrida.Corrida, error) {
	return func(c corrida.Corrida, err error) {
		if err != nil {
			responderErro(w, err)
			return
		}
		responder(w, http.StatusOK, paraCorrida(c))
	}
}
