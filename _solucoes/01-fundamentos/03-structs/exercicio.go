package conta

import "errors"

var (
	ErrValorInvalido     = errors.New("valor deve ser maior que zero")
	ErrSaldoInsuficiente = errors.New("saldo insuficiente")
)

type Conta struct {
	Titular string
	saldo   float64
}

func NovaConta(titular string) *Conta {
	return &Conta{Titular: titular}
}

func (c *Conta) Saldo() float64 { return c.saldo }

func (c *Conta) Depositar(valor float64) error {
	if valor <= 0 {
		return ErrValorInvalido
	}
	c.saldo += valor
	return nil
}

func (c *Conta) Sacar(valor float64) error {
	if valor <= 0 {
		return ErrValorInvalido
	}
	if valor > c.saldo {
		return ErrSaldoInsuficiente
	}
	c.saldo -= valor
	return nil
}

func Transferir(origem, destino *Conta, valor float64) error {
	if err := origem.Sacar(valor); err != nil {
		return err
	}
	return destino.Depositar(valor)
}

type ContaPoupanca struct {
	*Conta
	TaxaMensal float64
}

func (p *ContaPoupanca) RenderJuros(meses int) float64 {
	total := 0.0
	for range meses {
		juros := p.saldo * p.TaxaMensal
		p.saldo += juros
		total += juros
	}
	return total
}
