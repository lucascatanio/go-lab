# 01 · Básico: variáveis, funções e controle de fluxo

⏱️ ~2h · Abra `exercicio.go`, implemente os `TODO` e faça os testes passarem.

```powershell
go test ./01-fundamentos/01-basico/ -v
```

## Conceitos

```go
var idade int = 30        // declaração explícita
nome := "Ana"             // declaração curta com inferência (só dentro de funções)
const Pi = 3.14159        // constante

var x int                 // zero value: 0. string → "", bool → false, ponteiro → nil
```

**Funções retornam vários valores.** É assim que Go trata erros (sem exceções):

```go
func Dividir(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("divisão por zero")
    }
    return a / b, nil
}

q, err := Dividir(10, 2)
if err != nil {
    // trate o erro
}
```

**Só existe `for`:**

```go
for i := 0; i < 10; i++ { }   // clássico
for cond { }                  // equivale ao while
for { }                       // loop infinito
for i, v := range lista { }   // foreach
for i := range 10 { }         // Go 1.22+: 0..9
```

**`switch` não precisa de `break`** e pode não ter expressão:

```go
switch {
case n < 0:
    return "negativo"
default:
    return "positivo"
}
```

## Ponte com C#

| C# | Go |
|---|---|
| `var x = 10;` | `x := 10` |
| `int Soma(int a, int b)` | `func Soma(a, b int) int` |
| `(int, string) Tupla()` | `func Tupla() (int, string)` |
| `throw new Exception()` | `return ..., err` |
| `$"Olá, {nome}!"` | `fmt.Sprintf("Olá, %s!", nome)` |
| `while (x) {}` | `for x {}` |
| `public` / `private` | Letra **maiúscula** = exportado; minúscula = privado ao package |

## Sobre os testes

Abra `exercicio_test.go`. O padrão de **table-driven tests** (uma lista de casos e um laço) é o idioma mais comum em Go. Você vai escrever muitos assim. `t.Run` cria subtestes, parecido com `[Theory]` + `[InlineData]` do xUnit.

## Desafio extra

Escreva um teste novo `TestDividirNegativos` e descubra o que Go faz com `-17 / 5` e `-17 % 5`. É igual ao C#?

➡️ Próximo: [02-colecoes](../02-colecoes/README.md)
