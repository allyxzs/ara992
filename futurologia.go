package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ARA 992 — Futurologia (observatório com luneta e cartas de cenários).
// Sinais fracos FICTÍCIOS e rotulados viram quatro cenários 2×2
// (tecnologia × abertura da sociedade). É um brinquedo de pensar
// futuros com a incerteza à mostra — não é previsão, não usa dados
// reais nem rede.

const avisoSimulacao = "⚠ Simulação rotulada: sinais fracos fictícios e cenários de brinquedo. " +
	"Não é previsão, não usa dados reais nem rede. Roda só nesta máquina."

const dataReferencia = "2026-12-16"

// Sinal é um sinal fraco fictício: algo pequeno hoje que, se crescer,
// empurra o futuro para um lado dos dois eixos.
type Sinal struct {
	Nome          string  `json:"nome"`
	Tema          string  `json:"tema"`
	Forca         float64 `json:"forca"`          // 1..5, intensidade observada (inventada)
	Incerteza     float64 `json:"incerteza"`      // 0..1
	HorizonteAnos int     `json:"horizonte_anos"` // em quantos anos pesaria
	EixoX         float64 `json:"eixo_x"`         // -1 tecnologia lenta .. +1 acelerada
	EixoY         float64 `json:"eixo_y"`         // -1 sociedade fechada .. +1 aberta
	Indicador     string  `json:"indicador"`      // o que observar para confirmar
}

type Entrada struct {
	Sinais []Sinal `json:"sinais"`
}

type Cenario struct {
	Nome         string  `json:"nome"`
	Descricao    string  `json:"descricao"`
	EixoX        int     `json:"eixo_x"`
	EixoY        int     `json:"eixo_y"`
	Pontos       float64 `json:"pontos"`
	Participacao float64 `json:"participacao_pct"`
}

type SinalPontuado struct {
	Sinal
	Peso       float64 `json:"peso"`       // força descontada pela incerteza
	Vigilancia float64 `json:"vigilancia"` // força × incerteza: vale observar
	Quadrante  string  `json:"quadrante"`
}

type Resultado struct {
	Aviso          string          `json:"aviso"`
	DataReferencia string          `json:"data_referencia"`
	TotalSinais    int             `json:"total_sinais"`
	Cenarios       []Cenario       `json:"cenarios"`
	Dominante      string          `json:"cenario_dominante"`
	IncertezaMedia float64         `json:"incerteza_media_ponderada"`
	Horizontes     map[string]int  `json:"horizontes"`
	Observar       []SinalPontuado `json:"o_que_observar"`
	Sinais         []SinalPontuado `json:"sinais"`
}

var quadrantes = []struct {
	nome, descricao string
	x, y            int
}{
	{"Praça Aberta Acelerada", "tecnologia rápida e sociedade aberta: muita gente criando, regras correndo atrás", 1, 1},
	{"Fortaleza Veloz", "tecnologia rápida e sociedade fechada: poder concentrado com ferramentas poderosas", 1, -1},
	{"Quintal Calmo", "tecnologia lenta e sociedade aberta: convívio e reparo valem mais que novidade", -1, 1},
	{"Muralha Lenta", "tecnologia lenta e sociedade fechada: escassez administrada a portões fechados", -1, -1},
}

func nomeQuadrante(x, y float64) string {
	for _, q := range quadrantes {
		if (x >= 0) == (q.x > 0) && (y >= 0) == (q.y > 0) {
			return q.nome
		}
	}
	return quadrantes[0].nome
}

func validar(entrada Entrada) error {
	if len(entrada.Sinais) == 0 {
		return fmt.Errorf("nenhum sinal: informe ao menos um sinal fraco")
	}
	if len(entrada.Sinais) > 100 {
		return fmt.Errorf("sinais demais para o brinquedo (máx. 100)")
	}
	vistos := map[string]bool{}
	for _, s := range entrada.Sinais {
		nome := strings.TrimSpace(s.Nome)
		if nome == "" {
			return fmt.Errorf("sinal sem nome")
		}
		if vistos[strings.ToLower(nome)] {
			return fmt.Errorf("sinal duplicado: %q", s.Nome)
		}
		vistos[strings.ToLower(nome)] = true
		if s.Forca < 1 || s.Forca > 5 {
			return fmt.Errorf("força fora de 1..5 no sinal %q: %v", s.Nome, s.Forca)
		}
		if s.Incerteza < 0 || s.Incerteza > 1 {
			return fmt.Errorf("incerteza fora de 0..1 no sinal %q: %v", s.Nome, s.Incerteza)
		}
		if s.EixoX < -1 || s.EixoX > 1 || s.EixoY < -1 || s.EixoY > 1 {
			return fmt.Errorf("eixos fora de -1..1 no sinal %q", s.Nome)
		}
		if s.HorizonteAnos < 1 || s.HorizonteAnos > 100 {
			return fmt.Errorf("horizonte fora de 1..100 anos no sinal %q", s.Nome)
		}
	}
	return nil
}

// Analisar pontua os quatro cenários: cada sinal vota nos quadrantes
// conforme o alinhamento com os eixos, com peso = força × (1 −
// incerteza/2). A participação é a fatia dos pontos — dentro do
// brinquedo, não uma probabilidade do mundo real.
func Analisar(entrada Entrada) (Resultado, error) {
	if err := validar(entrada); err != nil {
		return Resultado{}, err
	}
	pontos := make([]float64, len(quadrantes))
	pontuados := make([]SinalPontuado, 0, len(entrada.Sinais))
	horizontes := map[string]int{"curto_ate_5_anos": 0, "medio_6_a_15_anos": 0, "longo_mais_de_15_anos": 0}
	var somaPeso, somaIncerteza float64
	for _, s := range entrada.Sinais {
		peso := s.Forca * (1 - s.Incerteza/2)
		for i, q := range quadrantes {
			alinhamentoX := (1 + float64(q.x)*s.EixoX) / 2
			alinhamentoY := (1 + float64(q.y)*s.EixoY) / 2
			pontos[i] += peso * alinhamentoX * alinhamentoY
		}
		somaPeso += peso
		somaIncerteza += peso * s.Incerteza
		switch {
		case s.HorizonteAnos <= 5:
			horizontes["curto_ate_5_anos"]++
		case s.HorizonteAnos <= 15:
			horizontes["medio_6_a_15_anos"]++
		default:
			horizontes["longo_mais_de_15_anos"]++
		}
		pontuados = append(pontuados, SinalPontuado{
			Sinal: s, Peso: arredondar(peso, 4),
			Vigilancia: arredondar(s.Forca*s.Incerteza, 4),
			Quadrante:  nomeQuadrante(s.EixoX, s.EixoY),
		})
	}
	total := 0.0
	for _, p := range pontos {
		total += p
	}
	cenarios := make([]Cenario, len(quadrantes))
	for i, q := range quadrantes {
		participacao := 0.0
		if total > 0 {
			participacao = 100 * pontos[i] / total
		}
		cenarios[i] = Cenario{
			Nome: q.nome, Descricao: q.descricao, EixoX: q.x, EixoY: q.y,
			Pontos: arredondar(pontos[i], 4), Participacao: arredondar(participacao, 2),
		}
	}
	sort.Slice(cenarios, func(i, j int) bool {
		if cenarios[i].Pontos != cenarios[j].Pontos {
			return cenarios[i].Pontos > cenarios[j].Pontos
		}
		return cenarios[i].Nome < cenarios[j].Nome
	})
	observar := append([]SinalPontuado(nil), pontuados...)
	sort.Slice(observar, func(i, j int) bool {
		if observar[i].Vigilancia != observar[j].Vigilancia {
			return observar[i].Vigilancia > observar[j].Vigilancia
		}
		return observar[i].Nome < observar[j].Nome
	})
	if len(observar) > 5 {
		observar = observar[:5]
	}
	incertezaMedia := 0.0
	if somaPeso > 0 {
		incertezaMedia = somaIncerteza / somaPeso
	}
	return Resultado{
		Aviso: avisoSimulacao, DataReferencia: dataReferencia,
		TotalSinais: len(entrada.Sinais), Cenarios: cenarios,
		Dominante:      cenarios[0].Nome,
		IncertezaMedia: arredondar(incertezaMedia, 4),
		Horizontes:     horizontes, Observar: observar, Sinais: pontuados,
	}, nil
}

func arredondar(v float64, casas int) float64 {
	fator := math.Pow(10, float64(casas))
	return math.Round(v*fator) / fator
}

func fmtNum(v float64, casas int) string {
	return strings.Replace(fmt.Sprintf("%.*f", casas, v), ".", ",", 1)
}

func imprimirResultado(r Resultado) {
	fmt.Println("ARA 992 — Futurologia (observatório com luneta e cartas de cenários)")
	fmt.Println(avisoSimulacao)
	fmt.Printf("\ndata de referência: %s · %d sinais fracos fictícios · incerteza média ponderada: %s\n",
		r.DataReferencia, r.TotalSinais, fmtNum(r.IncertezaMedia, 2))
	fmt.Printf("horizontes: curto (≤5 anos) %d · médio (6–15) %d · longo (>15) %d\n",
		r.Horizontes["curto_ate_5_anos"], r.Horizontes["medio_6_a_15_anos"],
		r.Horizontes["longo_mais_de_15_anos"])
	fmt.Println("\ncenários 2×2 (tecnologia × abertura), da maior para a menor fatia:")
	for i, c := range r.Cenarios {
		fmt.Printf("  %d. %s — %s%% dos pontos\n     %s\n",
			i+1, c.Nome, fmtNum(c.Participacao, 1), c.Descricao)
	}
	fmt.Printf("\ncenário dominante no brinquedo: %s\n", r.Dominante)
	fmt.Println("\no que observar (força × incerteza: sinal forte e duvidoso merece luneta):")
	for _, s := range r.Observar {
		fmt.Printf("  - %s [%s] vigilância %s · horizonte %d anos\n    indicador: %s\n",
			s.Nome, s.Quadrante, fmtNum(s.Vigilancia, 2), s.HorizonteAnos, s.Indicador)
	}
	fmt.Println("\nLeitura honesta: as fatias somam 100% porque são fatias dos pontos " +
		"dos sinais inventados — não são probabilidades. Troque os sinais e o futuro do brinquedo muda.")
}
