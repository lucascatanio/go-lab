# 02 · Coleções: slices e maps

⏱️ ~2h

```powershell
go test ./01-fundamentos/02-colecoes/ -v
```

## Conceitos

**Array** tem tamanho fixo e faz parte do tipo (`[3]int` ≠ `[4]int`). Quase não se usa diretamente.

**Slice** é a "List<T>" do Go: uma *janela* (ponteiro, len, cap) sobre um array.

```go
nums := []int{1, 2, 3}
nums = append(nums, 4)          // append pode realocar: sempre reatribua!
buf := make([]int, 0, 100)      // len 0, capacidade 100 (evita realocações)
parte := nums[1:3]              // [2 3]: compartilha memória com nums!
copia := slices.Clone(nums)     // cópia independente
```

⚠️ **A pegadinha clássica:** `parte := nums[1:3]` não copia. Alterar `parte[0]` altera `nums[1]`. O teste de `Inverter` existe para você sentir isso.

**Map** é o `Dictionary<K,V>`:

```go
idades := map[string]int{"ana": 30}
idades["bruno"] = 25
v, ok := idades["carla"]   // "comma ok": ok=false e v=0 se não existir
delete(idades, "ana")
for k, v := range idades { } // ⚠️ ordem de iteração é ALEATÓRIA de propósito
```

Map `nil` pode ser lido, mas **escrever nele dá panic**. Sempre crie com `make` ou literal.

**Pacotes úteis** (substituem boa parte do LINQ): `slices` (`Sort`, `Contains`, `Index`, `Max`, `Reverse`, `Equal`) e `maps` (`Keys`, `Values`, `Clone`).

## Ponte com C#

| C# | Go |
|---|---|
| `new List<int>()` | `[]int{}` ou `make([]int, 0)` |
| `list.Add(x)` | `list = append(list, x)` |
| `list.Count` | `len(list)` |
| `dict.TryGetValue(k, out v)` | `v, ok := m[k]` |
| `HashSet<int>` | `map[int]struct{}` |
| `list.OrderBy(...).Take(n)` | `slices.SortFunc(...)` + `list[:n]` |

## Desafio extra

Reescreva `TopN` usando `maps.Keys` + `slices.Collect` (iteradores, Go 1.23+).

➡️ Próximo: [03-structs](../03-structs/README.md)
