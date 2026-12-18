# ARA 1808 · EV Charging Trip Planner

[English](README.md) · **Português** · [Español](README.es.md)

![ARA 1808 EV Charging Trip Planner demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1808 logo" width="96" align="left">

**Planejamento de tomada em tomada: onde parar, quanto tempo carregar, quanto custa e com que carga você chega.**

<br clear="left">

![ARA 1808 page](assets/print.png)

## O que faz

- **Plano parada a parada** — simula a bateria trecho a trecho a partir da carga inicial, parando na sua reserva mínima e carregando até o alvo.
- **Tempo de recarga honesto** — usa 82% da potência nominal do carregador para considerar a redução no fim da carga, não o pico do folheto.
- **Totais de custo e tempo** — custo da recarga no caminho, energia total, tempo dirigindo mais carregando e percentual de carga na chegada.
- **Página de tomadas trilíngue** — interface completa em inglês, português e espanhol, com a escolha salva nesta máquina.

## Demo

Demo determinística offline (dados fictícios fixos). Rode com:

```sh
./bin/ara1808 demo
```

```text
ARA 1808 EV Charging Trip Planner — demo (640 km, 62 kWh)
start 90% -> 2 charging stops -> arrival 49.4%
stop at km 283: charge 10% -> 80% in 26 min (43.4 kWh)
stop at km 531: charge 10% -> 80% in 26 min (43.4 kWh)
energy 112.0 kWh, charging cost $39.06, total time 7.6 h
```

Gráfico gerado pela própria ferramenta (comando `grafico`, determinístico byte a byte):

![ARA 1808 chart](assets/grafico.svg)

## Como rodar

Zero dependências — só a biblioteca padrão de Go. A página serve apenas em `127.0.0.1:18080`:

```sh
./bin/ara1808 serve   # http://127.0.0.1:18080
```

CLI: `demo`, `plan exemplo/ev-trip.json`, `grafico [caminho]`, `serve`, `--version`. A `demo` aceita `--lang en|pt|es` no cabeçalho.

## API

`GET /api/health` → JSON de saúde · `GET /api/demo` → resultado da demo · `POST /api/plan` com corpo JSON como `exemplo/ev-trip.json` → JSON de resultado.

## Testes

```sh
make check
```

Os testes cobrem a matemática do domínio, a API HTTP e os três idiomas (mesmo conjunto de chaves i18n em EN/PT/ES, seletor de idioma, três READMEs linkados).

## Privacidade

Tudo roda na sua máquina. Sem conta, sem telemetria, sem rede externa, sem CDN. A única preferência salva é o idioma, no localStorage do navegador.

## Limites honestos

Limites honestos: este planejador supõe carregadores exatamente onde a conta quer, livres e funcionando — não tem mapa de carregadores, nem disponibilidade ao vivo, nem modelo de tempo ou relevo. Confirme estações reais e mantenha reserva antes de uma viagem longa.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
