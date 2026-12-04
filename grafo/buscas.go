package grafo

import (
	"container/heap"
	"fmt"
	"math"
	"slices"
	"unsafe"
)

// ResultadoCaminho inclui o custo na unidade da busca e o peso para comparação.
// Passos conta as arestas examinadas. BytesFronteira considera a capacidade
// da estrutura principal, sem cabeçalhos, temporários ou estado auxiliar.
type ResultadoCaminho struct {
	Encontrado     bool
	Caminho        []string
	Custo          float64
	Saltos         int
	PesoTotal      float64
	Visitados      int
	PicoFronteira  int
	BytesFronteira int
	Passos         int
}

func (g *Grafo) extremos(origem, destino string) (int, int, error) {
	u, ok := g.indices[origem]
	if !ok {
		return 0, 0, fmt.Errorf("origem desconhecida: %q", origem)
	}
	v, ok := g.indices[destino]
	if !ok {
		return 0, 0, fmt.Errorf("destino desconhecido: %q", destino)
	}
	return u, v, nil
}

// Cada predecessor guarda a aresta escolhida, inclusive em grafos com arestas paralelas.
type predecessor struct {
	vertice int
	peso    float64
	marcado bool
}

func (g *Grafo) montar(r ResultadoCaminho, pais []predecessor, u, v int, ponderado bool) ResultadoCaminho {
	r.Encontrado = true
	for atual := v; atual != u; atual = pais[atual].vertice {
		r.Caminho = append(r.Caminho, g.nomes[atual])
	}
	r.Caminho = append(r.Caminho, g.nomes[u])
	slices.Reverse(r.Caminho)
	r.Saltos = len(r.Caminho) - 1
	// Soma na ordem da origem ao destino, igual aos relaxamentos.
	for _, nome := range r.Caminho[1:] {
		r.PesoTotal += pais[g.indices[nome]].peso
	}
	r.Custo = float64(r.Saltos)
	if ponderado {
		r.Custo = r.PesoTotal
	}
	return r
}

// BFS percorre em ordem de descoberta e minimiza a quantidade de saltos.
func (g *Grafo) BFS(origem, destino string) (ResultadoCaminho, error) {
	u, v, err := g.extremos(origem, destino)
	if err != nil {
		return ResultadoCaminho{}, err
	}
	pais := make([]predecessor, len(g.nomes))
	pais[u].marcado = true
	fila := []int{u}
	inicio, quantidade := 0, 1
	r := ResultadoCaminho{PicoFronteira: 1, BytesFronteira: int(unsafe.Sizeof(u))}
	for quantidade > 0 {
		atual := fila[inicio]
		inicio = (inicio + 1) % len(fila)
		quantidade--
		r.Visitados++
		if atual == v {
			return g.montar(r, pais, u, v, false), nil
		}
		for _, a := range g.adj[atual] {
			r.Passos++
			if pais[a.destino].marcado {
				continue
			}
			pais[a.destino] = predecessor{atual, a.peso, true}
			// A fila circular reaproveita as posições liberadas pelas remoções.
			if quantidade == len(fila) {
				nova := make([]int, 2*len(fila))
				copiados := copy(nova, fila[inicio:])
				copy(nova[copiados:], fila[:inicio])
				fila, inicio = nova, 0
				r.BytesFronteira = len(fila) * int(unsafe.Sizeof(u))
			}
			fila[(inicio+quantidade)%len(fila)] = a.destino
			quantidade++
			r.PicoFronteira = max(r.PicoFronteira, quantidade)
		}
	}
	return r, nil
}

type quadro struct{ vertice, proxima int }

// DFS usa quadros explícitos para reproduzir a ordem da busca recursiva.
func (g *Grafo) DFS(origem, destino string) (ResultadoCaminho, error) {
	u, v, err := g.extremos(origem, destino)
	if err != nil {
		return ResultadoCaminho{}, err
	}
	pais := make([]predecessor, len(g.nomes))
	pais[u].marcado = true
	pilha := []quadro{{vertice: u}}
	r := ResultadoCaminho{Visitados: 1, PicoFronteira: 1, BytesFronteira: int(unsafe.Sizeof(quadro{}))}
	for len(pilha) > 0 {
		topo := &pilha[len(pilha)-1]
		if topo.vertice == v {
			return g.montar(r, pais, u, v, false), nil
		}
		vizinhos := g.adj[topo.vertice]
		if topo.proxima == len(vizinhos) {
			pilha = pilha[:len(pilha)-1]
			continue
		}
		a := vizinhos[topo.proxima]
		topo.proxima++
		r.Passos++
		if pais[a.destino].marcado {
			continue
		}
		pais[a.destino] = predecessor{topo.vertice, a.peso, true}
		pilha = append(pilha, quadro{vertice: a.destino})
		r.Visitados++
		r.PicoFronteira = max(r.PicoFronteira, len(pilha))
		r.BytesFronteira = cap(pilha) * int(unsafe.Sizeof(quadro{}))
	}
	return r, nil
}

type item struct {
	vertice   int
	distancia float64
}
type filaPrioridade []item

func (f filaPrioridade) Len() int { return len(f) }
func (f filaPrioridade) Less(i, j int) bool {
	if f[i].distancia == f[j].distancia {
		return f[i].vertice < f[j].vertice
	}
	return f[i].distancia < f[j].distancia
}
func (f filaPrioridade) Swap(i, j int) { f[i], f[j] = f[j], f[i] }
func (f *filaPrioridade) Push(x any)   { *f = append(*f, x.(item)) }
func (f *filaPrioridade) Pop() any {
	ultimo := len(*f) - 1
	x := (*f)[ultimo]
	*f = (*f)[:ultimo]
	return x
}

// Dijkstra finaliza o vértice de menor distância e minimiza a soma dos pesos.
// Uma melhora insere nova prioridade, e a entrada antiga é ignorada ao sair.
func (g *Grafo) Dijkstra(origem, destino string) (ResultadoCaminho, error) {
	u, v, err := g.extremos(origem, destino)
	if err != nil {
		return ResultadoCaminho{}, err
	}
	pais := make([]predecessor, len(g.nomes))
	dist := make([]float64, len(g.nomes))
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	dist[u] = 0
	fila := filaPrioridade{{vertice: u}}
	r := ResultadoCaminho{PicoFronteira: 1, BytesFronteira: int(unsafe.Sizeof(item{}))}
	for fila.Len() > 0 {
		atual := heap.Pop(&fila).(item)
		if atual.distancia != dist[atual.vertice] {
			continue
		}
		r.Visitados++
		if atual.vertice == v {
			return g.montar(r, pais, u, v, true), nil
		}
		for _, a := range g.adj[atual.vertice] {
			r.Passos++
			candidata := atual.distancia + a.peso
			if candidata >= dist[a.destino] {
				continue
			}
			dist[a.destino] = candidata
			pais[a.destino] = predecessor{vertice: atual.vertice, peso: a.peso}
			heap.Push(&fila, item{a.destino, candidata})
			r.PicoFronteira = max(r.PicoFronteira, fila.Len())
			r.BytesFronteira = cap(fila) * int(unsafe.Sizeof(item{}))
		}
	}
	// Se o destino é alcançável, a ausência de distância finita indica overflow.
	if alcance, _ := g.BFS(origem, destino); alcance.Encontrado {
		return r, fmt.Errorf("o menor custo excede o intervalo de float64")
	}
	return r, nil
}
