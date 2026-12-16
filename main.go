package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 992 — Futurologia (observatório com luneta e cartas de cenários)
Sinais fracos fictícios e rotulados viram quatro cenários 2×2
(tecnologia × abertura da sociedade), com incerteza explícita e uma
lista do que observar. Brinquedo de pensar futuros — não é previsão,
sem dados reais, sem rede, nada sai da máquina.

Uso:
  ./bin/ara992 demo                  10 sinais fictícios da demonstração
  ./bin/ara992 analisar arquivo.json cenários a partir dos seus sinais (JSON)
  ./bin/ara992 grafico [arquivo]     carta 2×2 SVG da demo (padrão: stdout)
  ./bin/ara992 serve [--porta N]     observatório web em 127.0.0.1:9920
  ./bin/ara992 --version             versão
  ./bin/ara992 --help                esta ajuda

Formato dos sinais (veja exemplo/sinais.json):
  {"sinais":[{"nome":"...","tema":"...","forca":3,"incerteza":0.5,
              "horizonte_anos":10,"eixo_x":0.5,"eixo_y":-0.5,
              "indicador":"o que observar"}]}
  eixo_x: -1 tecnologia lenta .. +1 acelerada
  eixo_y: -1 sociedade fechada .. +1 aberta
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Println("ara992", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "analisar":
		if len(args) < 2 {
			return fmt.Errorf("uso: analisar arquivo.json")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var entrada Entrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", args[1], err)
		}
		resultado, err := Analisar(entrada)
		if err != nil {
			return err
		}
		imprimirResultado(resultado)
		return nil
	case "grafico":
		svg := GraficoSVG()
		if len(args) >= 2 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
}
