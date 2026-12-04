// Comando benchmark executa os 27 experimentos e grava as métricas em CSV.
package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"testing"

	"ed2/grafo"
)

type busca func(string, string) (grafo.ResultadoCaminho, error)

var resultado grafo.ResultadoCaminho

// medir exclui a preparação do grafo. Atribuir a saída global preserva o
// trabalho de reconstrução do caminho durante a medição.
func medir(executar busca, destino string) testing.BenchmarkResult {
	return testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var err error
			resultado, err = executar("0", destino)
			if err != nil || !resultado.Encontrado {
				b.Fatalf("busca falhou: %v", err)
			}
		}
	})
}

// Uniforme e variado compartilham a cadeia e os atalhos de até oito vértices.
func montar(cenario string, n int) (*grafo.Grafo, int) {
	g := grafo.Novo(true)
	rng := rand.New(rand.NewSource(416))
	arestas := 0
	for i := 0; i < n-1; i++ {
		origem := strconv.Itoa(i)
		peso := 1.0
		if cenario == "variado" {
			peso = float64(1 + rng.Intn(7))
		}
		if err := g.AdicionarAresta(origem, strconv.Itoa(i+1), peso); err != nil {
			log.Fatal(err)
		}
		arestas++
		if cenario != "cadeia" && i%8 == 0 {
			peso = 1
			if cenario == "variado" {
				peso = float64(65 + rng.Intn(36))
			}
			if err := g.AdicionarAresta(origem, strconv.Itoa(min(i+8, n-1)), peso); err != nil {
				log.Fatal(err)
			}
			arestas++
		}
	}
	return g, arestas
}

func main() {
	log.SetFlags(0)
	runtime.GOMAXPROCS(1)
	w := csv.NewWriter(os.Stdout)
	gravar := func(campos ...string) {
		if err := w.Write(campos); err != nil {
			log.Fatal(err)
		}
		w.Flush()
		if err := w.Error(); err != nil {
			log.Fatal(err)
		}
	}
	gravar("cenario", "vertices", "arestas", "algoritmo", "execucoes", "ns_op", "bytes_op", "alocacoes_op", "saltos", "peso_total", "visitados", "pico_fronteira", "bytes_fronteira", "passos")
	inteiro := strconv.Itoa
	for _, cenario := range []string{"uniforme", "variado", "cadeia"} {
		for _, n := range []int{1000, 10000, 50000} {
			g, arestas := montar(cenario, n)
			destino := inteiro(n - 1)
			for _, a := range []struct {
				nome     string
				executar busca
			}{
				{"BFS", g.BFS}, {"DFS", g.DFS}, {"Dijkstra", g.Dijkstra},
			} {
				medicao := medir(a.executar, destino)
				r := resultado
				gravar(cenario, inteiro(n), inteiro(arestas), a.nome, inteiro(medicao.N),
					fmt.Sprint(medicao.NsPerOp()), fmt.Sprint(medicao.AllocedBytesPerOp()), fmt.Sprint(medicao.AllocsPerOp()),
					inteiro(r.Saltos), strconv.FormatFloat(r.PesoTotal, 'f', -1, 64),
					inteiro(r.Visitados), inteiro(r.PicoFronteira), inteiro(r.BytesFronteira), inteiro(r.Passos))
			}
		}
	}
}
