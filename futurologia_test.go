package main

import (
	"math"
	"strings"
	"testing"
)

func perto(a, b, tol float64) bool { return math.Abs(a-b) < tol }

func TestDemoAncoras(t *testing.T) {
	r, err := Analisar(entradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalSinais != 10 || len(r.Cenarios) != 4 {
		t.Fatalf("demo inesperada: %+v", r)
	}
	soma := 0.0
	for _, c := range r.Cenarios {
		soma += c.Participacao
	}
	if !perto(soma, 100, 0.05) {
		t.Fatalf("fatias deviam somar ~100, somam %v", soma)
	}
	if r.Dominante != "Fortaleza Veloz" {
		t.Fatalf("dominante inesperado: %s", r.Dominante)
	}
	if !perto(r.Cenarios[0].Participacao, 36.9, 0.15) {
		t.Fatalf("fatia da Fortaleza Veloz: %v", r.Cenarios[0].Participacao)
	}
	if r.Horizontes["curto_ate_5_anos"] != 2 || r.Horizontes["longo_mais_de_15_anos"] != 1 {
		t.Fatalf("horizontes inesperados: %v", r.Horizontes)
	}
	if len(r.Observar) != 5 || r.Observar[0].Nome != "Cidades testam semana de 4 dias" {
		t.Fatalf("o que observar inesperado: %+v", r.Observar)
	}
	if !strings.Contains(r.Aviso, "rotulada") || !strings.Contains(r.Aviso, "Não é previsão") {
		t.Fatalf("aviso sem rótulo: %s", r.Aviso)
	}
}

func TestSinalUnicoNoCanto(t *testing.T) {
	r, err := Analisar(Entrada{Sinais: []Sinal{
		{Nome: "canto", Forca: 5, Incerteza: 0, HorizonteAnos: 10, EixoX: 1, EixoY: 1, Indicador: "x"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Dominante != "Praça Aberta Acelerada" || !perto(r.Cenarios[0].Participacao, 100, 0.01) {
		t.Fatalf("canto devia dar 100%% à Praça: %+v", r.Cenarios)
	}
	if r.Sinais[0].Quadrante != "Praça Aberta Acelerada" {
		t.Fatalf("quadrante errado: %s", r.Sinais[0].Quadrante)
	}
}

func TestIncertezaDescontaPeso(t *testing.T) {
	base := Sinal{Nome: "a", Forca: 4, HorizonteAnos: 5, EixoX: 1, EixoY: 1}
	certo, _ := Analisar(Entrada{Sinais: []Sinal{base}})
	duvidoso := base
	duvidoso.Incerteza = 1
	incerto, _ := Analisar(Entrada{Sinais: []Sinal{duvidoso}})
	if !perto(certo.Sinais[0].Peso, 4, 1e-9) || !perto(incerto.Sinais[0].Peso, 2, 1e-9) {
		t.Fatalf("pesos: %v e %v", certo.Sinais[0].Peso, incerto.Sinais[0].Peso)
	}
	if incerto.Observar[0].Vigilancia != 4 {
		t.Fatalf("vigilância devia ser força×incerteza=4: %v", incerto.Observar[0].Vigilancia)
	}
}

func TestValidacao(t *testing.T) {
	casos := []Entrada{
		{},
		{Sinais: []Sinal{{Nome: "", Forca: 3, HorizonteAnos: 5}}},
		{Sinais: []Sinal{{Nome: "a", Forca: 6, HorizonteAnos: 5}}},
		{Sinais: []Sinal{{Nome: "a", Forca: 3, Incerteza: 1.5, HorizonteAnos: 5}}},
		{Sinais: []Sinal{{Nome: "a", Forca: 3, HorizonteAnos: 5, EixoX: 2}}},
		{Sinais: []Sinal{{Nome: "a", Forca: 3, HorizonteAnos: 0}}},
		{Sinais: []Sinal{
			{Nome: "a", Forca: 3, HorizonteAnos: 5},
			{Nome: "A", Forca: 3, HorizonteAnos: 5},
		}},
	}
	for i, caso := range casos {
		if _, err := Analisar(caso); err == nil {
			t.Fatalf("caso %d devia falhar", i)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	svg := GraficoSVG()
	if svg != GraficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	for _, trecho := range []string{"<svg", "Fortaleza Veloz", "36,9%", "não probabilidade"} {
		if !strings.Contains(svg, trecho) {
			t.Fatalf("gráfico sem %q", trecho)
		}
	}
}

func TestNomeQuadrante(t *testing.T) {
	casos := map[[2]float64]string{
		{0.5, 0.5}:   "Praça Aberta Acelerada",
		{0.5, -0.5}:  "Fortaleza Veloz",
		{-0.5, 0.5}:  "Quintal Calmo",
		{-0.5, -0.5}: "Muralha Lenta",
	}
	for eixos, esperado := range casos {
		if got := nomeQuadrante(eixos[0], eixos[1]); got != esperado {
			t.Fatalf("nomeQuadrante%v = %s, esperava %s", eixos, got, esperado)
		}
	}
}
