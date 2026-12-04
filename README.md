# Trabalho-sandro

Trabalho final de Estrutura de Dados 2 (ESW416). Implementação em Go de BFS, DFS e Dijkstra sobre listas de adjacência, com testes, benchmarks e relatório técnico.

## Executar

Requer Go 1.22 ou posterior. O programa usa somente a biblioteca padrão.

```powershell
go test ./...
go vet ./...
go run ./cmd/busca testdata/campus.txt CampusCentral HospitalEscola
```

A consulta emite um objeto JSON por algoritmo. `Encontrado` indica se a rota existe. Uma origem ou destino desconhecido gera erro. Para origem igual ao destino, o caminho tem um vértice e custo zero.

## Formato do arquivo

O cabeçalho contém `V E TIPO`. Use `D` para arestas direcionadas e `ND` para arestas não direcionadas. Depois, forneça uma linha `origem destino peso` para cada aresta. Os nomes não contêm espaços. Os pesos são números positivos e finitos em `float64`, com ponto decimal. É possível declarar vértices isolados com `v nome`. Linhas vazias e comentários a partir de `#` são aceitos. O leitor valida as contagens do cabeçalho.

## Interpretar as métricas

- **Custo** é o número de saltos no BFS e no DFS, e a soma dos pesos no Dijkstra. **PesoTotal** permite comparar as três rotas usando a mesma unidade.
- **Visitados** conta vértices processados até a parada, incluindo o destino quando alcançado. No DFS, o processamento começa quando o quadro entra na pilha. No Dijkstra, entradas obsoletas do heap não contam como novos vértices.
- **Passos** conta arestas examinadas, incluindo arestas para vértices já conhecidos. Em grafos não direcionados, cada sentido pode ser examinado separadamente.
- **PicoFronteira** mede a maior quantidade simultânea de entradas ativas. **BytesFronteira** estima o maior espaço reservado pelo vetor da fronteira, por capacidade vezes tamanho da entrada. O heap pode incluir entradas obsoletas pendentes.

## Reproduzir o benchmark

```powershell
./benchmark.ps1
```

O script gera `resultados.csv`. Em um terminal sem PowerShell, use `go run ./cmd/benchmark > resultados.csv`. A bateria testa três algoritmos, três cenários e três tamanhos, totalizando 27 linhas de dados. Usa grafos direcionados, origem 0, destino V − 1, semente 416 e `GOMAXPROCS=1`. O CSV inclui tempo médio de execução em ns/op e volume de alocações em bytes/op e alocações/op. A construção dos grafos fica fora das medições. Os dados que acompanham a entrega correspondem à máquina identificada no relatório.

- **Uniforme** usa uma cadeia com atalhos de até oito posições, todos de peso 1.
- **Variado** mantém a topologia. As arestas consecutivas pesam de 1 a 7 e os atalhos pesam de 65 a 100.
- **Cadeia** retira os atalhos e usa peso 1 nas arestas consecutivas.

O [relatório técnico](output/pdf/Relatorio-Tecnico-ED2.pdf) apresenta a metodologia, os gráficos e a análise. A implementação de Dijkstra usa relaxamento e uma fila de prioridades de mínimo. Consulte o [artigo original de Dijkstra](https://doi.org/10.1007/BF01386390) e a [documentação oficial de container/heap](https://pkg.go.dev/container/heap).
