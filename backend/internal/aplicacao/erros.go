package aplicacao

import "errors"

var (
	ErrNaoEncontrado       = errors.New("não encontrado")
	ErrValorInvalido       = errors.New("valor deve ser maior que zero")
	ErrSemPix              = errors.New("esta corrida não é paga ao motorista (saldo ou faturada)")
	ErrSemChavePix         = errors.New("chave Pix não cadastrada")
	ErrSemMotorista        = errors.New("a corrida ainda não tem motorista")
	ErrCartaoRecusado      = errors.New("pagamento recusado pela operadora")
	ErrTokenInvalido       = errors.New("token de cartão inválido")
	ErrTelefoneEmUso       = errors.New("este telefone já tem cadastro: use Entrar")
	ErrCPFEmUso            = errors.New("este CPF já tem cadastro: use Entrar")
	ErrCNPJEmUso           = errors.New("este CNPJ já tem cadastro")
	ErrJaVinculado         = errors.New("este passageiro já está ligado a uma empresa: desligue antes de ligar a outra")
	ErrLoginInvalido       = errors.New("telefone ou senha incorretos")
	ErrSemAcesso           = errors.New("faça login para continuar")
	ErrProibido            = errors.New("você não tem permissão para isso")
	ErrJaTemAdmin          = errors.New("já existe um admin: entre com ele e cadastre o novo admin logado")
	ErrMapaIndisponivel    = errors.New("serviço de mapas indisponível agora")
	ErrCPFDeOutroMotorista = errors.New("este CPF já está no cadastro de outro motorista")
	ErrFotoInvalida        = errors.New("envie a foto em JPEG ou PNG, com até 5 MB")
	ErrSemFoto             = errors.New("o motorista ainda não enviou esta foto")
	ErrWebhookInvalido     = errors.New("aviso de pagamento com assinatura inválida")
	ErrRecebedorInativo    = errors.New("o motorista ainda não está cadastrado para receber pelo provedor")
	ErrDadosRecebedor      = errors.New("para receber pelo provedor o motorista precisa de CPF e chave Pix no cadastro")
)
