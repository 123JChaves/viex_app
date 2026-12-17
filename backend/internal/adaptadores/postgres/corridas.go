package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

type Corridas struct{ banco *Banco }

func (banco *Banco) Corridas() *Corridas { return &Corridas{banco} }

const colunasCorrida = `id, passageiro_id, categoria, origem_lat, origem_lng, destino_lat, destino_lng,
	distancia_m, duracao_s, preco, taxa, pagamento, status, ofertada_a, motorista_id, nota, criada_em, rejeitada_por, empresa_id,
	endereco_origem, endereco_destino, polilinha, paradas, passageiros, da_rua, ofertada_em`

// paradaJSON é como cada parada fica guardada na coluna paradas.
type paradaJSON struct {
	Lat      float64 `json:"lat"`
	Lng      float64 `json:"lng"`
	Endereco string  `json:"endereco"`
}

func paradasParaJSON(paradas []corrida.Parada) ([]byte, error) {
	lista := make([]paradaJSON, 0, len(paradas))
	for _, parada := range paradas {
		lista = append(lista, paradaJSON{parada.Ponto.Lat, parada.Ponto.Lng, parada.Endereco})
	}
	return json.Marshal(lista)
}

func paradasDoJSON(dados []byte) ([]corrida.Parada, error) {
	var lista []paradaJSON
	if len(dados) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(dados, &lista); err != nil || len(lista) == 0 {
		return nil, err
	}
	paradas := make([]corrida.Parada, 0, len(lista))
	for _, parada := range lista {
		paradas = append(paradas, corrida.Parada{Ponto: geo.Ponto{Lat: parada.Lat, Lng: parada.Lng}, Endereco: parada.Endereco})
	}
	return paradas, nil
}

func lerCorrida(linha pgx.Row) (corrida.Corrida, error) {
	var corridaAtual corrida.Corrida
	var cat, forma, status string
	var paradas []byte
	var ofertadaEm *time.Time
	trajeto := &corridaAtual.Trajeto
	err := linha.Scan(&corridaAtual.ID, &corridaAtual.PassageiroID, &cat, &trajeto.Origem.Lat, &trajeto.Origem.Lng, &trajeto.Destino.Lat, &trajeto.Destino.Lng,
		&trajeto.DistanciaM, &trajeto.DuracaoS, &corridaAtual.Preco, &corridaAtual.Taxa, &forma, &status, &corridaAtual.OfertadaA, &corridaAtual.MotoristaID, &corridaAtual.Nota,
		&corridaAtual.CriadaEm, &corridaAtual.RejeitadaPor, &corridaAtual.EmpresaID, &corridaAtual.EnderecoOrigem, &corridaAtual.EnderecoDestino, &trajeto.Polilinha,
		&paradas, &corridaAtual.Passageiros, &corridaAtual.DaRua, &ofertadaEm)
	if err != nil {
		return corridaAtual, err
	}
	if ofertadaEm != nil {
		corridaAtual.OfertadaEm = *ofertadaEm
	}
	if corridaAtual.Paradas, err = paradasDoJSON(paradas); err != nil {
		return corridaAtual, err
	}
	corridaAtual.Categoria, corridaAtual.Pagamento, corridaAtual.Status = categoria.Categoria(cat), pagamento.Forma(forma), corrida.Status(status)
	if len(corridaAtual.RejeitadaPor) == 0 {
		corridaAtual.RejeitadaPor = nil
	}
	return corridaAtual, err
}

func (repositorio *Corridas) lista(ctx context.Context, onde string, args ...any) ([]corrida.Corrida, error) {
	rows, err := repositorio.banco.em(ctx).Query(ctx, `SELECT `+colunasCorrida+` FROM corridas `+onde, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []corrida.Corrida{}
	for rows.Next() {
		corrida, err := lerCorrida(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, corrida)
	}
	return out, rows.Err()
}

func (repositorio *Corridas) uma(ctx context.Context, onde string, args ...any) (corrida.Corrida, bool, error) {
	corridas, err := repositorio.lista(ctx, onde+` LIMIT 1`, args...)
	if err != nil || len(corridas) == 0 {
		return corrida.Corrida{}, false, err
	}
	return corridas[0], true, nil
}

func (repositorio *Corridas) Buscar(ctx context.Context, id string) (corrida.Corrida, error) {
	corridaAtual, achou, err := repositorio.uma(ctx, `WHERE id = $1`, id)
	if err == nil && !achou {
		err = aplicacao.ErrNaoEncontrado
	}
	return corridaAtual, err
}

func (repositorio *Corridas) Salvar(ctx context.Context, corridaAtual corrida.Corrida) error {
	rejeitada := corridaAtual.RejeitadaPor
	if rejeitada == nil {
		rejeitada = []string{}
	}
	trajeto := corridaAtual.Trajeto
	paradas, err := paradasParaJSON(corridaAtual.Paradas)
	if err != nil {
		return err
	}
	var ofertadaEm *time.Time
	if !corridaAtual.OfertadaEm.IsZero() {
		ofertadaEm = &corridaAtual.OfertadaEm
	}
	_, err = repositorio.banco.em(ctx).Exec(ctx, `INSERT INTO corridas (`+colunasCorrida+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26)
		ON CONFLICT (id) DO UPDATE SET status = $13, ofertada_a = $14, ofertada_em = $26, motorista_id = $15, nota = $16,
			rejeitada_por = $18, preco = $10, taxa = $11, pagamento = $12`,
		corridaAtual.ID, corridaAtual.PassageiroID, string(corridaAtual.Categoria), trajeto.Origem.Lat, trajeto.Origem.Lng, trajeto.Destino.Lat, trajeto.Destino.Lng,
		trajeto.DistanciaM, trajeto.DuracaoS, corridaAtual.Preco, corridaAtual.Taxa, string(corridaAtual.Pagamento), string(corridaAtual.Status), corridaAtual.OfertadaA,
		corridaAtual.MotoristaID, corridaAtual.Nota, corridaAtual.CriadaEm, rejeitada, corridaAtual.EmpresaID, corridaAtual.EnderecoOrigem, corridaAtual.EnderecoDestino, trajeto.Polilinha,
		paradas, corridaAtual.Passageiros, corridaAtual.DaRua, ofertadaEm)
	return err
}

func (repositorio *Corridas) OfertadaA(ctx context.Context, motoristaID string) (corrida.Corrida, bool, error) {
	return repositorio.uma(ctx, `WHERE status = 'procurando' AND ofertada_a = $1`, motoristaID)
}

func (repositorio *Corridas) EmCursoDoMotorista(ctx context.Context, motoristaID string) (corrida.Corrida, bool, error) {
	return repositorio.uma(ctx, `WHERE motorista_id = $1 AND status IN ('aceita', 'em_andamento')`, motoristaID)
}

func (repositorio *Corridas) Recentes(ctx context.Context, limite int) ([]corrida.Corrida, error) {
	if limite <= 0 {
		return repositorio.lista(ctx, `ORDER BY criada_em DESC`)
	}
	return repositorio.lista(ctx, `ORDER BY criada_em DESC LIMIT $1`, limite)
}

func (repositorio *Corridas) CriadasDesde(ctx context.Context, inicio time.Time) ([]corrida.Corrida, error) {
	return repositorio.lista(ctx, `WHERE criada_em >= $1 ORDER BY criada_em`, inicio)
}

func (repositorio *Corridas) ContarEmCurso(ctx context.Context) (int, error) {
	var quantidade int
	err := repositorio.banco.em(ctx).QueryRow(ctx, `SELECT count(*) FROM corridas WHERE status IN ('aceita', 'em_andamento')`).Scan(&quantidade)
	return quantidade, err
}

// DaEmpresa traz as corridas faturadas para a empresa no período [de, ate),
// só de um funcionário quando passageiroID não é vazio. Mais novas primeiro.
func (repositorio *Corridas) DaEmpresa(ctx context.Context, empresaID string, de, ate time.Time, passageiroID string) ([]corrida.Corrida, error) {
	return repositorio.lista(ctx, `WHERE empresa_id = $1 AND criada_em >= $2 AND criada_em < $3 AND ($4 = '' OR passageiro_id = $4)
		ORDER BY criada_em DESC`, empresaID, de, ate, passageiroID)
}
