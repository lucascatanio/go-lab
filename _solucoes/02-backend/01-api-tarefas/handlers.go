package tarefas

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

func NovoServidor(repo Repositorio) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tarefas", func(w http.ResponseWriter, r *http.Request) {
		lista, err := repo.Listar(r.Context())
		if err != nil {
			escreverErro(w, http.StatusInternalServerError, "erro ao listar")
			return
		}
		if lista == nil {
			lista = []Tarefa{} // nil viraria null no JSON
		}
		escreverJSON(w, http.StatusOK, lista)
	})

	mux.HandleFunc("POST /tarefas", func(w http.ResponseWriter, r *http.Request) {
		var entrada struct {
			Titulo string `json:"titulo"`
		}
		if err := json.NewDecoder(r.Body).Decode(&entrada); err != nil {
			escreverErro(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		titulo := strings.TrimSpace(entrada.Titulo)
		if titulo == "" {
			escreverErro(w, http.StatusBadRequest, "titulo é obrigatório")
			return
		}
		t, err := repo.Criar(r.Context(), titulo)
		if err != nil {
			escreverErro(w, http.StatusInternalServerError, "erro ao criar")
			return
		}
		escreverJSON(w, http.StatusCreated, t)
	})

	mux.HandleFunc("GET /tarefas/{id}", comID(func(w http.ResponseWriter, r *http.Request, id int) {
		t, err := repo.Buscar(r.Context(), id)
		if err != nil {
			responderErroRepo(w, err)
			return
		}
		escreverJSON(w, http.StatusOK, t)
	}))

	mux.HandleFunc("PATCH /tarefas/{id}/concluir", comID(func(w http.ResponseWriter, r *http.Request, id int) {
		t, err := repo.Concluir(r.Context(), id)
		if err != nil {
			responderErroRepo(w, err)
			return
		}
		escreverJSON(w, http.StatusOK, t)
	}))

	mux.HandleFunc("DELETE /tarefas/{id}", comID(func(w http.ResponseWriter, r *http.Request, id int) {
		if err := repo.Remover(r.Context(), id); err != nil {
			responderErroRepo(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	return mux
}

// comID extrai e valida o {id} da rota antes de chamar o handler.
func comID(h func(http.ResponseWriter, *http.Request, int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			escreverErro(w, http.StatusBadRequest, "id deve ser numérico")
			return
		}
		h(w, r, id)
	}
}

func responderErroRepo(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNaoEncontrada) {
		escreverErro(w, http.StatusNotFound, err.Error())
		return
	}
	escreverErro(w, http.StatusInternalServerError, "erro interno")
}
