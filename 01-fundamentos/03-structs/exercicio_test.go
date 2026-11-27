package conta

import (
	"errors"
	"math"
	"testing"
)

func quase(a, b float64) bool { return math.Abs(a-b) < 0.001 }

func TestNovaConta(t *testing.T) {
	c := NovaConta("Ana")
	if c.Titular != "Ana" || c.Saldo() != 0 {
		t.Errorf("NovaConta(\"Ana\") = %+v; esperado titular Ana e saldo 0", c)
	}
}

func TestDepositar(t *testing.T) {
	c := NovaConta("Ana")
	if err := c.Depositar(100); err != nil {
		t.Fatalf("Depositar(100) retornou erro: %v", err)
	}
	if !quase(c.Saldo(), 100) {
		t.Errorf("saldo = %v; esperado 100", c.Saldo())
	}
	for _, v := range []float64{0, -10} {
		if err := c.Depositar(v); !errors.Is(err, ErrValorInvalido) {
			t.Errorf("Depositar(%v) deveria retornar ErrValorInvalido, veio %v", v, err)
		}
	}
}

func TestSacar(t *testing.T) {
	c := NovaConta("Ana")
	_ = c.Depositar(50)

	if err := c.Sacar(80); !errors.Is(err, ErrSaldoInsuficiente) {
		t.Errorf("Sacar(80) com saldo 50 deveria retornar ErrSaldoInsuficiente, veio %v", err)
	}
	if !quase(c.Saldo(), 50) {
		t.Errorf("saque recusado não pode alterar o saldo: %v", c.Saldo())
	}
	if err := c.Sacar(-1); !errors.Is(err, ErrValorInvalido) {
		t.Errorf("Sacar(-1) deveria retornar ErrValorInvalido, veio %v", err)
	}
	if err := c.Sacar(20); err != nil || !quase(c.Saldo(), 30) {
		t.Errorf("Sacar(20) → err=%v saldo=%v; esperado nil e 30", err, c.Saldo())
	}
}

func TestTransferir(t *testing.T) {
	a, b := NovaConta("Ana"), NovaConta("Bruno")
	_ = a.Depositar(100)

	if err := Transferir(a, b, 40); err != nil {
		t.Fatalf("Transferir(40) erro: %v", err)
	}
	if !quase(a.Saldo(), 60) || !quase(b.Saldo(), 40) {
		t.Errorf("após transferir 40: a=%v b=%v; esperado 60 e 40", a.Saldo(), b.Saldo())
	}

	if err := Transferir(a, b, 1000); !errors.Is(err, ErrSaldoInsuficiente) {
		t.Errorf("transferência sem saldo deveria falhar com ErrSaldoInsuficiente, veio %v", err)
	}
	if !quase(a.Saldo(), 60) || !quase(b.Saldo(), 40) {
		t.Errorf("transferência falha não pode alterar saldos: a=%v b=%v", a.Saldo(), b.Saldo())
	}
}

func TestContaPoupanca(t *testing.T) {
	p := &ContaPoupanca{Conta: NovaConta("Carla"), TaxaMensal: 0.10}
	_ = p.Depositar(1000) // método promovido de *Conta

	juros := p.RenderJuros(2) // 1000 → 1100 → 1210
	if !quase(juros, 210) || !quase(p.Saldo(), 1210) {
		t.Errorf("RenderJuros(2) = %v, saldo %v; esperado 210 e 1210", juros, p.Saldo())
	}
	if p.Titular != "Carla" {
		t.Errorf("campo promovido Titular = %q; esperado Carla", p.Titular)
	}
}
