package memoria

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

// tabela é um mapa seguro para uso concorrente que guarda e devolve cópias.
type tabela[T any] struct {
	trava  sync.RWMutex
	linhas map[string]T
	copiar func(T) T
}

func novaTabela[T any](copiar func(T) T) *tabela[T] {
	return &tabela[T]{linhas: map[string]T{}, copiar: copiar}
}

func (registros *tabela[T]) buscar(id string) (T, error) {
	registros.trava.RLock()
	defer registros.trava.RUnlock()
	valor, ok := registros.linhas[id]
	if !ok {
		var zero T
		return zero, aplicacao.ErrNaoEncontrado
	}
	return registros.copiar(valor), nil
}

func (registros *tabela[T]) salvar(id string, valor T) {
	registros.trava.Lock()
	registros.linhas[id] = registros.copiar(valor)
	registros.trava.Unlock()
}

func (registros *tabela[T]) filtrar(manter func(T) bool) []T {
	registros.trava.RLock()
	defer registros.trava.RUnlock()
	out := []T{}
	for _, valor := range registros.linhas {
		if manter(valor) {
			out = append(out, registros.copiar(valor))
		}
	}
	return out
}

func todos[T any](T) bool { return true }

// Corridas

type Corridas struct{ tabela *tabela[corrida.Corrida] }

func NovasCorridas() *Corridas { return &Corridas{novaTabela(corrida.Corrida.Copia)} }

func (repositorio *Corridas) Buscar(_ context.Context, id string) (corrida.Corrida, error) {
	return repositorio.tabela.buscar(id)
}

func (repositorio *Corridas) Salvar(_ context.Context, corridaAtual corrida.Corrida) error {
	repositorio.tabela.salvar(corridaAtual.ID, corridaAtual)
	return nil
}

func (repositorio *Corridas) OfertadaA(_ context.Context, motoristaID string) (corrida.Corrida, bool, error) {
	return primeira(repositorio.tabela.filtrar(func(corridaAtual corrida.Corrida) bool {
		return corridaAtual.Status == corrida.Procurando && corridaAtual.OfertadaA == motoristaID
	}))
}

func (repositorio *Corridas) EmCursoDoMotorista(_ context.Context, motoristaID string) (corrida.Corrida, bool, error) {
	return primeira(repositorio.tabela.filtrar(func(corridaAtual corrida.Corrida) bool {
		return corridaAtual.MotoristaID == motoristaID && corridaAtual.EmCurso()
	}))
}

func (repositorio *Corridas) Recentes(_ context.Context, limite int) ([]corrida.Corrida, error) {
	out := repositorio.tabela.filtrar(todos[corrida.Corrida])
	sort.Slice(out, func(indice, posicao int) bool { return out[indice].CriadaEm.After(out[posicao].CriadaEm) })
	if limite > 0 && len(out) > limite {
		out = out[:limite]
	}
	return out, nil
}

func (repositorio *Corridas) CriadasDesde(_ context.Context, inicio time.Time) ([]corrida.Corrida, error) {
	return repositorio.tabela.filtrar(func(corridaAtual corrida.Corrida) bool { return !corridaAtual.CriadaEm.Before(inicio) }), nil
}

func (repositorio *Corridas) DaEmpresa(_ context.Context, empresaID string, de, ate time.Time, passageiroID string) ([]corrida.Corrida, error) {
	corridas := repositorio.tabela.filtrar(func(corridaAtual corrida.Corrida) bool {
		return corridaAtual.EmpresaID == empresaID && !corridaAtual.CriadaEm.Before(de) && corridaAtual.CriadaEm.Before(ate) &&
			(passageiroID == "" || corridaAtual.PassageiroID == passageiroID)
	})
	sort.Slice(corridas, func(indice, posicao int) bool { return corridas[indice].CriadaEm.After(corridas[posicao].CriadaEm) })
	return corridas, nil
}

func (repositorio *Corridas) ContarEmCurso(_ context.Context) (int, error) {
	return len(repositorio.tabela.filtrar(corrida.Corrida.EmCurso)), nil
}

func primeira(lista []corrida.Corrida) (corrida.Corrida, bool, error) {
	if len(lista) == 0 {
		return corrida.Corrida{}, false, nil
	}
	return lista[0], true, nil
}

// Motoristas

type Motoristas struct{ tabela *tabela[motorista.Motorista] }

func NovosMotoristas() *Motoristas { return &Motoristas{novaTabela(motorista.Motorista.Copia)} }

func (repositorio *Motoristas) Buscar(_ context.Context, id string) (motorista.Motorista, error) {
	return repositorio.tabela.buscar(id)
}

func (repositorio *Motoristas) Salvar(_ context.Context, motoristaAtual motorista.Motorista) error {
	repositorio.tabela.salvar(motoristaAtual.ID, motoristaAtual)
	return nil
}

func (repositorio *Motoristas) Listar(_ context.Context) ([]motorista.Motorista, error) {
	return repositorio.tabela.filtrar(todos[motorista.Motorista]), nil
}

func (repositorio *Motoristas) CPFEmUso(_ context.Context, cpf, excetoID string) (bool, error) {
	outros := repositorio.tabela.filtrar(func(motoristaAtual motorista.Motorista) bool {
		return motoristaAtual.ID != excetoID && motoristaAtual.Cadastro.CPF == cpf
	})
	return cpf != "" && len(outros) > 0, nil
}

// Passageiros

type Passageiros struct {
	tabela *tabela[passageiro.Passageiro]
}

func NovosPassageiros() *Passageiros { return &Passageiros{novaTabela(passageiro.Passageiro.Copia)} }

func (repositorio *Passageiros) Buscar(_ context.Context, id string) (passageiro.Passageiro, error) {
	return repositorio.tabela.buscar(id)
}

func (repositorio *Passageiros) Salvar(_ context.Context, passageiroAtual passageiro.Passageiro) error {
	repositorio.tabela.trava.Lock()
	defer repositorio.tabela.trava.Unlock()
	if passageiroAtual.CPF != "" {
		for id, outro := range repositorio.tabela.linhas {
			if id != passageiroAtual.ID && outro.CPF == passageiroAtual.CPF {
				return aplicacao.ErrCPFEmUso
			}
		}
	}
	repositorio.tabela.linhas[passageiroAtual.ID] = repositorio.tabela.copiar(passageiroAtual)
	return nil
}

// BuscarPorCPF acha o passageiro pelo CPF.
func (repositorio *Passageiros) BuscarPorCPF(_ context.Context, cpf string) (passageiro.Passageiro, error) {
	passageiros := repositorio.tabela.filtrar(func(passageiroAtual passageiro.Passageiro) bool { return cpf != "" && passageiroAtual.CPF == cpf })
	if len(passageiros) == 0 {
		return passageiro.Passageiro{}, aplicacao.ErrNaoEncontrado
	}
	return passageiros[0], nil
}

// Empresas

type Empresas struct {
	tabela *tabela[empresa.Empresa]
}

func NovasEmpresas() *Empresas {
	return &Empresas{novaTabela(func(empresaAtual empresa.Empresa) empresa.Empresa { return empresaAtual })}
}

func (repositorio *Empresas) Buscar(_ context.Context, id string) (empresa.Empresa, error) {
	return repositorio.tabela.buscar(id)
}

func (repositorio *Empresas) Salvar(_ context.Context, empresaAtual empresa.Empresa) error {
	repositorio.tabela.trava.Lock()
	defer repositorio.tabela.trava.Unlock()
	for id, outra := range repositorio.tabela.linhas {
		if id != empresaAtual.ID && outra.CNPJ == empresaAtual.CNPJ {
			return aplicacao.ErrCNPJEmUso
		}
	}
	repositorio.tabela.linhas[empresaAtual.ID] = empresaAtual
	return nil
}

func (repositorio *Empresas) Listar(_ context.Context) ([]empresa.Empresa, error) {
	return repositorio.tabela.filtrar(todos), nil
}

// Vinculos: ligação passageiro-empresa, com histórico.

type Vinculos struct {
	tabela *tabela[empresa.Vinculo]
}

func NovosVinculos() *Vinculos {
	return &Vinculos{novaTabela(func(vinculo empresa.Vinculo) empresa.Vinculo { return vinculo })}
}

func (repositorio *Vinculos) Buscar(_ context.Context, id string) (empresa.Vinculo, error) {
	return repositorio.tabela.buscar(id)
}

func (repositorio *Vinculos) Salvar(_ context.Context, vinculo empresa.Vinculo) error {
	repositorio.tabela.trava.Lock()
	defer repositorio.tabela.trava.Unlock()
	if vinculo.Ativo() {
		for id, outro := range repositorio.tabela.linhas {
			if id != vinculo.ID && outro.Ativo() && outro.PassageiroID == vinculo.PassageiroID {
				return aplicacao.ErrJaVinculado
			}
		}
	}
	repositorio.tabela.linhas[vinculo.ID] = vinculo
	return nil
}

func (repositorio *Vinculos) AtivoDoPassageiro(_ context.Context, passageiroID string) (empresa.Vinculo, bool, error) {
	vinculos := repositorio.tabela.filtrar(func(vinculo empresa.Vinculo) bool { return vinculo.Ativo() && vinculo.PassageiroID == passageiroID })
	if len(vinculos) == 0 {
		return empresa.Vinculo{}, false, nil
	}
	return vinculos[0], true, nil
}

func (repositorio *Vinculos) AtivosDaEmpresa(_ context.Context, empresaID string) ([]empresa.Vinculo, error) {
	return repositorio.tabela.filtrar(func(vinculo empresa.Vinculo) bool { return vinculo.Ativo() && vinculo.EmpresaID == empresaID }), nil
}
