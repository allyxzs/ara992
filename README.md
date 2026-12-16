<p align="center">
  <img src="assets/demo.gif" width="820" alt="Observatório com cúpula e luneta: as quatro cartas de cenários surgem sobre a mesa com suas fatias de pontos">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Observatório com cúpula aberta e luneta apontada para as estrelas">
</p>

<h1 align="center">ARA 992 — Futurologia</h1>

<p align="center"><em>Tendências, sinais fracos e futuros de longo prazo — com a luneta à mostra.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Observatório sob céu estrelado ao lado das quatro cartas de cenários da demo">
</p>

O **Futurologia** transforma **sinais fracos** — coisinhas pequenas de
hoje que podem crescer — em **quatro cenários 2×2** cruzando dois
eixos: **tecnologia** (lenta ↔ acelerada) e **abertura da sociedade**
(fechada ↔ aberta). Cada sinal tem força, **incerteza explícita**,
horizonte em anos e um **indicador** do que observar para saber se ele
está se confirmando. O observatório devolve as cartas ordenadas, a
incerteza média e a lista do que merece luneta. Tudo **100% na sua
máquina**, em Go só com a biblioteca padrão.

> **Honestidade científica:** é uma **simulação rotulada**. Os sinais
> da demo são **fictícios**, as fatias dos cenários são fatias dos
> pontos inventados — **não são probabilidades** — e nada aqui é
> previsão. Não usa dados reais nem rede. O valor do brinquedo é
> organizar o pensamento: quais sinais empurram para onde, e o que
> observar para mudar de ideia.

É o agente **992** da família ARA (9xx — Inteligência & Pesquisa).

## A demonstração

`./bin/ara992 demo` usa 10 sinais fracos fictícios (data de
referência 2026-12-16; incerteza média ponderada 0,46):

| Cenário 2×2 | Fatia dos pontos |
|---|---|
| **Fortaleza Veloz** — tecnologia rápida, sociedade fechada | **36,9%** |
| Praça Aberta Acelerada — tecnologia rápida, sociedade aberta | 35,0% |
| Quintal Calmo — tecnologia lenta, sociedade aberta | 19,1% |
| Muralha Lenta — tecnologia lenta, sociedade fechada | 9,1% |

E o que mais merece observação (força × incerteza): *cidades testam
semana de 4 dias* (vigilância 2,10), *plataformas fecham as portas de
saída* (2,00) e *vigilância barata em cada esquina* (2,00) — sinal
forte e duvidoso é o que mais muda o futuro do brinquedo.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Carta de cenários 2×2 da demo com os dez sinais fracos como estrelas nos quadrantes">
</p>

## Como o brinquedo calcula

1. Cada sinal vota nos quatro quadrantes conforme o alinhamento com
   os eixos: `(1 ± eixo_x)/2 × (1 ± eixo_y)/2`.
2. O peso do voto é `força × (1 − incerteza/2)` — sinal duvidoso vota
   mais baixo, mas não some.
3. A fatia de cada cenário é sua parte dos pontos totais. Soma 100%
   porque é fatia, não porque o futuro esteja decidido.
4. "O que observar" ordena por `força × incerteza`: é onde uma
   confirmação (ou refutação) mais mexe nas cartas.

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```sh
./bin/ara992 demo                          # 10 sinais fictícios da demo
./bin/ara992 analisar exemplo/sinais.json  # cenários dos seus sinais (JSON)
./bin/ara992 grafico assets/grafico.svg    # carta 2×2 SVG da demo
./bin/ara992 serve                         # observatório web em http://127.0.0.1:9920
./bin/ara992 --version
```

Formato dos sinais (veja `exemplo/sinais.json`): `nome`, `tema`,
`forca` (1–5), `incerteza` (0–1), `horizonte_anos`, `eixo_x`
(−1 tecnologia lenta … +1 acelerada), `eixo_y` (−1 sociedade fechada
… +1 aberta) e `indicador` (o que observar).

## API local

Com `serve` no ar (só `127.0.0.1:9920`, sem rede externa):

| Rota | O que devolve |
|---|---|
| `GET /` | o observatório com luneta, cartas de cenários e o que observar |
| `GET /api/health` | `{"ok": true, "agente": "ara992", "nome": "Futurologia", "porta": 9920, "simulacao": true}` |
| `GET /api/demo` | a análise completa da demo em JSON |
| `POST /api/analisar` | corpo `{"sinais": [...]}` → cenários, incerteza média e o que observar |

## Testes

```sh
make test    # 10 testes: âncoras da demo, canto 100%, desconto por
             # incerteza, validação, gráfico determinístico, API
make check   # testes + gráfico byte a byte + demo + exemplo
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1`, não há rede
externa, CDN, contas nem telemetria. Seus sinais fracos ficam na sua
máquina.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
