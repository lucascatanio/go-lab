// Package tarefas: uma API REST de tarefas só com a biblioteca padrão (net/http).
//
// Este arquivo já está pronto: modelo, interface do repositório e uma implementação em memória.
// Seu trabalho está em handlers.go.
package tarefas

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sync"
)

// Tarefa é o modelo. As tags `json:"..."` definem os nomes no JSON (como [JsonPropertyName]).
type Tarefa struct {
	ID        int    `json:"id"`
	Titulo    string `json:"titulo"`
	Concluida bool   `json:"concluida"`
}

var ErrNaoEncontrada = errors.New("tarefa não encontrada")

// Repositorio é a porta de acesso a dados. Os handlers dependem desta INTERFACE,
// não da implementação. Na trilha 03 você vai criar uma versão com Postgres
// e outra com cache Redis, sem tocar nos handlers.
type Repositorio interface {
	Listar(ctx context.Context) ([]Tarefa, error)
	Criar(ctx context.Context, titulo string) (Tarefa, error)
	Buscar(ctx context.Context, id int) (Tarefa, error)
	Concluir(ctx context.Context, id int) (Tarefa, error)
	Remover(ctx context.Context, id int) error
}

// RepositorioMemoria guarda as tarefas num map protegido por mutex.
type RepositorioMemoria struct {
	mu      sync.RWMutex
	tarefas map[int]Tarefa
	proxID  int
}

func NovoRepositorioMemoria() *RepositorioMemoria {
	return &RepositorioMemoria{tarefas: make(map[int]Tarefa), proxID: 1}
}

var _ Repositorio = (*RepositorioMemoria)(nil)

// Listar retorna as tarefas ordenadas por ID.
// ⚠️ Repare: se não houver tarefas, retorna um slice NIL. Pense no que isso vira em JSON.
func (r *RepositorioMemoria) Listar(_ context.Context) ([]Tarefa, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []Tarefa
	for _, t := range r.tarefas {
		out = append(out, t)
	}
	slices.SortFunc(out, func(a, b Tarefa) int { return a.ID - b.ID })
	return out, nil
}

func (r *RepositorioMemoria) Criar(_ context.Context, titulo string) (Tarefa, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t := Tarefa{ID: r.proxID, Titulo: titulo}
	r.tarefas[t.ID] = t
	r.proxID++
	return t, nil
}

func (r *RepositorioMemoria) Buscar(_ context.Context, id int) (Tarefa, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tarefas[id]
	if !ok {
		return Tarefa{}, ErrNaoEncontrada
	}
	return t, nil
}

func (r *RepositorioMemoria) Concluir(_ context.Context, id int) (Tarefa, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tarefas[id]
	if !ok {
		return Tarefa{}, ErrNaoEncontrada
	}
	t.Concluida = true
	r.tarefas[id] = t
	return t, nil
}

func (r *RepositorioMemoria) Remover(_ context.Context, id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.tarefas[id]; !ok {
		return ErrNaoEncontrada
	}
	delete(r.tarefas, id)
	return nil
}

// escreverJSON serializa v com o status informado.
func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// escreverErro responde {"erro": "<msg>"} com o status informado.
func escreverErro(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}
