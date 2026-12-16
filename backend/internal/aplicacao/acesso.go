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
type CasosAcesso struct{ d Dependencias }

// Acesso é o que o app recebe ao entrar: o token e quem está logado.
type Acesso struct {
	Token  string
	Sessao Sessao
}

// CadastrarPassageiro cria o passageiro e a conta dele, e já entra.
// O CPF é obrigatório e não pode já estar em outro cadastro.
func (uc *CasosAcesso) CadastrarPassageiro(ctx context.Context, nome, telefone, documento, senha string) (Acesso, error) {
	if _, err := passageiro.Novo("", documento); err != nil {
		return Acesso{}, err // confere o CPF antes de gastar tempo com a senha
	}
	return uc.cadastrar(ctx, conta.Passageiro, nome, telefone, senha, func(ctx context.Context, id string) error {
		p, err := passageiro.Novo(id, documento)
		if err != nil {
			return err
		}
		return uc.d.Passageiros.Salvar(ctx, p)
	})
}

// CadastrarMotorista cria o motorista (pendente de aprovação) e a conta dele.
func (uc *CasosAcesso) CadastrarMotorista(ctx context.Context, nome, telefone, senha string, c categoria.Categoria) (Acesso, error) {
	return uc.cadastrar(ctx, conta.Motorista, nome, telefone, senha, func(ctx context.Context, id string) error {
		m, err := motorista.Novo(id, nome, c, uc.d.Relogio.Agora())
		if err != nil {
			return err
		}
		return uc.d.Motoristas.Salvar(ctx, m)
	})
}

// CriarContaParaMotorista dá login a um motorista que já existe (usado nos
// dados de demonstração).
func (uc *CasosAcesso) CriarContaParaMotorista(ctx context.Context, motoristaID, telefone, senha string) error {
	m, err := uc.d.Motoristas.Buscar(ctx, motoristaID)
	if err != nil {
		return err
	}
	_, err = uc.criarConta(ctx, conta.Motorista, m.Nome, telefone, senha, motoristaID)
	return err
}

// GarantirAdmin cria a conta da administração, ou troca a senha dela, com o
// telefone e a senha da configuração.
func (uc *CasosAcesso) GarantirAdmin(ctx context.Context, telefone, senha string) error {
	tel, err := conta.NormalizarTelefone(telefone)
	if err != nil {
		return err
	}
	if err := conta.ValidarSenha(senha); err != nil {
		return err
	}
	hash, err := uc.d.Senhas.Gerar(senha)
	if err != nil {
		return err
	}
	return uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		c, err := uc.d.Contas.BuscarPorTelefone(ctx, conta.Admin, tel)
		if errors.Is(err, ErrNaoEncontrado) {
			c, err = conta.Nova(uc.d.IDs.Novo(), conta.Admin, tel, "Administração", hash, "", uc.d.Relogio.Agora())
			if err != nil {
				return err
			}
			return uc.d.Contas.Criar(ctx, c)
		}
		if err != nil {
			return err
		}
		c.SenhaHash = hash
		return uc.d.Contas.Salvar(ctx, c)
	})
}

// CadastrarAdmin cria uma conta de admin. O primeiro admin pode ser criado
// sem login, mas só quando ainda não existe nenhum (e o HTTP só aceita isso
// vindo do próprio computador). Depois, só um admin logado cria outro.
func (uc *CasosAcesso) CadastrarAdmin(ctx context.Context, quem *Sessao, nome, telefone, senha string) (Acesso, error) {
	var c conta.Conta
	err := uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if quem == nil || quem.Papel != conta.Admin {
			existe, err := uc.d.Contas.ExistePapel(ctx, conta.Admin)
			if err != nil {
				return err
			}
			if existe {
				return ErrJaTemAdmin
			}
		}
		var err error
		c, err = uc.criarConta(ctx, conta.Admin, nome, telefone, senha, "")
		return err
	})
	if err != nil {
		return Acesso{}, err
	}
	return uc.acesso(c)
}

// Entrar confere telefone e senha e devolve um token novo.
func (uc *CasosAcesso) Entrar(ctx context.Context, papel conta.Papel, telefone, senha string) (Acesso, error) {
	tel, err := conta.NormalizarTelefone(telefone)
	if err != nil {
		return Acesso{}, ErrLoginInvalido
	}
	c, err := uc.d.Contas.BuscarPorTelefone(ctx, papel, tel)
	if errors.Is(err, ErrNaoEncontrado) {
		_, _ = uc.d.Senhas.Gerar(senha) // demora o mesmo com ou sem conta: não revela quem é cadastrado
		return Acesso{}, ErrLoginInvalido
	}
	if err != nil {
		return Acesso{}, err
	}
	if !uc.d.Senhas.Conferir(c.SenhaHash, senha) {
		return Acesso{}, ErrLoginInvalido
	}
	return uc.acesso(c)
}

// LerSessao confere o token que veio no pedido.
func (uc *CasosAcesso) LerSessao(token string) (Sessao, error) {
	if token == "" {
		return Sessao{}, ErrSemAcesso
	}
	s, err := uc.d.Tokens.Ler(token)
	if err != nil {
		return Sessao{}, ErrSemAcesso
	}
	return s, nil
}

func (uc *CasosAcesso) cadastrar(ctx context.Context, papel conta.Papel, nome, telefone, senha string,
	criarDono func(ctx context.Context, id string) error) (Acesso, error) {
	var c conta.Conta
	err := uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		donoID := uc.d.IDs.Novo()
		var err error
		if c, err = uc.criarConta(ctx, papel, nome, telefone, senha, donoID); err != nil {
			return err
		}
		return criarDono(ctx, donoID)
	})
	if err != nil {
		return Acesso{}, err
	}
	return uc.acesso(c)
}

func (uc *CasosAcesso) criarConta(ctx context.Context, papel conta.Papel, nome, telefone, senha, donoID string) (conta.Conta, error) {
	if err := conta.ValidarSenha(senha); err != nil {
		return conta.Conta{}, err
	}
	c, err := conta.Nova(uc.d.IDs.Novo(), papel, telefone, nome, "", donoID, uc.d.Relogio.Agora())
	if err != nil {
		return conta.Conta{}, err
	}
	if c.SenhaHash, err = uc.d.Senhas.Gerar(senha); err != nil {
		return conta.Conta{}, err
	}
	return c, uc.d.Contas.Criar(ctx, c)
}

func (uc *CasosAcesso) acesso(c conta.Conta) (Acesso, error) {
	s := Sessao{ContaID: c.ID, Papel: c.Papel, DonoID: c.DonoID, Nome: c.Nome}
	token, err := uc.d.Tokens.Emitir(s)
	return Acesso{Token: token, Sessao: s}, err
}
