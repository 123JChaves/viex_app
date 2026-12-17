package httpapi

import (
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

func (servidor *Servidor) motorista(resposta http.ResponseWriter, requisicao *http.Request) {
	motoristaAtual, err := servidor.casos.Motoristas.Consultar(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraMotorista(motoristaAtual))
}

func (servidor *Servidor) metas(resposta http.ResponseWriter, requisicao *http.Request) {
	metasDoMotorista, err := servidor.casos.Motoristas.Metas(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraMetas(metasDoMotorista))
}

func (servidor *Servidor) carteiraDoMotorista(resposta http.ResponseWriter, requisicao *http.Request) {
	carteira, err := servidor.casos.Motoristas.Carteira(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraCarteira(carteira))
}

func (servidor *Servidor) recarregarCreditos(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		Valor int64 `json:"valor"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	carteira, err := servidor.casos.Motoristas.RecarregarCreditos(requisicao.Context(), requisicao.PathValue("id"), entrada.Valor)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraCarteira(carteira))
}

func (servidor *Servidor) definirOnline(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		Online  bool     `json:"online"`
		Posicao pontoDTO `json:"posicao"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	if err := servidor.casos.Motoristas.DefinirOnline(requisicao.Context(), requisicao.PathValue("id"), entrada.Online, entrada.Posicao.dominio()); err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, map[string]bool{"online": entrada.Online})
}

func (servidor *Servidor) atualizarLocalizacao(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada pontoDTO
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	if err := servidor.casos.Motoristas.AtualizarLocalizacao(requisicao.Context(), requisicao.PathValue("id"), entrada.dominio()); err != nil {
		responderErro(resposta, err)
		return
	}
	resposta.WriteHeader(http.StatusNoContent)
}

// corridaDoMotorista devolve a corrida em curso ou a oferta pendente, e 204
// quando não há nenhuma. Depois isto vira push por WebSocket.
func (servidor *Servidor) corridaDoMotorista(resposta http.ResponseWriter, requisicao *http.Request) {
	corrida, ok, err := servidor.casos.Corridas.DoMotorista(requisicao.Context(), requisicao.PathValue("id"))
	switch {
	case err != nil:
		responderErro(resposta, err)
	case !ok:
		resposta.WriteHeader(http.StatusNoContent)
	default:
		responder(resposta, http.StatusOK, paraCorrida(corrida))
	}
}

// pendenciasDoMotorista: chamadas que ele não assumiu e ainda estão livres.
func (servidor *Servidor) pendenciasDoMotorista(resposta http.ResponseWriter, requisicao *http.Request) {
	pendentes, err := servidor.casos.Corridas.Pendencias(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	lista := make([]corridaDTO, 0, len(pendentes))
	for _, pendente := range pendentes {
		lista = append(lista, paraCorrida(pendente))
	}
	responder(resposta, http.StatusOK, lista)
}

func (servidor *Servidor) definirChavePix(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		Chave string `json:"chave"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	motorista, err := servidor.casos.Motoristas.DefinirChavePix(requisicao.Context(), requisicao.PathValue("id"), entrada.Chave)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, map[string]string{"chavePix": motorista.ChavePix})
}

// atualizarCadastro recebe CPF, veículo e CNH preenchidos no app.
func (servidor *Servidor) atualizarCadastro(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		CPF          string `json:"cpf"`
		Placa        string `json:"placa"`
		Marca        string `json:"marca"`
		Modelo       string `json:"modelo"`
		Cor          string `json:"cor"`
		Ano          int    `json:"ano"`
		CNHNumero    string `json:"cnhNumero"`
		CNHCategoria string `json:"cnhCategoria"`
		CNHValidade  string `json:"cnhValidade"` // AAAA-MM-DD ou DD/MM/AAAA
		CNHEAR       bool   `json:"cnhEar"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	validade, ok := lerData(entrada.CNHValidade)
	if !ok {
		responder(resposta, http.StatusBadRequest, map[string]string{"erro": "informe a validade da CNH (dia/mês/ano)"})
		return
	}
	motoristaAtual, err := servidor.casos.Motoristas.AtualizarCadastro(requisicao.Context(), requisicao.PathValue("id"), motorista.DadosDoCadastro{
		CPF: entrada.CPF, Placa: entrada.Placa, Marca: entrada.Marca, Modelo: entrada.Modelo, Cor: entrada.Cor, Ano: entrada.Ano,
		CNHNumero: entrada.CNHNumero, CNHCategoria: entrada.CNHCategoria, CNHValidade: validade, CNHEAR: entrada.CNHEAR,
	})
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraMotorista(motoristaAtual))
}

func lerData(texto string) (time.Time, bool) {
	texto = strings.TrimSpace(texto)
	for _, formato := range []string{time.DateOnly, "02/01/2006"} {
		if data, err := time.Parse(formato, texto); err == nil {
			return data, true
		}
	}
	return time.Time{}, false
}

// enviarFoto recebe a imagem crua no corpo (PUT). O formato é detectado
// nos bytes; o Content-Type enviado pelo app não é levado em conta.
func (servidor *Servidor) enviarFoto(resposta http.ResponseWriter, requisicao *http.Request) {
	foto, err := motorista.ParseFoto(requisicao.PathValue("foto"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	dados, err := io.ReadAll(http.MaxBytesReader(resposta, requisicao.Body, aplicacao.TamanhoMaximoFoto))
	if err != nil {
		responderErro(resposta, aplicacao.ErrFotoInvalida)
		return
	}
	motoristaAtual, err := servidor.casos.Motoristas.EnviarFoto(requisicao.Context(), requisicao.PathValue("id"), foto, http.DetectContentType(dados), dados)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraMotorista(motoristaAtual))
}
