// Seu primeiro programa Go. Rode com:
//
//	go run ./00-boas-vindas
package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	nome := "gopher"
	if len(os.Args) > 1 {
		nome = os.Args[1]
	}

	fmt.Printf("Olá, %s! Bem-vindo ao go-lab.\n", nome)
	fmt.Printf("Go %s rodando em %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	fmt.Println("Próximo passo: abra 01-fundamentos/01-basico/README.md")
}
