package contexto

import (
	"context"
	"errors"
	"time"
)

var ErrSemFontes = errors.New("nenhuma fonte informada")

type Fonte func(ctx context.Context) (string, error)

type resultado struct {
	valor string
	err   error
}

func BuscarComTimeout(ctx context.Context, timeout time.Duration, busca Fonte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ch := make(chan resultado, 1) // buffer 1: a goroutine nunca fica presa
	go func() {
		v, err := busca(ctx)
		ch <- resultado{v, err}
	}()

	select {
	case r := <-ch:
		return r.valor, r.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func PrimeiroResultado(ctx context.Context, fontes ...Fonte) (string, error) {
	if len(fontes) == 0 {
		return "", ErrSemFontes
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // cancela as que ainda estiverem rodando quando retornarmos

	ch := make(chan resultado, len(fontes))
	for _, f := range fontes {
		go func() {
			v, err := f(ctx)
			ch <- resultado{v, err}
		}()
	}

	var erros []error
	for range fontes {
		select {
		case r := <-ch:
			if r.err == nil {
				return r.valor, nil
			}
			erros = append(erros, r.err)
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return "", errors.Join(erros...)
}
