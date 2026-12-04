// Comando busca executa os três algoritmos sobre um arquivo de grafo.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"ed2/grafo"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 4 {
		log.Fatal("uso: go run ./cmd/busca <arquivo> <origem> <destino>")
	}
	arquivo, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	g, err := grafo.Ler(arquivo)
	arquivo.Close()
	if err != nil {
		log.Fatal(err)
	}
	saida := json.NewEncoder(os.Stdout)
	saida.SetIndent("", "  ")
	for _, busca := range []struct {
		nome     string
		executar func(string, string) (grafo.ResultadoCaminho, error)
	}{{"BFS", g.BFS}, {"DFS", g.DFS}, {"Dijkstra", g.Dijkstra}} {
		resultado, err := busca.executar(os.Args[2], os.Args[3])
		if err != nil {
			log.Fatal(fmt.Errorf("%s: %w", busca.nome, err))
		}
		if err := saida.Encode(struct {
			Algoritmo string
			grafo.ResultadoCaminho
		}{busca.nome, resultado}); err != nil {
			log.Fatal(err)
		}
	}
}
