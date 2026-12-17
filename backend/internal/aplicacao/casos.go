package aplicacao

// Dependencias são as portas e regras que os casos de uso recebem prontas
// (montadas em cmd/api, a raiz de composição).
type Dependencias struct {
	Corridas    RepositorioCorridas
	Motoristas  RepositorioMotoristas
	Passageiros RepositorioPassageiros
	Empresas    RepositorioEmpresas
	Vinculos    RepositorioVinculos
	Contas      RepositorioContas
	Tarifas     RepositorioTarifas
	Arquivos    Arquivos
	Senhas      Senhas
	Tokens      Tokens
	Transacoes  Transacoes
	Localizador Localizador
	Rotas       Rotas
	Enderecos   Enderecos
	Pagamentos  GatewayPagamento
	Financeiro  RepositorioFinanceiro
	Eventos     PublicadorEventos
	Pix         GeradorPix
	Relogio     Relogio
	IDs         GeradorID
	Regras      Regras
}

// Casos agrupa os casos de uso por ator.
type Casos struct {
	Corridas    *CasosCorrida
	Motoristas  *CasosMotorista
	Passageiros *CasosPassageiro
	Admin       *CasosAdmin
	Acesso      *CasosAcesso
	Mapa        *CasosMapa
	Pagamentos  *CasosPagamentos
}

func NovosCasos(dependencias Dependencias) Casos {
	return Casos{
		Corridas:    &CasosCorrida{dependencias},
		Motoristas:  &CasosMotorista{dependencias},
		Passageiros: &CasosPassageiro{dependencias},
		Admin:       &CasosAdmin{dependencias},
		Acesso:      &CasosAcesso{dependencias},
		Mapa:        &CasosMapa{dependencias},
		Pagamentos:  &CasosPagamentos{dependencias},
	}
}
