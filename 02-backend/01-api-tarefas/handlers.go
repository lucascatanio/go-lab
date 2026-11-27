package tarefas

import "net/http"

// NovoServidor monta o roteamento da API. Implemente as rotas abaixo usando
// os padrões de rota do net/http (Go 1.22+): mux.HandleFunc("GET /tarefas/{id}", ...)
// e r.PathValue("id") para ler o parâmetro.
//
//	GET    /tarefas               → 200 + lista JSON (lista vazia deve ser [] e não null!)
//	POST   /tarefas               → 201 + tarefa criada. Corpo: {"titulo": "..."}
//	                                400 se o JSON for inválido ou o título vier vazio
//	GET    /tarefas/{id}          → 200 + tarefa | 404 se não existir | 400 se id não for número
//	PATCH  /tarefas/{id}/concluir → 200 + tarefa concluída | 404 | 400
//	DELETE /tarefas/{id}          → 204 sem corpo | 404 | 400
//
// Use repo para os dados e os helpers escreverJSON/escreverErro (em tarefas.go).
// Para mapear erro → status: errors.Is(err, ErrNaoEncontrada) → 404; outros → 500.
// Métodos não registrados (ex.: PUT /tarefas/1) devem dar 405: o ServeMux faz isso sozinho.
func NovoServidor(repo Repositorio) http.Handler {
	mux := http.NewServeMux()

	// TODO: registre as rotas. Exemplo de como começar:
	//
	// mux.HandleFunc("GET /tarefas", func(w http.ResponseWriter, r *http.Request) {
	//     lista, err := repo.Listar(r.Context())
	//     ...
	// })

	return mux
}
