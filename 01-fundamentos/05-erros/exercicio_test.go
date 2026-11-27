package validacao

import (
	"errors"
	"testing"
)

func camposInvalidos(err error) map[string]bool {
	campos := map[string]bool{}
	// errors.Join produz um erro com o método Unwrap() []error
	if multi, ok := err.(interface{ Unwrap() []error }); ok {
		for _, e := range multi.Unwrap() {
			var ev *ErroValidacao
			if errors.As(e, &ev) {
				campos[ev.Campo] = true
			}
		}
	}
	return campos
}

func TestValidarUsuarioValido(t *testing.T) {
	u := Usuario{Nome: "Ana", Email: "ana@exemplo.com", Idade: 30}
	if err := ValidarUsuario(u); err != nil {
		t.Errorf("usuário válido retornou erro: %v", err)
	}
}

func TestValidarUsuarioInvalido(t *testing.T) {
	u := Usuario{Nome: "", Email: "sem-arroba", Idade: 200}
	err := ValidarUsuario(u)
	if err == nil {
		t.Fatal("esperava erro para usuário inválido")
	}

	var ev *ErroValidacao
	if !errors.As(err, &ev) {
		t.Fatalf("errors.As deveria encontrar um *ErroValidacao em %v", err)
	}

	campos := camposInvalidos(err)
	for _, c := range []string{"nome", "email", "idade"} {
		if !campos[c] {
			t.Errorf("faltou erro para o campo %q (veio: %v)", c, err)
		}
	}
}

func TestValidarSoIdade(t *testing.T) {
	err := ValidarUsuario(Usuario{Nome: "Bia", Email: "b@x.com", Idade: -1})
	campos := camposInvalidos(err)
	if len(campos) != 1 || !campos["idade"] {
		t.Errorf("esperava apenas erro de idade, veio %v", err)
	}
}

func TestBuscarUsuario(t *testing.T) {
	repo := map[int]Usuario{1: {ID: 1, Nome: "Ana"}}

	u, err := BuscarUsuario(repo, 1)
	if err != nil || u.Nome != "Ana" {
		t.Errorf("BuscarUsuario(1) = (%+v, %v); esperado Ana e nil", u, err)
	}

	_, err = BuscarUsuario(repo, 42)
	if !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("errors.Is(err, ErrNaoEncontrado) deveria ser true; err = %v", err)
	}
	if err.Error() != "buscar usuário 42: não encontrado" {
		t.Errorf("mensagem = %q; esperado %q", err.Error(), "buscar usuário 42: não encontrado")
	}
}

func TestExecutarSeguro(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("o panic escapou de ExecutarSeguro: %v", r)
		}
	}()

	err := ExecutarSeguro(func() error {
		var m map[string]int
		m["boom"] = 1 // panic: escrever em map nil
		return nil
	})
	if err == nil {
		t.Fatal("esperava erro a partir do panic")
	}
	const prefixo = "panic recuperado: "
	if len(err.Error()) < len(prefixo) || err.Error()[:len(prefixo)] != prefixo {
		t.Errorf("mensagem = %q; deveria começar com %q", err.Error(), prefixo)
	}

	sentinela := errors.New("falha normal")
	if err := ExecutarSeguro(func() error { return sentinela }); !errors.Is(err, sentinela) {
		t.Errorf("erro normal deveria ser repassado; veio %v", err)
	}
}
