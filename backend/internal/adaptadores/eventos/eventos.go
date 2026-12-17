// Package eventos publica os eventos internos do VIEX (por enquanto, os de
// pagamento) para quem quiser ouvir: push, painel, conciliação. O provedor de
// pagamento fala com o webhook; daqui para frente só circulam eventos do VIEX.
package eventos

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/123JChaves/viex_app/backend/internal/dominio/financeiro"
)

// CanalPagamentos é o canal do Redis Pub/Sub com os eventos de pagamento.
const CanalPagamentos = "viex:eventos:pagamentos"

// tempoMaximo evita que um Redis fora do ar segure a resposta ao app.
const tempoMaximo = time.Second

// mensagem é o formato publicado no canal (contrato para quem ouve).
type mensagem struct {
	Tipo        string `json:"tipo"`
	CobrancaID  string `json:"cobrancaId,omitempty"`
	Finalidade  string `json:"finalidade,omitempty"`
	Referencia  string `json:"referencia,omitempty"`
	Valor       int64  `json:"valor,omitempty"`
	MotoristaID string `json:"motoristaId,omitempty"`
	Em          string `json:"em"`
}

// Redis publica cada evento como JSON no CanalPagamentos.
type Redis struct {
	cliente *redis.Client
	log     *slog.Logger
}

// NovoRedis conecta pela URL (redis://:senha@host:6379/0). A conexão só é
// aberta no primeiro envio.
func NovoRedis(url string, log *slog.Logger) (*Redis, error) {
	opcoes, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("REDIS_URL inválida: %w", err)
	}
	// Sem novas tentativas: se o Redis cair, o pagamento segue sem esperar.
	opcoes.MaxRetries, opcoes.DialTimeout = -1, tempoMaximo
	return &Redis{cliente: redis.NewClient(opcoes), log: log}, nil
}

func (publicador *Redis) Publicar(ctx context.Context, evento financeiro.Evento) error {
	dados, err := json.Marshal(mensagem{
		Tipo: string(evento.Tipo), CobrancaID: evento.CobrancaID, Finalidade: string(evento.Finalidade), Referencia: evento.Referencia,
		Valor: evento.Valor, MotoristaID: evento.MotoristaID, Em: evento.Em.UTC().Format(time.RFC3339),
	})
	if err != nil {
		return err
	}
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), tempoMaximo)
	defer cancelar()
	if err := publicador.cliente.Publish(ctx, CanalPagamentos, dados).Err(); err != nil {
		publicador.log.Warn("evento não publicado no Redis (o registro financeiro está salvo)", "tipo", evento.Tipo, "cobranca", evento.CobrancaID, "erro", err)
		return err
	}
	return nil
}

func (publicador *Redis) Fechar() { _ = publicador.cliente.Close() }

// Log só escreve o evento no log: usado quando não há REDIS_URL.
type Log struct{ Log *slog.Logger }

func (publicador Log) Publicar(_ context.Context, evento financeiro.Evento) error {
	publicador.Log.Info("evento de pagamento", "tipo", evento.Tipo, "cobranca", evento.CobrancaID,
		"referencia", evento.Referencia, "valor", evento.Valor, "motorista", evento.MotoristaID)
	return nil
}
