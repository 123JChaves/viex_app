package aplicacao

import (
	"context"
	"errors"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
	"github.com/123JChaves/viex_app/backend/internal/dominio/tarifa"
)

// CasosCorrida são os casos de uso do ciclo de vida da corrida.
type CasosCorrida struct{ dependencias Dependencias }

// Estimativa é o preço de um trajeto numa categoria.
type Estimativa struct {
	Categoria categoria.Categoria
	Trajeto   corrida.Trajeto
	Preco     int64
}

// Estimar calcula o preço do trajeto em todas as categorias. Na forma
// faturada vale a tabela das empresas.
func (casos *CasosCorrida) Estimar(ctx context.Context, origem, destino geo.Ponto, forma pagamento.Forma) ([]Estimativa, error) {
	trajeto, err := casos.dependencias.Rotas.Calcular(ctx, origem, destino)
	if err != nil {
		return nil, err
	}
	out := make([]Estimativa, 0, len(categoria.Todas))
	for _, categoriaAtual := range categoria.Todas {
		preco, err := casos.preco(ctx, categoriaAtual, forma, trajeto)
		if err != nil {
			return nil, err
		}
		out = append(out, Estimativa{categoriaAtual, trajeto, preco})
	}
	return out, nil
}

// PedidoCorrida é o que o passageiro envia ao pedir uma corrida.
type PedidoCorrida struct {
	PassageiroID string
	Categoria    categoria.Categoria
	Origem       geo.Ponto
	Destino      geo.Ponto
	Pagamento    pagamento.Forma
	// Endereços em texto (opcionais), para relatórios e para o motorista.
	EnderecoOrigem  string
	EnderecoDestino string
}

// Solicitar cria a corrida e a oferece ao motorista elegível mais próximo.
// Paga com saldo, o preço fica reservado na carteira do passageiro desde já.
func (casos *CasosCorrida) Solicitar(ctx context.Context, pedido PedidoCorrida) (corrida.Corrida, error) {
	trajeto, err := casos.dependencias.Rotas.Calcular(ctx, pedido.Origem, pedido.Destino)
	if err != nil {
		return corrida.Corrida{}, err
	}
	preco, err := casos.preco(ctx, pedido.Categoria, pedido.Pagamento, trajeto)
	if err != nil {
		return corrida.Corrida{}, err
	}
	agora := casos.dependencias.Relogio.Agora()
	corridaAtual := corrida.Nova(casos.dependencias.IDs.Novo(), pedido.PassageiroID, pedido.Categoria, trajeto, preco, corrida.TaxaVIEX(preco, casos.dependencias.Regras.TaxaBP), pedido.Pagamento, agora)
	if err := corridaAtual.DefinirEnderecos(pedido.EnderecoOrigem, pedido.EnderecoDestino); err != nil {
		return corrida.Corrida{}, err
	}

	err = casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if corridaAtual.Pagamento == pagamento.Faturada {
			empresaID, err := casos.empresaQueFatura(ctx, pedido.PassageiroID)
			if err != nil {
				return err
			}
			corridaAtual.EmpresaID = empresaID
		}
		if corridaAtual.Pagamento == pagamento.Saldo {
			if err := casos.reservarNoSaldo(ctx, corridaAtual); err != nil {
				return err
			}
		}
		if err := casos.dependencias.despachar(ctx, &corridaAtual); err != nil {
			return err
		}
		return casos.dependencias.Corridas.Salvar(ctx, corridaAtual)
	})
	return corridaAtual, err
}

// PedidoDaRua é a corrida que o motorista abre com o passageiro no carro:
// origem, destino, até 3 paradas no caminho e quantos passageiros (1 a 4).
type PedidoDaRua struct {
	MotoristaID     string
	Origem          geo.Ponto
	Destino         geo.Ponto
	Paradas         []corrida.Parada
	Passageiros     int
	Pagamento       pagamento.Forma
	EnderecoOrigem  string
	EnderecoDestino string
}

// AbrirNaRua liga a bandeira: calcula a rota passando pelas paradas, cobra
// pela tabela da categoria do motorista e já começa a corrida em andamento.
// A taxa do VIEX sai dos créditos do motorista ao finalizar, como nas
// corridas pagas na hora.
func (casos *CasosCorrida) AbrirNaRua(ctx context.Context, pedido PedidoDaRua) (corridaAtual corrida.Corrida, err error) {
	if len(pedido.Paradas) > corrida.MaxParadas {
		return corrida.Corrida{}, corrida.ErrParadas
	}
	motoristaAtual, err := casos.dependencias.Motoristas.Buscar(ctx, pedido.MotoristaID)
	if err != nil {
		return corrida.Corrida{}, err
	}
	pontos := []geo.Ponto{pedido.Origem}
	for _, parada := range pedido.Paradas {
		pontos = append(pontos, parada.Ponto)
	}
	pontos = append(pontos, pedido.Destino)
	trechos := make([]corrida.Trajeto, 0, len(pontos)-1)
	for indice := 1; indice < len(pontos); indice++ {
		trecho, err := casos.dependencias.Rotas.Calcular(ctx, pontos[indice-1], pontos[indice])
		if err != nil {
			return corrida.Corrida{}, err
		}
		trechos = append(trechos, trecho)
	}
	trajeto := corrida.JuntarTrechos(trechos)
	preco, err := casos.preco(ctx, motoristaAtual.Categoria, pedido.Pagamento, trajeto)
	if err != nil {
		return corrida.Corrida{}, err
	}
	agora := casos.dependencias.Relogio.Agora()
	corridaAtual, err = corrida.NovaDaRua(casos.dependencias.IDs.Novo(), pedido.MotoristaID, motoristaAtual.Categoria, trajeto, pedido.Paradas,
		pedido.Passageiros, preco, corrida.TaxaVIEX(preco, casos.dependencias.Regras.TaxaBP), pedido.Pagamento, agora)
	if err != nil {
		return corrida.Corrida{}, err
	}
	if err := corridaAtual.DefinirEnderecos(pedido.EnderecoOrigem, pedido.EnderecoDestino); err != nil {
		return corrida.Corrida{}, err
	}
	err = casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		motoristaAtual, err := casos.dependencias.Motoristas.Buscar(ctx, pedido.MotoristaID)
		if err != nil {
			return err
		}
		if err := motoristaAtual.AbrirCorridaDaRua(corridaAtual.Taxa); err != nil {
			return err
		}
		if err := casos.dependencias.Motoristas.Salvar(ctx, motoristaAtual); err != nil {
			return err
		}
		return casos.dependencias.Corridas.Salvar(ctx, corridaAtual)
	})
	return corridaAtual, err
}

func (casos *CasosCorrida) Consultar(ctx context.Context, id string) (corrida.Corrida, error) {
	return casos.dependencias.Corridas.Buscar(ctx, id)
}

// DoMotorista devolve a corrida em curso do motorista ou, se não houver, a
// oferta pendente para ele. ok é falso quando não há nenhuma.
func (casos *CasosCorrida) DoMotorista(ctx context.Context, motoristaID string) (corridaAtual corrida.Corrida, ok bool, err error) {
	if _, err := casos.dependencias.Motoristas.Buscar(ctx, motoristaID); err != nil {
		return corrida.Corrida{}, false, err
	}
	if corridaAtual, ok, err = casos.dependencias.Corridas.EmCursoDoMotorista(ctx, motoristaID); ok || err != nil {
		return corridaAtual, ok, err
	}
	if corridaAtual, ok, err = casos.dependencias.Corridas.OfertadaA(ctx, motoristaID); !ok || err != nil {
		return corridaAtual, ok, err
	}
	if !corridaAtual.OfertaVencida(casos.dependencias.Relogio.Agora(), casos.dependencias.Regras.PrazoOferta) {
		return corridaAtual, true, nil
	}
	// Sem resposta no prazo: a chamada vai para as pendências e segue para o próximo.
	_, err = casos.acaoDoMotorista(ctx, corridaAtual.ID, motoristaID, func(corridaAtual *corrida.Corrida, _ *motorista.Motorista) error {
		if !corridaAtual.OfertaVencida(casos.dependencias.Relogio.Agora(), casos.dependencias.Regras.PrazoOferta) {
			return nil
		}
		return corridaAtual.DeixarPassar(motoristaID)
	})
	return corrida.Corrida{}, false, err
}

// Pendencias: chamadas que passaram pelo motorista, ainda sem motorista,
// feitas nos últimos minutos (Regras.ValidadePendencia). Mais novas primeiro.
func (casos *CasosCorrida) Pendencias(ctx context.Context, motoristaID string) ([]corrida.Corrida, error) {
	motoristaAtual, err := casos.dependencias.Motoristas.Buscar(ctx, motoristaID)
	if err != nil {
		return nil, err
	}
	agora, validade := casos.dependencias.Relogio.Agora(), casos.dependencias.Regras.ValidadePendencia
	recentes, err := casos.dependencias.Corridas.CriadasDesde(ctx, agora.Add(-validade))
	if err != nil {
		return nil, err
	}
	pendentes := []corrida.Corrida{}
	for i := len(recentes) - 1; i >= 0; i-- {
		if recentes[i].PendenteDe(motoristaID, agora, validade) && motoristaAtual.Categoria.Atende(recentes[i].Categoria) {
			pendentes = append(pendentes, recentes[i])
		}
	}
	return pendentes, nil
}

// AssumirPendente: o motorista pega uma chamada das pendências, se ela ainda
// estiver livre e ele puder rodar (online, livre e com créditos).
func (casos *CasosCorrida) AssumirPendente(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error) {
	return casos.acaoDoMotorista(ctx, corridaID, motoristaID, func(corridaAtual *corrida.Corrida, motoristaAtual *motorista.Motorista) error {
		if err := motoristaAtual.PodeAssumir(corridaAtual.Categoria, corridaAtual.Taxa); err != nil {
			return err
		}
		if err := corridaAtual.AssumirPendente(motoristaAtual.ID, casos.dependencias.Relogio.Agora(), casos.dependencias.Regras.ValidadePendencia); err != nil {
			return err
		}
		motoristaAtual.AceitarCorrida()
		return nil
	})
}

func (casos *CasosCorrida) Aceitar(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error) {
	return casos.acaoDoMotorista(ctx, corridaID, motoristaID, func(corridaAtual *corrida.Corrida, motoristaAtual *motorista.Motorista) error {
		if err := corridaAtual.Aceitar(motoristaAtual.ID); err != nil {
			return err
		}
		motoristaAtual.AceitarCorrida()
		return nil
	})
}

// Rejeitar tira 2 pontos do motorista e oferece a corrida ao próximo.
func (casos *CasosCorrida) Rejeitar(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error) {
	return casos.acaoDoMotorista(ctx, corridaID, motoristaID, func(corridaAtual *corrida.Corrida, motoristaAtual *motorista.Motorista) error {
		if err := corridaAtual.Rejeitar(motoristaAtual.ID); err != nil {
			return err
		}
		motoristaAtual.RejeitarCorrida()
		return casos.tirarDoArSeOffline(ctx, *motoristaAtual)
	})
}

// CancelarPeloMotorista tira 10 pontos e devolve a corrida para a fila.
func (casos *CasosCorrida) CancelarPeloMotorista(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error) {
	return casos.acaoDoMotorista(ctx, corridaID, motoristaID, func(corridaAtual *corrida.Corrida, motoristaAtual *motorista.Motorista) error {
		if err := corridaAtual.CancelarPeloMotorista(motoristaAtual.ID); err != nil {
			return err
		}
		motoristaAtual.CancelarCorridaAceita()
		return casos.tirarDoArSeOffline(ctx, *motoristaAtual)
	})
}

func (casos *CasosCorrida) Iniciar(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error) {
	return casos.acaoDoMotorista(ctx, corridaID, motoristaID, func(corridaAtual *corrida.Corrida, _ *motorista.Motorista) error {
		return corridaAtual.Iniciar(motoristaID)
	})
}

// Finalizar encerra a corrida e movimenta os créditos do motorista conforme
// a forma de pagamento (ver motorista.LiquidarCorrida).
func (casos *CasosCorrida) Finalizar(ctx context.Context, corridaID, motoristaID string) (corrida.Corrida, error) {
	return casos.acaoDoMotorista(ctx, corridaID, motoristaID, func(corridaAtual *corrida.Corrida, motoristaAtual *motorista.Motorista) error {
		if err := corridaAtual.Finalizar(motoristaAtual.ID); err != nil {
			return err
		}
		return motoristaAtual.LiquidarCorrida(corridaAtual.ID, corridaAtual.Pagamento, corridaAtual.Preco, corridaAtual.Taxa, casos.dependencias.Relogio.Agora())
	})
}

// CancelarPeloPassageiro libera o motorista e devolve a reserva do saldo.
func (casos *CasosCorrida) CancelarPeloPassageiro(ctx context.Context, corridaID string) (corridaAtual corrida.Corrida, err error) {
	err = casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if corridaAtual, err = casos.dependencias.Corridas.Buscar(ctx, corridaID); err != nil {
			return err
		}
		motoristaID := corridaAtual.MotoristaID
		if err := corridaAtual.CancelarPeloPassageiro(); err != nil {
			return err
		}
		if err := casos.liberarMotorista(ctx, motoristaID); err != nil {
			return err
		}
		if corridaAtual.Pagamento == pagamento.Saldo {
			if err := casos.estornarSaldo(ctx, corridaAtual); err != nil {
				return err
			}
		}
		return casos.dependencias.Corridas.Salvar(ctx, corridaAtual)
	})
	return corridaAtual, err
}

// PosicaoDoMotorista mostra ao passageiro onde está o motorista, só
// enquanto ele vem buscar ou está em viagem. ok é falso sem posição.
func (casos *CasosCorrida) PosicaoDoMotorista(ctx context.Context, corridaID string) (ponto geo.Ponto, ok bool, err error) {
	corridaAtual, err := casos.dependencias.Corridas.Buscar(ctx, corridaID)
	if err != nil || !corridaAtual.EmCurso() {
		return geo.Ponto{}, false, err
	}
	return casos.dependencias.Localizador.Posicao(ctx, corridaAtual.MotoristaID)
}

// PagarEmDinheiro muda a forma para dinheiro (ver corrida.PagarEmDinheiro).
// Se a corrida era paga com saldo, a reserva volta para o passageiro.
func (casos *CasosCorrida) PagarEmDinheiro(ctx context.Context, corridaID string) (corridaAtual corrida.Corrida, err error) {
	err = casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if corridaAtual, err = casos.dependencias.Corridas.Buscar(ctx, corridaID); err != nil {
			return err
		}
		anterior, err := corridaAtual.PagarEmDinheiro()
		if err != nil {
			return err
		}
		if anterior == pagamento.Saldo {
			if err := casos.estornarSaldo(ctx, corridaAtual); err != nil {
				return err
			}
		}
		return casos.dependencias.Corridas.Salvar(ctx, corridaAtual)
	})
	return corridaAtual, err
}

// Avaliar registra a nota do passageiro e soma na média do motorista.
func (casos *CasosCorrida) Avaliar(ctx context.Context, corridaID string, nota int) (corridaAtual corrida.Corrida, err error) {
	err = casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if corridaAtual, err = casos.dependencias.Corridas.Buscar(ctx, corridaID); err != nil {
			return err
		}
		if err := corridaAtual.Avaliar(nota); err != nil {
			return err
		}
		motorista, err := casos.dependencias.Motoristas.Buscar(ctx, corridaAtual.MotoristaID)
		if err != nil {
			return err
		}
		motorista.ReceberAvaliacao(nota)
		if err := casos.dependencias.Motoristas.Salvar(ctx, motorista); err != nil {
			return err
		}
		return casos.dependencias.Corridas.Salvar(ctx, corridaAtual)
	})
	return corridaAtual, err
}

// PixDaCorrida gera o Pix Copia e Cola com a chave do motorista: o dinheiro
// vai direto para a conta dele. valor 0 usa o preço da corrida; outro valor
// (editado pelo motorista) entra no QR, mas a taxa do VIEX continua sobre o
// preço oficial.
func (casos *CasosCorrida) PixDaCorrida(ctx context.Context, corridaID string, valor int64) (string, error) {
	if valor < 0 {
		return "", ErrValorInvalido
	}
	corrida, err := casos.dependencias.Corridas.Buscar(ctx, corridaID)
	if err != nil {
		return "", err
	}
	if !corrida.Pagamento.PagaNaHoraAoMotorista() {
		return "", ErrSemPix
	}
	if corrida.MotoristaID == "" {
		return "", ErrSemMotorista
	}
	motorista, err := casos.dependencias.Motoristas.Buscar(ctx, corrida.MotoristaID)
	if err != nil {
		return "", err
	}
	if motorista.ChavePix == "" {
		return "", ErrSemChavePix
	}
	if valor == 0 {
		valor = corrida.Preco
	}
	return casos.dependencias.Pix.CopiaECola(CobrancaPix{
		Chave: motorista.ChavePix, Nome: motorista.Nome, Cidade: casos.dependencias.Regras.CidadePix,
		Centavos: valor, TxID: "VIEX" + corrida.ID, Descricao: "Corrida VIEX",
	})
}

// acaoDoMotorista carrega corrida e motorista, aplica a regra e grava os dois.
// Se a corrida voltou para a fila, despacha para o próximo motorista.
func (casos *CasosCorrida) acaoDoMotorista(ctx context.Context, corridaID, motoristaID string, regra func(*corrida.Corrida, *motorista.Motorista) error) (corridaAtual corrida.Corrida, err error) {
	err = casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if corridaAtual, err = casos.dependencias.Corridas.Buscar(ctx, corridaID); err != nil {
			return err
		}
		motorista, err := casos.dependencias.Motoristas.Buscar(ctx, motoristaID)
		if err != nil {
			return err
		}
		if err := regra(&corridaAtual, &motorista); err != nil {
			return err
		}
		if corridaAtual.Status == corrida.Procurando && corridaAtual.OfertadaA == "" {
			if err := casos.dependencias.despachar(ctx, &corridaAtual); err != nil {
				return err
			}
		}
		if err := casos.dependencias.Motoristas.Salvar(ctx, motorista); err != nil {
			return err
		}
		return casos.dependencias.Corridas.Salvar(ctx, corridaAtual)
	})
	return corridaAtual, err
}

// preco usa a tabela da categoria ou, se a empresa paga, a das empresas.
func (casos *CasosCorrida) preco(ctx context.Context, categoriaAtual categoria.Categoria, forma pagamento.Forma, trajeto corrida.Trajeto) (int64, error) {
	chave := tarifa.Chave(categoriaAtual)
	if forma == pagamento.Faturada {
		chave = tarifa.Empresas
	}
	tabela, err := tabelaEmUso(ctx, casos.dependencias, chave)
	if err != nil {
		return 0, err
	}
	return tarifa.Estimar(tabela, trajeto.DistanciaM, trajeto.DuracaoS), nil
}

// tabelaEmUso devolve a tabela gravada pelo painel ou, se não houver, a provisória.
func tabelaEmUso(ctx context.Context, dependencias Dependencias, chave tarifa.Chave) (tarifa.Tabela, error) {
	tabela, ok, err := dependencias.Tarifas.Buscar(ctx, chave)
	if err != nil || ok {
		return tabela, err
	}
	return dependencias.Regras.Tarifas[chave], nil
}

func (casos *CasosCorrida) tirarDoArSeOffline(ctx context.Context, motoristaAtual motorista.Motorista) error {
	if motoristaAtual.Online {
		return nil
	}
	return casos.dependencias.Localizador.Remover(ctx, motoristaAtual.ID)
}

func (casos *CasosCorrida) liberarMotorista(ctx context.Context, motoristaID string) error {
	if motoristaID == "" {
		return nil
	}
	motorista, err := casos.dependencias.Motoristas.Buscar(ctx, motoristaID)
	if err != nil {
		return err
	}
	motorista.Liberar()
	return casos.dependencias.Motoristas.Salvar(ctx, motorista)
}

func (casos *CasosCorrida) reservarNoSaldo(ctx context.Context, corridaAtual corrida.Corrida) error {
	passageiro, err := passageiroOuNovo(ctx, casos.dependencias.Passageiros, corridaAtual.PassageiroID)
	if err != nil {
		return err
	}
	if err := passageiro.ReservarCorrida(corridaAtual.ID, corridaAtual.Preco, casos.dependencias.Relogio.Agora()); err != nil {
		return err
	}
	return casos.dependencias.Passageiros.Salvar(ctx, passageiro)
}

func (casos *CasosCorrida) estornarSaldo(ctx context.Context, corridaAtual corrida.Corrida) error {
	passageiro, err := passageiroOuNovo(ctx, casos.dependencias.Passageiros, corridaAtual.PassageiroID)
	if err != nil {
		return err
	}
	if err := passageiro.EstornarCorrida(corridaAtual.ID, corridaAtual.Preco, casos.dependencias.Relogio.Agora()); err != nil {
		return err
	}
	return casos.dependencias.Passageiros.Salvar(ctx, passageiro)
}

// passageiroOuNovo: enquanto não há cadastro de passageiro, o primeiro uso cria.
func passageiroOuNovo(ctx context.Context, repo RepositorioPassageiros, id string) (passageiro.Passageiro, error) {
	passageiroAtual, err := repo.Buscar(ctx, id)
	if errors.Is(err, ErrNaoEncontrado) {
		return passageiro.Passageiro{ID: id}, nil
	}
	return passageiroAtual, err
}

// empresaQueFatura confere que o passageiro é funcionário de uma empresa
// ativa e devolve o id dela, que fica gravado na corrida.
func (casos *CasosCorrida) empresaQueFatura(ctx context.Context, passageiroID string) (string, error) {
	vinculo, ok, err := casos.dependencias.Vinculos.AtivoDoPassageiro(ctx, passageiroID)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", empresa.ErrSemVinculo
	}
	empresaAtual, err := casos.dependencias.Empresas.Buscar(ctx, vinculo.EmpresaID)
	if err != nil {
		return "", err
	}
	if !empresaAtual.Ativa {
		return "", empresa.ErrInativa
	}
	return empresaAtual.ID, nil
}
