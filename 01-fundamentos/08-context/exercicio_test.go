package contexto

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// educada respeita o ctx.
func educada(atraso time.Duration, valor string) Fonte {
	return func(ctx context.Context) (string, error) {
		select {
		case <-time.After(atraso):
			return valor, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

func TestBuscarComTimeoutSucesso(t *testing.T) {
	v, err := BuscarComTimeout(context.Background(), 200*time.Millisecond, educada(5*time.Millisecond, "ok"))
	if err != nil || v != "ok" {
		t.Errorf("= (%q, %v); esperado (ok, nil)", v, err)
	}
}

func TestBuscarComTimeoutEstoura(t *testing.T) {
	inicio := time.Now()
	_, err := BuscarComTimeout(context.Background(), 20*time.Millisecond, educada(time.Second, "lento"))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("esperava context.DeadlineExceeded, veio %v", err)
	}
	if d := time.Since(inicio); d > 300*time.Millisecond {
		t.Errorf("demorou %v para desistir; o timeout era 20ms", d)
	}
}

func TestBuscarComTimeoutFonteMalEducada(t *testing.T) {
	malEducada := func(ctx context.Context) (string, error) {
		time.Sleep(500 * time.Millisecond) // ignora o ctx
		return "tarde demais", nil
	}
	inicio := time.Now()
	_, err := BuscarComTimeout(context.Background(), 20*time.Millisecond, malEducada)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("esperava context.DeadlineExceeded, veio %v", err)
	}
	if d := time.Since(inicio); d > 300*time.Millisecond {
		t.Errorf("demorou %v: BuscarComTimeout ficou esperando a fonte que ignora o ctx", d)
	}
}

func TestPrimeiroResultadoMaisRapida(t *testing.T) {
	var lentaCancelada atomic.Bool
	lenta := func(ctx context.Context) (string, error) {
		select {
		case <-time.After(time.Second):
			return "lenta", nil
		case <-ctx.Done():
			lentaCancelada.Store(true)
			return "", ctx.Err()
		}
	}

	v, err := PrimeiroResultado(context.Background(), lenta, educada(10*time.Millisecond, "rápida"))
	if err != nil || v != "rápida" {
		t.Fatalf("= (%q, %v); esperado (rápida, nil)", v, err)
	}

	// dá um tempinho para a fonte lenta perceber o cancelamento
	prazo := time.Now().Add(300 * time.Millisecond)
	for !lentaCancelada.Load() && time.Now().Before(prazo) {
		time.Sleep(5 * time.Millisecond)
	}
	if !lentaCancelada.Load() {
		t.Error("a fonte lenta deveria ter sido cancelada após o primeiro sucesso")
	}
}

func TestPrimeiroResultadoIgnoraFalhas(t *testing.T) {
	falha := func(ctx context.Context) (string, error) { return "", errors.New("fora do ar") }
	v, err := PrimeiroResultado(context.Background(), falha, educada(20*time.Millisecond, "réplica 2"))
	if err != nil || v != "réplica 2" {
		t.Errorf("= (%q, %v); esperado (réplica 2, nil): uma falha rápida não pode vencer um sucesso", v, err)
	}
}

func TestPrimeiroResultadoTodasFalham(t *testing.T) {
	e1, e2 := errors.New("e1"), errors.New("e2")
	_, err := PrimeiroResultado(context.Background(),
		func(context.Context) (string, error) { return "", e1 },
		func(context.Context) (string, error) { return "", e2 },
	)
	if !errors.Is(err, e1) || !errors.Is(err, e2) {
		t.Errorf("esperava errors.Join(e1, e2), veio %v", err)
	}
}

func TestPrimeiroResultadoSemFontes(t *testing.T) {
	if _, err := PrimeiroResultado(context.Background()); !errors.Is(err, ErrSemFontes) {
		t.Errorf("esperava ErrSemFontes, veio %v", err)
	}
}
