package validacao

import (
	"errors"
	"fmt"
	"strings"
)

var ErrNaoEncontrado = errors.New("não encontrado")

type ErroValidacao struct {
	Campo    string
	Mensagem string
}

func (e *ErroValidacao) Error() string {
	return fmt.Sprintf("campo %q inválido: %s", e.Campo, e.Mensagem)
}

type Usuario struct {
	ID    int
	Nome  string
	Email string
	Idade int
}

func ValidarUsuario(u Usuario) error {
	var erros []error
	if strings.TrimSpace(u.Nome) == "" {
		erros = append(erros, &ErroValidacao{Campo: "nome", Mensagem: "obrigatório"})
	}
	if !strings.Contains(u.Email, "@") {
		erros = append(erros, &ErroValidacao{Campo: "email", Mensagem: "formato inválido"})
	}
	if u.Idade < 0 || u.Idade > 150 {
		erros = append(erros, &ErroValidacao{Campo: "idade", Mensagem: "fora do intervalo"})
	}
	return errors.Join(erros...) // Join de lista vazia retorna nil
}

func BuscarUsuario(repo map[int]Usuario, id int) (Usuario, error) {
	u, ok := repo[id]
	if !ok {
		return Usuario{}, fmt.Errorf("buscar usuário %d: %w", id, ErrNaoEncontrado)
	}
	return u, nil
}

func ExecutarSeguro(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic recuperado: %v", r)
		}
	}()
	return f()
}
