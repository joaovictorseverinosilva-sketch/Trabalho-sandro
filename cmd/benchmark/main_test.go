package main

import (
	"slices"
	"strconv"
	"testing"
)

func TestRotasDosCenarios(t *testing.T) {
	for _, n := range []int{1000, 10000, 50000} {
		fim := strconv.Itoa(n - 1)
		uniforme, _ := montar("uniforme", n)
		b, errB := uniforme.BFS("0", fim)
		d, errD := uniforme.Dijkstra("0", fim)
		if errB != nil || errD != nil || !b.Encontrado || !d.Encontrado ||
			!slices.Equal(b.Caminho, d.Caminho) || b.Custo != d.Custo {
			t.Fatalf("rotas diferentes no grafo uniforme de %d vértices", n)
		}
		variado, _ := montar("variado", n)
		b, errB = variado.BFS("0", fim)
		d, errD = variado.Dijkstra("0", fim)
		if errB != nil || errD != nil || !b.Encontrado || !d.Encontrado ||
			b.Saltos >= d.Saltos || d.PesoTotal >= b.PesoTotal {
			t.Fatalf("comparação ponderada inesperada com %d vértices", n)
		}
	}
}
