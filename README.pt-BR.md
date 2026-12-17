<p align="center"><img src="assets/demo.gif" alt="ARA 1272 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1272 logo" width="120"></p>

# ARA 1272 — Painel de Recrutamento

**Vagas, taxa de preenchimento e tempo de contratação versus meta — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1272/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1272 visualiza números e metas de recrutamento a partir das vagas que você fornece: título, departamento, vagas abertas (openings), preenchidas, meta de tempo de contratação em dias, média atual em dias e candidatos no funil. Ele calcula a taxa geral de preenchimento e o progresso da meta, o tempo médio de contratação ponderado pelas vagas versus a meta, as vagas atrasadas e críticas (ainda abertas e mais lentas que a meta; crítica acima de 1,5× a meta), candidatos por vaga aberta e o preenchimento por departamento.

- Anel de taxa de preenchimento com KPIs de preenchidas/abertas, barra de tempo de contratação contra a marca da meta, barras por departamento e vagas por urgência
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1272](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara1272 demo
./bin/ara1272 panel exemplo/roles.json
./bin/ara1272 grafico assets/grafico.svg
./bin/ara1272 serve   # http://127.0.0.1:12720
make check
```

Adicione `--lang pt` ou `--lang es` ao `demo`/`panel` para o título do painel em português ou espanhol.

## Demo determinística

```text
ARA 1272 — Recruitment Panel (demo, 2026-12-17)
- Data Analyst           Data         1/4 filled ( 25.0%)  avg   58d vs target   40d (+18d)  late     96 candidates
- Engineering Manager    Engineering  0/2 filled (  0.0%)  avg   67d vs target   50d (+17d)  late     45 candidates
- Backend Engineer       Engineering  4/6 filled ( 66.7%)  avg   41d vs target   35d (+6d)  late     128 candidates
- Support Specialist     Support      7/10 filled ( 70.0%)  avg   19d vs target   21d (-2d)  ontrack  340 candidates
- Sales Representative   Sales        5/8 filled ( 62.5%)  avg   24d vs target   28d (-4d)  ontrack  210 candidates
- Product Designer       Design       3/3 filled (100.0%)  avg   26d vs target   30d (-4d)  complete 74 candidates
openings 33 · filled 20 · open 13 · fill rate 60.61% · avg time to hire 32.48d vs target 30.12d (+2.36d) · 3 late roles · 893 candidates (68.69 per open role)
```

## Exemplo de entrada

Veja [`exemplo/roles.json`](exemplo/roles.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline:

```json
{"roles": [{"title": "Backend Engineer", "department": "Engineering", "openings": 6, "filled": 4, "target_days": 35, "avg_days": 41, "candidates": 128}]}
```

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1272","porta":12720}` |
| GET | `/api/demo` | painel da demo determinística |
| POST | `/api/panel` | monta o painel a partir de `{"roles":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

Os testes cobrem a matemática do painel, erros de validação, determinismo do gráfico, a API e a página e os READMEs trilíngues (mesmo conjunto de chaves i18n em EN/PT/ES, os três READMEs presentes e linkados entre si).

## Privacidade

Roda só em `127.0.0.1:12720`, offline, sem telemetria, sem CDN e sem nuvem. Seus números de contratação nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É um painel local dos números que você fornece. **Não** substitui um sistema de recrutamento (ATS) nem um profissional de RH, não tria candidatos e não toma decisões de contratação. Médias e metas são tão boas quanto os dados que você alimenta.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
