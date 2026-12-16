package main

// Sinais fracos fictícios da demo (data de referência fixa: 2026-12-16).
// Nenhum dado real: são invenções para exercitar o brinquedo 2×2.
func entradaDemo() Entrada {
	return Entrada{Sinais: []Sinal{
		{Nome: "Bibliotecas viram oficinas de bairro", Tema: "cultura", Forca: 3, Incerteza: 0.4, HorizonteAnos: 8, EixoX: 0.2, EixoY: 0.8, Indicador: "nº de bibliotecas com oficina aberta ao público"},
		{Nome: "Modelos pequenos rodam em qualquer bolso", Tema: "tecnologia", Forca: 4, Incerteza: 0.3, HorizonteAnos: 5, EixoX: 0.9, EixoY: 0.3, Indicador: "preço do aparelho que roda modelo local decente"},
		{Nome: "Plataformas fecham as portas de saída", Tema: "poder", Forca: 4, Incerteza: 0.5, HorizonteAnos: 4, EixoX: 0.6, EixoY: -0.9, Indicador: "exportar os próprios dados continua possível?"},
		{Nome: "Reparo vira profissão da moda", Tema: "trabalho", Forca: 2, Incerteza: 0.6, HorizonteAnos: 10, EixoX: -0.5, EixoY: 0.6, Indicador: "vagas para técnicos de reparo vs. vendas de aparelhos novos"},
		{Nome: "Cidades testam semana de 4 dias", Tema: "trabalho", Forca: 3, Incerteza: 0.7, HorizonteAnos: 12, EixoX: 0.1, EixoY: 0.7, Indicador: "pilotos que sobrevivem à troca de governo"},
		{Nome: "Vigilância barata em cada esquina", Tema: "poder", Forca: 5, Incerteza: 0.4, HorizonteAnos: 6, EixoX: 0.8, EixoY: -0.8, Indicador: "custo de uma câmera com reconhecimento por quarteirão"},
		{Nome: "Sementes locais ganham rede de troca", Tema: "comida", Forca: 2, Incerteza: 0.5, HorizonteAnos: 15, EixoX: -0.6, EixoY: 0.8, Indicador: "feiras de troca de sementes por ano na região"},
		{Nome: "Energia solar de telhado fica trivial", Tema: "energia", Forca: 4, Incerteza: 0.35, HorizonteAnos: 9, EixoX: 0.7, EixoY: 0.5, Indicador: "tempo de retorno de um kit de telhado"},
		{Nome: "Fronteiras digitais entre blocos", Tema: "poder", Forca: 3, Incerteza: 0.65, HorizonteAnos: 7, EixoX: 0.4, EixoY: -0.7, Indicador: "serviços que param de funcionar ao cruzar a fronteira"},
		{Nome: "Avós programando com os netos", Tema: "cultura", Forca: 2, Incerteza: 0.55, HorizonteAnos: 20, EixoX: 0.3, EixoY: 0.9, Indicador: "turmas intergeracionais de tecnologia no bairro"},
	}}
}

func rodarDemo() error {
	resultado, err := Analisar(entradaDemo())
	if err != nil {
		return err
	}
	imprimirResultado(resultado)
	return nil
}
