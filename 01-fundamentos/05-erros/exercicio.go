// Package validacao: erros como valores, sentinel errors, wrapping, errors.Is/As/Join, defer e panic.
//
// Rode: go test ./01-fundamentos/05-erros/ -v
package validacao

import (
	"errors"
	"fmt"
)

// ErrNaoEncontrado é um "sentinel error": um valor de erro fixo que quem chama compara com errors.Is.
var ErrNaoEncontrado = errors.New("não encontrado")

// ErroValidacao é um tipo de erro customizado: carrega dados extras.
// Quem chama extrai com errors.As.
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

// ValidarUsuario verifica as regras abaixo e retorna TODOS os problemas encontrados,
// combinados com errors.Join. Se não houver problemas, retorna nil.
//
//   - Nome vazio          → &ErroValidacao{Campo: "nome",  Mensagem: "obrigatório"}
//   - Email sem "@"       → &ErroValidacao{Campo: "email", Mensagem: "formato inválido"}
//   - Idade < 0 ou > 150  → &ErroValidacao{Campo: "idade", Mensagem: "fora do intervalo"}
func ValidarUsuario(u Usuario) error {
	// TODO: acumule em um []error e retorne errors.Join(erros...)
	return nil
}

// BuscarUsuario procura o usuário pelo ID.
// Se não existir, retorna o erro EMBRULHADO com contexto, no formato:
//
//	"buscar usuário 42: não encontrado"
//
// e de forma que errors.Is(err, ErrNaoEncontrado) continue verdadeiro.
// Dica: fmt.Errorf com o verbo %w.
func BuscarUsuario(repo map[int]Usuario, id int) (Usuario, error) {
	// TODO: implemente
	return Usuario{}, nil
}

// ExecutarSeguro executa f e transforma um eventual panic em erro, no formato:
//
//	"panic recuperado: <valor do panic>"
//
// Se f não entrar em panic, retorna o erro que f retornar.
// Dica: defer + recover() + retorno nomeado (err error).
func ExecutarSeguro(f func() error) (err error) {
	// TODO: implemente
	return f()
}
