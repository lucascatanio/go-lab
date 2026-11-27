// Package conta: structs, métodos, ponteiros e encapsulamento.
//
// Rode: go test ./01-fundamentos/03-structs/ -v
package conta

import "errors"

var (
	ErrValorInvalido     = errors.New("valor deve ser maior que zero")
	ErrSaldoInsuficiente = errors.New("saldo insuficiente")
)

// Conta é uma conta bancária simples.
// Titular é exportado (maiúscula). saldo é privado ao package (minúscula):
// quem usa o package só altera o saldo pelos métodos.
type Conta struct {
	Titular string
	saldo   float64
}

// NovaConta é o "construtor": em Go é só uma função comum que retorna *Conta.
func NovaConta(titular string) *Conta {
	// TODO: implemente
	return &Conta{}
}

// Saldo retorna o saldo atual.
func (c *Conta) Saldo() float64 {
	// TODO: implemente
	return 0
}

// Depositar soma valor ao saldo. Valor <= 0 retorna ErrValorInvalido.
// Pergunta: por que o receiver precisa ser ponteiro (*Conta) aqui?
func (c *Conta) Depositar(valor float64) error {
	// TODO: implemente
	return nil
}

// Sacar subtrai valor do saldo.
// Valor <= 0 → ErrValorInvalido. Valor > saldo → ErrSaldoInsuficiente (saldo não muda).
func (c *Conta) Sacar(valor float64) error {
	// TODO: implemente
	return nil
}

// Transferir move valor de origem para destino.
// Se o saque falhar, nada muda e o erro é retornado.
func Transferir(origem, destino *Conta, valor float64) error {
	// TODO: implemente
	return nil
}

// ContaPoupanca "herda" de Conta por EMBEDDING (composição, não herança).
// Todos os métodos de *Conta ficam disponíveis em *ContaPoupanca.
type ContaPoupanca struct {
	*Conta
	TaxaMensal float64 // ex.: 0.01 = 1% ao mês
}

// RenderJuros aplica a taxa mensal sobre o saldo atual, uma vez por mês, durante `meses` meses
// (juros compostos), e retorna o valor total de juros creditado.
func (p *ContaPoupanca) RenderJuros(meses int) float64 {
	// TODO: implemente
	return 0
}
