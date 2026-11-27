package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func servir(t *testing.T, h http.Handler, req *http.Request) (rec *httptest.ResponseRecorder) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("o panic escapou do middleware: %v", r)
		}
	}()
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRequestIDGera(t *testing.T) {
	var noContexto string
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		noContexto = RequestIDDoContexto(r.Context())
	}))

	rec := servir(t, h, httptest.NewRequest("GET", "/", nil))
	id := rec.Header().Get(HeaderRequestID)
	if len(id) < 8 {
		t.Fatalf("header %s da resposta = %q; esperado um ID gerado", HeaderRequestID, id)
	}
	if noContexto != id {
		t.Errorf("ID no context = %q; no header = %q; deveriam ser iguais", noContexto, id)
	}

	outro := servir(t, h, httptest.NewRequest("GET", "/", nil)).Header().Get(HeaderRequestID)
	if outro == id {
		t.Errorf("dois requests geraram o mesmo ID %q", id)
	}
}

func TestRequestIDReaproveita(t *testing.T) {
	var noContexto string
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		noContexto = RequestIDDoContexto(r.Context())
	}))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set(HeaderRequestID, "abc-123")

	rec := servir(t, h, req)
	if got := rec.Header().Get(HeaderRequestID); got != "abc-123" || noContexto != "abc-123" {
		t.Errorf("header=%q context=%q; esperado abc-123 nos dois", got, noContexto)
	}
}

func TestRecuperar(t *testing.T) {
	h := Recuperar(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("bug inesperado")
	}))
	rec := servir(t, h, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d; esperado 500", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "erro interno") {
		t.Errorf("corpo = %q; esperado conter \"erro interno\"", rec.Body)
	}
}

func TestRecuperarSemPanic(t *testing.T) {
	h := Recuperar(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	if rec := servir(t, h, httptest.NewRequest("GET", "/", nil)); rec.Code != http.StatusTeapot {
		t.Errorf("sem panic o status deveria passar intacto: %d", rec.Code)
	}
}

func lerLog(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	linhas := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(linhas) != 1 || linhas[0] == "" {
		t.Fatalf("esperava exatamente 1 linha de log, veio %d: %q", len(linhas), buf.String())
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(linhas[0]), &m); err != nil {
		t.Fatalf("log não é JSON: %v", err)
	}
	return m
}

func TestLogger(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	h := Logger(log)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	servir(t, h, httptest.NewRequest("POST", "/pedidos", nil))

	m := lerLog(t, &buf)
	if m["msg"] != "requisição" {
		t.Errorf("msg = %v; esperado \"requisição\"", m["msg"])
	}
	if m["metodo"] != "POST" || m["caminho"] != "/pedidos" {
		t.Errorf("metodo/caminho = %v %v", m["metodo"], m["caminho"])
	}
	if m["status"] != float64(201) {
		t.Errorf("status = %v; esperado 201", m["status"])
	}
	if _, ok := m["duracao"]; !ok {
		t.Error("faltou o atributo duracao")
	}
	if _, ok := m["request_id"]; !ok {
		t.Error("faltou o atributo request_id")
	}
}

func TestLoggerStatusPadrao(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	h := Logger(log)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok")) // sem WriteHeader explícito
	}))
	servir(t, h, httptest.NewRequest("GET", "/", nil))
	if m := lerLog(t, &buf); m["status"] != float64(200) {
		t.Errorf("status = %v; esperado 200 quando o handler só chama Write", m["status"])
	}
}

func TestEncadearOrdem(t *testing.T) {
	var ordem []string
	marcar := func(nome string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ordem = append(ordem, nome+" antes")
				next.ServeHTTP(w, r)
				ordem = append(ordem, nome+" depois")
			})
		}
	}
	h := Encadear(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ordem = append(ordem, "handler")
	}), marcar("A"), marcar("B"))

	servir(t, h, httptest.NewRequest("GET", "/", nil))
	esperado := "A antes,B antes,handler,B depois,A depois"
	if got := strings.Join(ordem, ","); got != esperado {
		t.Errorf("ordem = %s\nesperado %s", got, esperado)
	}
}
