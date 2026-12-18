<p align="center"><img src="assets/demo.gif" alt="ARA 2052 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2052 logo" width="120"></p>

# ARA 2052 — Laboratorio de Mantenimiento Predictivo

**Lee la tendencia de vibración antes de que el rodamiento te lea a ti.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2052/actions/workflows/ci.yml/badge.svg)

## Qué hace

Convierte nivel de vibración, temperatura y tendencia mensual en una nota de urgencia de mantenimiento por máquina, para inspeccionar primero la tendencia más ruidosa.

- Dark premium dashboard with its own visual metaphor (wave), accent #38bdf8
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 2052](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara2052 demo
./bin/ara2052 assess exemplo/items.json
./bin/ara2052 grafico assets/grafico.svg
./bin/ara2052 serve   # http://127.0.0.1:20520
make check
```

## Demo determinística

```text
ARA 2052 — Laboratorio de Mantenimiento Predictivo (demo, 2026-12-18)
- Gearbox G-3             93.0  high
- Compressor C-2          80.8  high
- Conveyor drive          65.1  moderate
- Cooling fan F-7         51.2  watch
- Pump P-11               46.9  watch
- Lathe spindle           37.7  watch
average 62.5 · top Gearbox G-3 · 6 items
```

## Ejemplo de entrada

See [`exemplo/items.json`](exemplo/items.json) — Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Cada elemento tiene nombre y tres campos numéricos: `vibration_mm_s` (Vibración mm/s), `temperature_c` (Temperatura °C), `trend_mm_s_month` (Tendencia mm/s por mes).

## API local

| Method | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2052","porta":20520}` (comprobación de salud) |
| GET | `/api/demo` | resumen de la demo determinística |
| POST | `/api/assess` | analiza elementos y devuelve el resumen clasificado `{"items":[...]}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

La urgencia aquí es una nota ponderada transparente, no una predicción de falla. No sustituye normas de análisis de vibración, límites del fabricante ni a un profesional.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
