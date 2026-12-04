// Package grafo implementa buscas em grafos ponderados por listas de adjacência.
package grafo

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

type aresta struct {
	destino int
	peso    float64
}

// Grafo associa nomes a índices usados nas listas de adjacência.
type Grafo struct {
	direcionado bool
	indices     map[string]int
	nomes       []string
	adj         [][]aresta
}

// Novo cria um grafo vazio com a orientação indicada.
func Novo(direcionado bool) *Grafo {
	return &Grafo{direcionado: direcionado, indices: make(map[string]int)}
}

// AdicionarVertice inclui um vértice, mesmo quando ele não tem arestas.
func (g *Grafo) AdicionarVertice(nome string) {
	if _, existe := g.indices[nome]; existe {
		return
	}
	g.indices[nome] = len(g.nomes)
	g.nomes = append(g.nomes, nome)
	g.adj = append(g.adj, nil)
}

// AdicionarAresta inclui os extremos e acrescenta uma aresta de peso positivo.
func (g *Grafo) AdicionarAresta(origem, destino string, peso float64) error {
	if peso <= 0 || math.IsNaN(peso) || math.IsInf(peso, 0) {
		return fmt.Errorf("o peso deve ser positivo e finito")
	}
	g.AdicionarVertice(origem)
	g.AdicionarVertice(destino)
	u, v := g.indices[origem], g.indices[destino]
	g.adj[u] = append(g.adj[u], aresta{v, peso})
	if !g.direcionado && u != v {
		g.adj[v] = append(g.adj[v], aresta{u, peso})
	}
	return nil
}

// Ler importa V E D/ND seguido de E linhas origem destino peso.
// A extensão "v nome" permite declarar vértices isolados.
func Ler(entrada io.Reader) (*Grafo, error) {
	scanner := bufio.NewScanner(entrada)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	var g *Grafo
	var vertices, arestas, lidas, linha int
	for scanner.Scan() {
		linha++
		dado, _, _ := strings.Cut(scanner.Text(), "#")
		campos := strings.Fields(dado)
		if len(campos) == 0 {
			continue
		}
		if g == nil {
			if len(campos) != 3 || (campos[2] != "D" && campos[2] != "ND") {
				return nil, fmt.Errorf("linha %d: esperado V E D/ND", linha)
			}
			var e1, e2 error
			vertices, e1 = strconv.Atoi(campos[0])
			arestas, e2 = strconv.Atoi(campos[1])
			if e1 != nil || e2 != nil || vertices < 0 || arestas < 0 {
				return nil, fmt.Errorf("linha %d: contagens inválidas", linha)
			}
			g = Novo(campos[2] == "D")
			continue
		}
		if len(campos) == 2 && campos[0] == "v" {
			g.AdicionarVertice(campos[1])
			continue
		}
		if len(campos) != 3 {
			return nil, fmt.Errorf("linha %d: esperado origem destino peso", linha)
		}
		peso, err := strconv.ParseFloat(campos[2], 64)
		if err != nil {
			return nil, fmt.Errorf("linha %d: peso inválido: %w", linha, err)
		}
		if err := g.AdicionarAresta(campos[0], campos[1], peso); err != nil {
			return nil, fmt.Errorf("linha %d: %w", linha, err)
		}
		lidas++
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if g == nil {
		return nil, fmt.Errorf("cabeçalho V E D/ND ausente")
	}
	if len(g.nomes) != vertices || lidas != arestas {
		return nil, fmt.Errorf("cabeçalho declara %d vértices e %d arestas; leitura encontrou %d e %d", vertices, arestas, len(g.nomes), lidas)
	}
	return g, nil
}
