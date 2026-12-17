package financeiro

import (
	"errors"
	"testing"
	"time"
)

var agora = time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)

func TestDivisaoPrecisaFecharComOValor(teste *testing.T) {
	if _, err := Nova("c1", Corrida, "r1", "p1", Cartao, 1000, []Parte{{"m1", 850}, {RecebedorVIEX, 100}}, agora); !errors.Is(err, ErrDivisao) {
		teste.Fatalf("esperava erro de divisão, veio %v", err)
	}
	if _, err := Nova("c1", Recarga, "r1", "p1", Cartao, 0, nil, agora); !errors.Is(err, ErrValor) {
		teste.Fatalf("esperava erro de valor, veio %v", err)
	}
	if _, err := Nova("c1", Corrida, "r1", "p1", Pix, 1000, []Parte{{"m1", 850}, {RecebedorVIEX, 150}}, agora); err != nil {
		teste.Fatal(err)
	}
}

func TestConfirmarEhIdempotenteEEstornoSoAvanca(teste *testing.T) {
	cobranca, _ := Nova("c1", Recarga, "r1", "p1", Cartao, 1000, nil, agora)
	if mudou, err := cobranca.Confirmar(agora); !mudou || err != nil {
		teste.Fatalf("primeira confirmação: %v %v", mudou, err)
	}
	if mudou, err := cobranca.Confirmar(agora); mudou || err != nil {
		teste.Fatalf("webhook repetido não muda nada: %v %v", mudou, err)
	}
	if _, err := cobranca.Recusar("tarde demais", agora); !errors.Is(err, ErrTransicao) {
		teste.Fatal("cobrança paga não pode virar recusada")
	}
	if err := cobranca.Estornar(400, agora); err != nil || cobranca.Status != EstornadaParcial {
		teste.Fatalf("estorno parcial: %v %s", err, cobranca.Status)
	}
	if err := cobranca.Estornar(700, agora); !errors.Is(err, ErrEstornoInvalido) {
		teste.Fatal("não pode estornar mais do que sobrou")
	}
	if mudou, _ := cobranca.EstornoInformado(300, agora); mudou {
		teste.Fatal("aviso velho com total menor não muda nada")
	}
	if mudou, err := cobranca.EstornoInformado(1000, agora); !mudou || err != nil || cobranca.Status != Estornada {
		teste.Fatalf("estorno total pelo aviso: %v %v %s", mudou, err, cobranca.Status)
	}
}
