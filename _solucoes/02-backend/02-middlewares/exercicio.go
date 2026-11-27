package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

type Middleware func(http.Handler) http.Handler

const HeaderRequestID = "X-Request-ID"

type chaveRequestID struct{}

func RequestIDDoContexto(ctx context.Context) string {
	id, _ := ctx.Value(chaveRequestID{}).(string)
	return id
}

func novoID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(HeaderRequestID)
		if id == "" {
			id = novoID()
		}
		w.Header().Set(HeaderRequestID, id)
		ctx := context.WithValue(r.Context(), chaveRequestID{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func Recuperar(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"erro":"erro interno"}`))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// respostaComStatus embute o ResponseWriter original e intercepta WriteHeader.
type respostaComStatus struct {
	http.ResponseWriter
	status int
}

func (rw *respostaComStatus) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

// Unwrap permite que http.ResponseController alcance o writer original (Flush, deadlines...).
func (rw *respostaComStatus) Unwrap() http.ResponseWriter { return rw.ResponseWriter }

func Logger(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			inicio := time.Now()
			rw := &respostaComStatus{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rw, r)
			log.InfoContext(r.Context(), "requisição",
				"metodo", r.Method,
				"caminho", r.URL.Path,
				"status", rw.status,
				"duracao", time.Since(inicio),
				"request_id", RequestIDDoContexto(r.Context()),
			)
		})
	}
}

func Encadear(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
