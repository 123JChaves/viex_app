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
	mu     sync.RWMutex
	linhas map[string]T
	copiar func(T) T
}

func novaTabela[T any](copiar func(T) T) *tabela[T] {
	return &tabela[T]{linhas: map[string]T{}, copiar: copiar}
}

func (t *tabela[T]) buscar(id string) (T, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	v, ok := t.linhas[id]
	if !ok {
		var zero T
		return zero, aplicacao.ErrNaoEncontrado
	}
	return t.copiar(v), nil
}

func (t *tabela[T]) salvar(id string, v T) {
	t.mu.Lock()
	t.linhas[id] = t.copiar(v)
	t.mu.Unlock()
}

func (t *tabela[T]) filtrar(manter func(T) bool) []T {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := []T{}
	for _, v := range t.linhas {
		if manter(v) {
			out = append(out, t.copiar(v))
		}
	}
	return out
}

func todos[T any](T) bool { return true }

// Corridas

type Corridas struct{ t *tabela[corrida.Corrida] }

func NovasCorridas() *Corridas { return &Corridas{novaTabela(corrida.Corrida.Copia)} }

func (r *Corridas) Buscar(_ context.Context, id string) (corrida.Corrida, error) {
	return r.t.buscar(id)
}

func (r *Corridas) Salvar(_ context.Context, c corrida.Corrida) error {
	r.t.salvar(c.ID, c)
	return nil
}

func (r *Corridas) OfertadaA(_ context.Context, motoristaID string) (corrida.Corrida, bool, error) {
	return primeira(r.t.filtrar(func(c corrida.Corrida) bool {
		return c.Status == corrida.Procurando && c.OfertadaA == motoristaID
	}))
}

func (r *Corridas) EmCursoDoMotorista(_ context.Context, motoristaID string) (corrida.Corrida, bool, error) {
	return primeira(r.t.filtrar(func(c corrida.Corrida) bool {
		return c.MotoristaID == motoristaID && c.EmCurso()
	}))
}

func (r *Corridas) Recentes(_ context.Context, limite int) ([]corrida.Corrida, error) {
	out := r.t.filtrar(todos[corrida.Corrida])
	sort.Slice(out, func(i, j int) bool { return out[i].CriadaEm.After(out[j].CriadaEm) })
	if limite > 0 && len(out) > limite {
		out = out[:limite]
	}
	return out, nil
}

func (r *Corridas) CriadasDesde(_ context.Context, inicio time.Time) ([]corrida.Corrida, error) {
	return r.t.filtrar(func(c corrida.Corrida) bool { return !c.CriadaEm.Before(inicio) }), nil
}

func (r *Corridas) DaEmpresa(_ context.Context, empresaID string, de, ate time.Time, passageiroID string) ([]corrida.Corrida, error) {
	l := r.t.filtrar(func(c corrida.Corrida) bool {
		return c.EmpresaID == empresaID && !c.CriadaEm.Before(de) && c.CriadaEm.Before(ate) &&
			(passageiroID == "" || c.PassageiroID == passageiroID)
	})
	sort.Slice(l, func(i, j int) bool { return l[i].CriadaEm.After(l[j].CriadaEm) })
	return l, nil
}

func (r *Corridas) ContarEmCurso(_ context.Context) (int, error) {
	return len(r.t.filtrar(corrida.Corrida.EmCurso)), nil
}

func primeira(lista []corrida.Corrida) (corrida.Corrida, bool, error) {
	if len(lista) == 0 {
		return corrida.Corrida{}, false, nil
	}
	return lista[0], true, nil
}

// Motoristas

type Motoristas struct{ t *tabela[motorista.Motorista] }

func NovosMotoristas() *Motoristas { return &Motoristas{novaTabela(motorista.Motorista.Copia)} }

func (r *Motoristas) Buscar(_ context.Context, id string) (motorista.Motorista, error) {
	return r.t.buscar(id)
}

func (r *Motoristas) Salvar(_ context.Context, m motorista.Motorista) error {
	r.t.salvar(m.ID, m)
	return nil
}

func (r *Motoristas) Listar(_ context.Context) ([]motorista.Motorista, error) {
	return r.t.filtrar(todos[motorista.Motorista]), nil
}

// Passageiros

type Passageiros struct {
	t *tabela[passageiro.Passageiro]
}

func NovosPassageiros() *Passageiros { return &Passageiros{novaTabela(passageiro.Passageiro.Copia)} }

func (r *Passageiros) Buscar(_ context.Context, id string) (passageiro.Passageiro, error) {
	return r.t.buscar(id)
}

func (r *Passageiros) Salvar(_ context.Context, p passageiro.Passageiro) error {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	if p.CPF != "" {
		for id, outro := range r.t.linhas {
			if id != p.ID && outro.CPF == p.CPF {
				return aplicacao.ErrCPFEmUso
			}
		}
	}
	r.t.linhas[p.ID] = r.t.copiar(p)
	return nil
}

// BuscarPorCPF acha o passageiro pelo CPF.
func (r *Passageiros) BuscarPorCPF(_ context.Context, cpf string) (passageiro.Passageiro, error) {
	l := r.t.filtrar(func(p passageiro.Passageiro) bool { return cpf != "" && p.CPF == cpf })
	if len(l) == 0 {
		return passageiro.Passageiro{}, aplicacao.ErrNaoEncontrado
	}
	return l[0], nil
}

// Empresas

type Empresas struct {
	t *tabela[empresa.Empresa]
}

func NovasEmpresas() *Empresas {
	return &Empresas{novaTabela(func(e empresa.Empresa) empresa.Empresa { return e })}
}

func (r *Empresas) Buscar(_ context.Context, id string) (empresa.Empresa, error) {
	return r.t.buscar(id)
}

func (r *Empresas) Salvar(_ context.Context, e empresa.Empresa) error {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	for id, outra := range r.t.linhas {
		if id != e.ID && outra.CNPJ == e.CNPJ {
			return aplicacao.ErrCNPJEmUso
		}
	}
	r.t.linhas[e.ID] = e
	return nil
}

func (r *Empresas) Listar(_ context.Context) ([]empresa.Empresa, error) {
	return r.t.filtrar(todos), nil
}

// Vinculos: ligação passageiro-empresa, com histórico.

type Vinculos struct {
	t *tabela[empresa.Vinculo]
}

func NovosVinculos() *Vinculos {
	return &Vinculos{novaTabela(func(v empresa.Vinculo) empresa.Vinculo { return v })}
}

func (r *Vinculos) Buscar(_ context.Context, id string) (empresa.Vinculo, error) {
	return r.t.buscar(id)
}

func (r *Vinculos) Salvar(_ context.Context, v empresa.Vinculo) error {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	if v.Ativo() {
		for id, outro := range r.t.linhas {
			if id != v.ID && outro.Ativo() && outro.PassageiroID == v.PassageiroID {
				return aplicacao.ErrJaVinculado
			}
		}
	}
	r.t.linhas[v.ID] = v
	return nil
}

func (r *Vinculos) AtivoDoPassageiro(_ context.Context, passageiroID string) (empresa.Vinculo, bool, error) {
	l := r.t.filtrar(func(v empresa.Vinculo) bool { return v.Ativo() && v.PassageiroID == passageiroID })
	if len(l) == 0 {
		return empresa.Vinculo{}, false, nil
	}
	return l[0], true, nil
}

func (r *Vinculos) AtivosDaEmpresa(_ context.Context, empresaID string) ([]empresa.Vinculo, error) {
	return r.t.filtrar(func(v empresa.Vinculo) bool { return v.Ativo() && v.EmpresaID == empresaID }), nil
}
