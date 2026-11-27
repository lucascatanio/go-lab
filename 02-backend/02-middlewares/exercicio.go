// Package middleware: o padrão func(http.Handler) http.Handler, logs estruturados com slog,
// recuperação de panic e request ID via context.
//
// Rode: go test ./02-backend/02-middlewares/ -v
package middleware

import (
	"context"
	"log/slog"
	"net/http"
)

// Middleware é o tipo padrão: recebe o próximo handler e devolve um novo, que o "envolve".
type Middleware func(http.Handler) http.Handler

// HeaderRequestID é o header usado para propagar o ID da requisição.
const HeaderRequestID = "X-Request-ID"

// chaveRequestID é um tipo privado para a chave do context (evita colisão com outros pacotes).
type chaveRequestID struct{}

// RequestIDDoContexto devolve o request ID guardado no ctx por RequestID ("" se não houver).
func RequestIDDoContexto(ctx context.Context) string {
	// TODO: ctx.Value(chaveRequestID{}) e type assertion para string
	return ""
}

// RequestID:
//   - se a requisição já tiver o header X-Request-ID, reaproveita o valor;
//   - senão, gera um novo (ex.: 16 caracteres hex com crypto/rand + hex.EncodeToString);
//   - coloca o ID no context da requisição (context.WithValue + r.WithContext);
//   - devolve o ID no header X-Request-ID da RESPOSTA.
func RequestID(next http.Handler) http.Handler {
	// TODO: implemente
	return next
}

// Recuperar captura qualquer panic do handler seguinte e responde
// 500 com o corpo {"erro":"erro interno"} em vez de derrubar a conexão.
func Recuperar(next http.Handler) http.Handler {
	// TODO: implemente (defer + recover)
	return next
}

// Logger registra UMA linha de log por requisição, DEPOIS que ela termina, com os atributos:
//
//	"metodo"     → r.Method
//	"caminho"    → r.URL.Path
//	"status"     → status HTTP enviado (200 se o handler não chamar WriteHeader)
//	"duracao"    → time.Duration
//	"request_id" → RequestIDDoContexto(r.Context())
//
// Mensagem do log: "requisição". Nível: Info.
//
// Problema: http.ResponseWriter não expõe o status escrito. Solução: crie um tipo
// que embute http.ResponseWriter e sobrescreve WriteHeader para guardar o código.
func Logger(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		// TODO: implemente
		return next
	}
}

// Encadear aplica os middlewares de modo que o PRIMEIRO da lista seja o mais externo:
//
//	Encadear(h, A, B, C)  ≡  A(B(C(h)))
//
// Ou seja, a requisição passa por A → B → C → h.
func Encadear(h http.Handler, mws ...Middleware) http.Handler {
	// TODO: implemente (percorra de trás para frente)
	return h
}
