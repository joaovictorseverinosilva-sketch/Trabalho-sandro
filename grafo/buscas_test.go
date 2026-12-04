package grafo

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestBuscasPonderadas(t *testing.T) {
	g, err := Ler(strings.NewReader("5 6 D\nA B 2\nA C 100\nB D 2\nD C 2\nB C 50\nC A 3\nv isolado\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, caso := range []struct {
		nome        string
		busca       func(string, string) (ResultadoCaminho, error)
		caminho     []string
		custo, peso float64
	}{
		{"BFS", g.BFS, []string{"A", "C"}, 1, 100},
		{"DFS", g.DFS, []string{"A", "B", "D", "C"}, 3, 6},
		{"Dijkstra", g.Dijkstra, []string{"A", "B", "D", "C"}, 6, 6},
	} {
		t.Run(caso.nome, func(t *testing.T) {
			r, err := caso.busca("A", "C")
			if err != nil || !r.Encontrado || !slices.Equal(r.Caminho, caso.caminho) ||
				r.Custo != caso.custo || r.PesoTotal != caso.peso || r.Saltos != len(caso.caminho)-1 ||
				r.Visitados < 2 || r.PicoFronteira < 1 || r.BytesFronteira < 1 || r.Passos < 1 {
				t.Fatalf("resultado inesperado: %+v, %v", r, err)
			}
			r, err = caso.busca("A", "isolado")
			if err != nil || r.Encontrado || len(r.Caminho) != 0 || r.Visitados != 4 {
				t.Fatalf("inalcançável: %+v, %v", r, err)
			}
			r, err = caso.busca("A", "A")
			if err != nil || !r.Encontrado || r.Custo != 0 || r.Visitados != 1 || r.PicoFronteira != 1 || r.Passos != 0 || !slices.Equal(r.Caminho, []string{"A"}) {
				t.Fatalf("mesmo vértice: %+v, %v", r, err)
			}
			if _, err = caso.busca("A", "ausente"); err == nil {
				t.Fatal("vértice desconhecido aceito")
			}
		})
	}
}

func TestPesosUniformesEDirecao(t *testing.T) {
	for _, tipo := range []string{"D", "ND"} {
		g, err := Ler(strings.NewReader("3 2 " + tipo + "\nA B 1\nB C 1\n"))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := g.BFS("A", "C")
		d, _ := g.Dijkstra("A", "C")
		if !b.Encontrado || !d.Encontrado || !slices.Equal(b.Caminho, d.Caminho) || b.Custo != d.Custo || d.Custo != 2 {
			t.Fatalf("BFS=%+v Dijkstra=%+v", b, d)
		}
		volta, _ := g.BFS("C", "A")
		if volta.Encontrado != (tipo == "ND") {
			t.Fatalf("direção incorreta para %s", tipo)
		}
	}
}

func TestLeituraInvalida(t *testing.T) {
	for _, entrada := range []string{"", "2 1 X\na b 1", "2 1 D\na b", "2 1 D\na b 0", "2 1 D\na b -1", "2 1 D\na b NaN", "2 1 D\na b +Inf", "2 2 D\na b 1", "3 1 D\na b 1"} {
		if _, err := Ler(strings.NewReader(entrada)); err == nil {
			t.Errorf("entrada inválida aceita: %q", entrada)
		}
	}
}

func TestCadeiaLonga(t *testing.T) {
	const n = 50000
	g := Novo(true)
	for i := 1; i < n; i++ {
		if err := g.AdicionarAresta(strconv.Itoa(i-1), strconv.Itoa(i), 1); err != nil {
			t.Fatal(err)
		}
	}
	for _, caso := range []struct {
		busca func(string, string) (ResultadoCaminho, error)
		pico  int
	}{{g.BFS, 1}, {g.DFS, n}, {g.Dijkstra, 1}} {
		r, err := caso.busca("0", strconv.Itoa(n-1))
		if err != nil || !r.Encontrado || r.Visitados != n || r.Passos != n-1 ||
			r.PicoFronteira != caso.pico || r.Custo != n-1 || len(r.Caminho) != n {
			t.Fatalf("cadeia: saltos=%d, visitados=%d, passos=%d, pico=%d, err=%v", r.Saltos, r.Visitados, r.Passos, r.PicoFronteira, err)
		}
	}
}

func TestDijkstraPesosParalelosEOverflow(t *testing.T) {
	g := Novo(true)
	for _, a := range []struct {
		u, v string
		p    float64
	}{
		{"A", "B", 9}, {"A", "B", 2}, {"B", "C", math.MaxFloat64}, {"C", "D", math.MaxFloat64},
	} {
		if err := g.AdicionarAresta(a.u, a.v, a.p); err != nil {
			t.Fatal(err)
		}
	}
	r, err := g.Dijkstra("A", "B")
	if err != nil || r.Custo != 2 {
		t.Fatalf("arestas paralelas: %+v, %v", r, err)
	}
	if _, err := g.Dijkstra("A", "D"); err == nil {
		t.Fatal("overflow não informado")
	}
}
