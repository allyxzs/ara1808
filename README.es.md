# ARA 1808 · EV Charging Trip Planner

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![ARA 1808 EV Charging Trip Planner demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1808 logo" width="96" align="left">

**Planificación de enchufe a enchufe: dónde parar, cuánto cargar, cuánto cuesta y con qué carga llegas.**

<br clear="left">

![ARA 1808 page](assets/print.png)

## Qué hace

- **Plan parada a parada** — simula la batería tramo a tramo desde tu carga inicial, parando en tu reserva mínima y cargando hasta el objetivo.
- **Tiempo de carga honesto** — usa el 82% de la potencia nominal del cargador para tener en cuenta la reducción al final, no el pico del folleto.
- **Totales de coste y tiempo** — coste de la carga en ruta, energía total, tiempo conduciendo más cargando y porcentaje de carga al llegar.
- **Página de enchufes trilingüe** — interfaz completa en inglés, portugués y español, con la elección guardada en esta máquina.

## Demo

Demo determinista sin conexión (datos ficticios fijos). Ejecútala con:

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

Gráfico generado por la propia herramienta (comando `grafico`, determinista byte a byte):

![ARA 1808 chart](assets/grafico.svg)

## Cómo ejecutarlo

Cero dependencias — solo la biblioteca estándar de Go. La página sirve únicamente en `127.0.0.1:18080`:

```sh
./bin/ara1808 serve   # http://127.0.0.1:18080
```

CLI: `demo`, `plan exemplo/ev-trip.json`, `grafico [ruta]`, `serve`, `--version`. La `demo` acepta `--lang en|pt|es` en el encabezado.

## API

`GET /api/health` → JSON de salud · `GET /api/demo` → resultado de la demo · `POST /api/plan` con cuerpo JSON como `exemplo/ev-trip.json` → JSON de resultado.

## Pruebas

```sh
make check
```

Las pruebas cubren las matemáticas del dominio, la API HTTP y los tres idiomas (mismo conjunto de claves i18n en EN/PT/ES, selector de idioma, tres README enlazados).

## Privacidad

Todo se ejecuta en tu máquina. Sin cuenta, sin telemetría, sin red externa, sin CDN. La única preferencia guardada es el idioma, en el localStorage del navegador.

## Límites honestos

Límites honestos: este planificador supone cargadores exactamente donde quiere el cálculo, libres y funcionando — no tiene mapa de cargadores, ni disponibilidad en vivo, ni modelo de tiempo o terreno. Confirma estaciones reales y mantén reserva antes de un viaje largo.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
