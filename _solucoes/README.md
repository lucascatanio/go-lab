# Soluções de referência

Esta pasta espelha a estrutura do lab com **uma** solução possível para cada `exercicio.go` / `handlers.go`.

- O Go **ignora** pastas que começam com `_`, então estas soluções nunca interferem no `go test ./...`.
- Tente sozinho pelo menos 20 minutos antes de abrir. Se abrir, feche e reescreva de memória: é aí que o aprendizado fixa.
- Compare com a sua: a sua pode ser melhor. Pergunte-se por que cada escolha foi feita (ex.: por que `map[int]struct{}` e não `map[int]bool`?).

## Conferir uma solução contra os testes (PowerShell)

```powershell
# exemplo: testar a solução do exercício 04 sem mexer no seu código
$tmp = "$env:TEMP\golab-check"
Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue
Copy-Item . $tmp -Recurse
Copy-Item _solucoes\01-fundamentos\04-interfaces\exercicio.go "$tmp\01-fundamentos\04-interfaces\" -Force
Push-Location $tmp; go test ./01-fundamentos/04-interfaces/ -v; Pop-Location
```
