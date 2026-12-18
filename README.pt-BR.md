<p align="center"><img src="assets/demo.gif" alt="ARA 2052 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2052 logo" width="120"></p>

# ARA 2052 — Laboratório de Manutenção Preditiva

**Leia a tendência de vibração antes que o rolamento leia você.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2052/actions/workflows/ci.yml/badge.svg)

## O que faz

Transforma nível de vibração, temperatura e tendência mensal de vibração em uma nota de urgência de manutenção por máquina, para inspecionar primeiro a tendência mais ruidosa.

- Dark premium dashboard with its own visual metaphor (wave), accent #38bdf8
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 2052](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara2052 demo
./bin/ara2052 assess exemplo/items.json
./bin/ara2052 grafico assets/grafico.svg
./bin/ara2052 serve   # http://127.0.0.1:20520
make check
```

## Demo determinística

```text
ARA 2052 — Laboratório de Manutenção Preditiva (demo, 2026-12-18)
- Gearbox G-3             93.0  high
- Compressor C-2          80.8  high
- Conveyor drive          65.1  moderate
- Cooling fan F-7         51.2  watch
- Pump P-11               46.9  watch
- Lathe spindle           37.7  watch
average 62.5 · top Gearbox G-3 · 6 items
```

## Exemplo de entrada

See [`exemplo/items.json`](exemplo/items.json) — Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Cada item tem nome e três campos numéricos: `vibration_mm_s` (Vibração mm/s), `temperature_c` (Temperatura °C), `trend_mm_s_month` (Tendência mm/s por mês).

## API local

| Method | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2052","porta":20520}` (verificação de saúde) |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/assess` | analisa itens e devolve o resumo classificado `{"items":[...]}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

A urgência aqui é uma nota ponderada transparente, não uma previsão de falha. Não substitui normas de análise de vibração, limites do fabricante ou um profissional de manutenção.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
