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
	Senhas      Senhas
	Tokens      Tokens
	Transacoes  Transacoes
	Localizador Localizador
	Rotas       Rotas
	Gateway     GatewayCartao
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
}

func NovosCasos(d Dependencias) Casos {
	return Casos{
		Corridas:    &CasosCorrida{d},
		Motoristas:  &CasosMotorista{d},
		Passageiros: &CasosPassageiro{d},
		Admin:       &CasosAdmin{d},
		Acesso:      &CasosAcesso{d},
	}
}
