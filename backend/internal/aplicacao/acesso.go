package aplicacao

import (
	"context"
	"errors"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

// CasosAcesso cuidam do cadastro e do login com telefone e senha.
type CasosAcesso struct{ dependencias Dependencias }

// Acesso é o que o app recebe ao entrar: o token e quem está logado.
type Acesso struct {
	Token  string
	Sessao Sessao
}

// CadastrarPassageiro cria o passageiro e a conta dele, e já entra.
// O CPF é obrigatório e não pode já estar em outro cadastro.
func (casos *CasosAcesso) CadastrarPassageiro(ctx context.Context, nome, telefone, documento, senha string) (Acesso, error) {
	if _, err := passageiro.Novo("", documento); err != nil {
		return Acesso{}, err // confere o CPF antes de gastar tempo com a senha
	}
	return casos.cadastrar(ctx, conta.Passageiro, nome, telefone, senha, func(ctx context.Context, id string) error {
		passageiroAtual, err := passageiro.Novo(id, documento)
		if err != nil {
			return err
		}
		return casos.dependencias.Passageiros.Salvar(ctx, passageiroAtual)
	})
}

// CadastrarMotorista cria o motorista (pendente de aprovação) e a conta dele.
func (casos *CasosAcesso) CadastrarMotorista(ctx context.Context, nome, telefone, senha string, categoriaAtual categoria.Categoria) (Acesso, error) {
	return casos.cadastrar(ctx, conta.Motorista, nome, telefone, senha, func(ctx context.Context, id string) error {
		motoristaAtual, err := motorista.Novo(id, nome, categoriaAtual, casos.dependencias.Relogio.Agora())
		if err != nil {
			return err
		}
		return casos.dependencias.Motoristas.Salvar(ctx, motoristaAtual)
	})
}

// CriarContaParaMotorista dá login a um motorista que já existe (usado nos
// dados de demonstração).
func (casos *CasosAcesso) CriarContaParaMotorista(ctx context.Context, motoristaID, telefone, senha string) error {
	motorista, err := casos.dependencias.Motoristas.Buscar(ctx, motoristaID)
	if err != nil {
		return err
	}
	_, err = casos.criarConta(ctx, conta.Motorista, motorista.Nome, telefone, senha, motoristaID)
	return err
}

// GarantirAdmin cria a conta da administração, ou troca a senha dela, com o
// telefone e a senha da configuração.
func (casos *CasosAcesso) GarantirAdmin(ctx context.Context, telefone, senha string) error {
	tel, err := conta.NormalizarTelefone(telefone)
	if err != nil {
		return err
	}
	if err := conta.ValidarSenha(senha); err != nil {
		return err
	}
	hash, err := casos.dependencias.Senhas.Gerar(senha)
	if err != nil {
		return err
	}
	return casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		contaAtual, err := casos.dependencias.Contas.BuscarPorTelefone(ctx, conta.Admin, tel)
		if errors.Is(err, ErrNaoEncontrado) {
			contaAtual, err = conta.Nova(casos.dependencias.IDs.Novo(), conta.Admin, tel, "Administração", hash, "", casos.dependencias.Relogio.Agora())
			if err != nil {
				return err
			}
			return casos.dependencias.Contas.Criar(ctx, contaAtual)
		}
		if err != nil {
			return err
		}
		contaAtual.SenhaHash = hash
		return casos.dependencias.Contas.Salvar(ctx, contaAtual)
	})
}

// CadastrarAdmin cria uma conta de admin. O primeiro admin pode ser criado
// sem login, mas só quando ainda não existe nenhum (e o HTTP só aceita isso
// vindo do próprio computador). Depois, só um admin logado cria outro.
func (casos *CasosAcesso) CadastrarAdmin(ctx context.Context, quem *Sessao, nome, telefone, senha string) (Acesso, error) {
	var contaAtual conta.Conta
	err := casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if quem == nil || quem.Papel != conta.Admin {
			existe, err := casos.dependencias.Contas.ExistePapel(ctx, conta.Admin)
			if err != nil {
				return err
			}
			if existe {
				return ErrJaTemAdmin
			}
		}
		var err error
		contaAtual, err = casos.criarConta(ctx, conta.Admin, nome, telefone, senha, "")
		return err
	})
	if err != nil {
		return Acesso{}, err
	}
	return casos.acesso(contaAtual)
}

// Entrar confere telefone e senha e devolve um token novo.
func (casos *CasosAcesso) Entrar(ctx context.Context, papel conta.Papel, telefone, senha string) (Acesso, error) {
	tel, err := conta.NormalizarTelefone(telefone)
	if err != nil {
		return Acesso{}, ErrLoginInvalido
	}
	contaAtual, err := casos.dependencias.Contas.BuscarPorTelefone(ctx, papel, tel)
	if errors.Is(err, ErrNaoEncontrado) {
		_, _ = casos.dependencias.Senhas.Gerar(senha) // demora o mesmo com ou sem conta: não revela quem é cadastrado
		return Acesso{}, ErrLoginInvalido
	}
	if err != nil {
		return Acesso{}, err
	}
	if !casos.dependencias.Senhas.Conferir(contaAtual.SenhaHash, senha) {
		return Acesso{}, ErrLoginInvalido
	}
	return casos.acesso(contaAtual)
}

// LerSessao confere o token que veio no pedido.
func (casos *CasosAcesso) LerSessao(token string) (Sessao, error) {
	if token == "" {
		return Sessao{}, ErrSemAcesso
	}
	sessao, err := casos.dependencias.Tokens.Ler(token)
	if err != nil {
		return Sessao{}, ErrSemAcesso
	}
	return sessao, nil
}

func (casos *CasosAcesso) cadastrar(ctx context.Context, papel conta.Papel, nome, telefone, senha string,
	criarDono func(ctx context.Context, id string) error) (Acesso, error) {
	var contaAtual conta.Conta
	err := casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		donoID := casos.dependencias.IDs.Novo()
		var err error
		if contaAtual, err = casos.criarConta(ctx, papel, nome, telefone, senha, donoID); err != nil {
			return err
		}
		return criarDono(ctx, donoID)
	})
	if err != nil {
		return Acesso{}, err
	}
	return casos.acesso(contaAtual)
}

func (casos *CasosAcesso) criarConta(ctx context.Context, papel conta.Papel, nome, telefone, senha, donoID string) (conta.Conta, error) {
	if err := conta.ValidarSenha(senha); err != nil {
		return conta.Conta{}, err
	}
	contaAtual, err := conta.Nova(casos.dependencias.IDs.Novo(), papel, telefone, nome, "", donoID, casos.dependencias.Relogio.Agora())
	if err != nil {
		return conta.Conta{}, err
	}
	if contaAtual.SenhaHash, err = casos.dependencias.Senhas.Gerar(senha); err != nil {
		return conta.Conta{}, err
	}
	return contaAtual, casos.dependencias.Contas.Criar(ctx, contaAtual)
}

func (casos *CasosAcesso) acesso(contaAtual conta.Conta) (Acesso, error) {
	sessao := Sessao{ContaID: contaAtual.ID, Papel: contaAtual.Papel, DonoID: contaAtual.DonoID, Nome: contaAtual.Nome}
	token, err := casos.dependencias.Tokens.Emitir(sessao)
	return Acesso{Token: token, Sessao: sessao}, err
}
