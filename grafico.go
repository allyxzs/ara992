package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha a carta de cenários 2×2 da demo: quadrantes com a
// fatia de pontos e cada sinal fraco como estrela na posição dos eixos.
// Determinístico byte a byte.
func GraficoSVG() string {
	resultado, err := Analisar(entradaDemo())
	if err != nil {
		return "<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>\n"
	}
	porQuadrante := map[[2]int]Cenario{}
	for _, c := range resultado.Cenarios {
		porQuadrante[[2]int{c.EixoX, c.EixoY}] = c
	}
	const (
		x0, x1 = 90.0, 610.0
		y0, y1 = 110.0, 400.0
	)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	px := func(eixo float64) float64 { return cx + eixo*(x1-x0)/2 }
	py := func(eixo float64) float64 { return cy - eixo*(y1-y0)/2 }
	cores := map[[2]int]string{
		{1, 1}: "#dcebd8", {1, -1}: "#f0d9c8",
		{-1, 1}: "#e6e2c8", {-1, -1}: "#ddd6e4",
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#f4ecd9"/>` + "\n")
	b.WriteString(`<text x="32" y="42" font-family="Georgia,serif" font-size="24" fill="#33304d">ARA 992 · Futurologia — carta de cenários 2×2 da demo</text>` + "\n")
	b.WriteString(`<text x="32" y="68" font-family="Georgia,serif" font-size="14" font-style="italic" fill="#6d6890">sinais fracos fictícios: fatia dos pontos do brinquedo, não probabilidade</text>` + "\n")
	for _, q := range quadrantes {
		qx := cx
		if q.x < 0 {
			qx = x0
		}
		qy := cy
		if q.y > 0 {
			qy = y0
		}
		b.WriteString(fmt.Sprintf(
			`<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="%s" stroke="#8a84ad"/>`+"\n",
			qx, qy, (x1-x0)/2, (y1-y0)/2, cores[[2]int{q.x, q.y}]))
		c := porQuadrante[[2]int{q.x, q.y}]
		rotuloX := qx + 14
		if q.x > 0 {
			rotuloX = x1 - 14
		}
		ancora := "start"
		if q.x > 0 {
			ancora = "end"
		}
		rotuloY := qy + 24
		if q.y < 0 {
			rotuloY = qy + (y1-y0)/2 - 14
		}
		b.WriteString(fmt.Sprintf(
			`<text x="%.0f" y="%.0f" text-anchor="%s" font-family="Georgia,serif" font-size="15" fill="#33304d">%s · %s%%</text>`+"\n",
			rotuloX, rotuloY, ancora, escaparXML(q.nome), fmtNum(c.Participacao, 1)))
	}
	b.WriteString(fmt.Sprintf(
		`<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#33304d" stroke-width="2"/>`+"\n", cx, y0, cx, y1))
	b.WriteString(fmt.Sprintf(
		`<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#33304d" stroke-width="2"/>`+"\n", x0, cy, x1, cy))
	for i, s := range resultado.Sinais {
		b.WriteString(fmt.Sprintf(
			`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="#c98a2d" stroke="#7a5410" stroke-width="1.5"/>`+"\n",
			px(s.EixoX), py(s.EixoY), 3+s.Forca))
		b.WriteString(fmt.Sprintf(
			`<text x="%.1f" y="%.1f" font-family="monospace" font-size="11" fill="#33304d">%d</text>`+"\n",
			px(s.EixoX)+9, py(s.EixoY)+4, i+1))
	}
	// Legenda numerada à direita.
	b.WriteString(`<text x="632" y="126" font-family="monospace" font-size="12" fill="#6d6890">SINAIS (fictícios)</text>` + "\n")
	for i, s := range resultado.Sinais {
		nome := s.Nome
		if len([]rune(nome)) > 24 {
			nome = string([]rune(nome)[:23]) + "…"
		}
		b.WriteString(fmt.Sprintf(
			`<text x="632" y="%d" font-family="monospace" font-size="11.5" fill="#33304d">%d. %s</text>`+"\n",
			148+i*24, i+1, escaparXML(nome)))
	}
	b.WriteString(`<text x="90" y="428" font-family="Georgia,serif" font-size="13" fill="#6d6890">← tecnologia lenta · tecnologia acelerada → · ↑ sociedade aberta · sociedade fechada ↓</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}
