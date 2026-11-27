// Package contexto: context.Context, cancelamento, timeouts e select.
//
// Rode: go test ./01-fundamentos/08-context/ -v
package contexto

import (
	"context"
	"errors"
	"time"
)

// ErrSemFontes é retornado por PrimeiroResultado quando nenhuma fonte é passada.
var ErrSemFontes = errors.New("nenhuma fonte informada")

// Fonte é uma função que busca um valor e DEVE respeitar o cancelamento do ctx.
// (Na vida real: uma chamada HTTP, uma query no banco, uma leitura de fila...)
type Fonte func(ctx context.Context) (string, error)

// BuscarComTimeout executa `busca` com um limite de tempo.
//
//   - Se a busca terminar a tempo, retorna o resultado dela.
//   - Se o tempo estourar, retorna ("", context.DeadlineExceeded) IMEDIATAMENTE,
//     mesmo que a busca seja "mal-educada" e ignore o ctx (o teste verifica isso).
//
// Dica: context.WithTimeout + rodar a busca numa goroutine + select entre
// o channel de resultado e ctx.Done(). Use um channel com buffer 1 para a goroutine
// não ficar presa (leak) se ninguém mais ler o resultado.
func BuscarComTimeout(ctx context.Context, timeout time.Duration, busca Fonte) (string, error) {
	// TODO: implemente
	return busca(ctx)
}

// PrimeiroResultado dispara todas as fontes em paralelo e retorna o PRIMEIRO sucesso.
// Assim que houver um sucesso, as demais fontes devem ser canceladas (via ctx).
// Se todas falharem, retorna errors.Join com todos os erros.
// Sem fontes: ErrSemFontes.
//
// Esse é o padrão "hedged request": consultar réplicas e ficar com a mais rápida.
func PrimeiroResultado(ctx context.Context, fontes ...Fonte) (string, error) {
	// TODO: implemente (context.WithCancel + defer cancel())
	return "", nil
}
