package tarefas

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fazer executa uma requisição contra o handler sem abrir porta de rede (httptest).
func fazer(t *testing.T, h http.Handler, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	if corpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodificar[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("resposta não é JSON válido (%v): %q", err, rec.Body.String())
	}
	return v
}

func TestListarVazio(t *testing.T) {
	h := NovoServidor(NovoRepositorioMemoria())
	rec := fazer(t, h, "GET", "/tarefas", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; esperado 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q; esperado application/json", ct)
	}
	if corpo := strings.TrimSpace(rec.Body.String()); corpo != "[]" {
		t.Errorf("corpo = %q; esperado [] (slice nil vira null em JSON!)", corpo)
	}
}

func TestCriar(t *testing.T) {
	h := NovoServidor(NovoRepositorioMemoria())

	rec := fazer(t, h, "POST", "/tarefas", `{"titulo":"Estudar Go"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d; esperado 201. corpo: %s", rec.Code, rec.Body)
	}
	tarefa := decodificar[Tarefa](t, rec)
	if tarefa.ID != 1 || tarefa.Titulo != "Estudar Go" || tarefa.Concluida {
		t.Errorf("tarefa criada = %+v", tarefa)
	}

	lista := decodificar[[]Tarefa](t, fazer(t, h, "GET", "/tarefas", ""))
	if len(lista) != 1 {
		t.Errorf("lista após criar = %+v; esperado 1 item", lista)
	}
}

func TestCriarInvalido(t *testing.T) {
	h := NovoServidor(NovoRepositorioMemoria())
	casos := map[string]string{
		"json quebrado": `{"titulo":`,
		"título vazio":  `{"titulo":"   "}`,
		"sem título":    `{}`,
	}
	for nome, corpo := range casos {
		t.Run(nome, func(t *testing.T) {
			rec := fazer(t, h, "POST", "/tarefas", corpo)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d; esperado 400", rec.Code)
			}
			erro := decodificar[map[string]string](t, rec)
			if erro["erro"] == "" {
				t.Errorf("esperava corpo {\"erro\": \"...\"}, veio %s", rec.Body)
			}
		})
	}
}

func TestBuscar(t *testing.T) {
	repo := NovoRepositorioMemoria()
	h := NovoServidor(repo)
	fazer(t, h, "POST", "/tarefas", `{"titulo":"A"}`)

	if rec := fazer(t, h, "GET", "/tarefas/1", ""); rec.Code != http.StatusOK {
		t.Errorf("GET /tarefas/1 status = %d; esperado 200", rec.Code)
	} else if tarefa := decodificar[Tarefa](t, rec); tarefa.Titulo != "A" {
		t.Errorf("GET /tarefas/1 = %+v", tarefa)
	}
	if rec := fazer(t, h, "GET", "/tarefas/99", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /tarefas/99 status = %d; esperado 404", rec.Code)
	}
	if rec := fazer(t, h, "GET", "/tarefas/abc", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("GET /tarefas/abc status = %d; esperado 400", rec.Code)
	}
}

func TestConcluir(t *testing.T) {
	h := NovoServidor(NovoRepositorioMemoria())
	fazer(t, h, "POST", "/tarefas", `{"titulo":"A"}`)

	rec := fazer(t, h, "PATCH", "/tarefas/1/concluir", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; esperado 200", rec.Code)
	}
	if tarefa := decodificar[Tarefa](t, rec); !tarefa.Concluida {
		t.Errorf("tarefa não ficou concluída: %+v", tarefa)
	}
	if rec := fazer(t, h, "PATCH", "/tarefas/7/concluir", ""); rec.Code != http.StatusNotFound {
		t.Errorf("concluir inexistente status = %d; esperado 404", rec.Code)
	}
}

func TestRemover(t *testing.T) {
	h := NovoServidor(NovoRepositorioMemoria())
	fazer(t, h, "POST", "/tarefas", `{"titulo":"A"}`)

	rec := fazer(t, h, "DELETE", "/tarefas/1", "")
	if rec.Code != http.StatusNoContent {
		t.Errorf("DELETE status = %d; esperado 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("204 não deve ter corpo, veio %q", rec.Body)
	}
	if rec := fazer(t, h, "DELETE", "/tarefas/1", ""); rec.Code != http.StatusNotFound {
		t.Errorf("DELETE repetido status = %d; esperado 404", rec.Code)
	}
}

func TestMetodoNaoPermitido(t *testing.T) {
	h := NovoServidor(NovoRepositorioMemoria())
	if rec := fazer(t, h, "PUT", "/tarefas/1", `{}`); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("PUT /tarefas/1 status = %d; esperado 405", rec.Code)
	}
}
