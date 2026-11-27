// Sobe a API de tarefas em http://localhost:8080
//
//	go run ./02-backend/01-api-tarefas/cmd/servidor
//
// Teste no PowerShell:
//
//	Invoke-RestMethod -Method Post http://localhost:8080/tarefas -Body '{"titulo":"Estudar Go"}' -ContentType 'application/json'
//	Invoke-RestMethod http://localhost:8080/tarefas
//
// ou com curl (Linux / Git Bash):
//
//	curl -X POST localhost:8080/tarefas -d '{"titulo":"Estudar Go"}'
//	curl localhost:8080/tarefas
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	tarefas "github.com/catanio/go-lab/02-backend/01-api-tarefas"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           tarefas.NovoServidor(tarefas.NovoRepositorioMemoria()),
		ReadHeaderTimeout: 5 * time.Second, // sempre configure timeouts em produção
	}

	// Graceful shutdown: ao receber Ctrl+C, para de aceitar conexões
	// e espera as requisições em andamento terminarem.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("servidor no ar", "addr", "http://localhost"+srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("falha no servidor", "erro", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	log.Info("encerrando...")
	desligar, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(desligar); err != nil {
		log.Error("shutdown com erro", "erro", err)
	}
}
