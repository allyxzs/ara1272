<p align="center"><img src="assets/demo.gif" alt="ARA 1272 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1272 logo" width="120"></p>

# ARA 1272 — Panel de Reclutamiento

**Vacantes, tasa de cobertura y tiempo de contratación frente a la meta, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1272/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1272 visualiza números y metas de reclutamiento a partir de las vacantes que aportas: título, departamento, vacantes (openings), cubiertas, meta de tiempo de contratación en días, media actual en días y candidatos en el proceso. Calcula la tasa general de cobertura y el progreso de la meta, el tiempo medio de contratación ponderado por vacantes frente a la meta, las vacantes atrasadas y críticas (aún abiertas y más lentas que la meta; crítica por encima de 1,5× la meta), candidatos por vacante abierta y la cobertura por departamento.

- Anillo de tasa de cobertura con KPI de cubiertas/abiertas, barra de tiempo de contratación contra la marca de la meta, barras por departamento y vacantes por urgencia
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1272](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1272 demo
./bin/ara1272 panel exemplo/roles.json
./bin/ara1272 grafico assets/grafico.svg
./bin/ara1272 serve   # http://127.0.0.1:12720
make check
```

Añade `--lang pt` o `--lang es` a `demo`/`panel` para el título del panel en portugués o español.

## Demo determinista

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

## Ejemplo de entrada

Mira [`exemplo/roles.json`](exemplo/roles.json): datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión:

```json
{"roles": [{"title": "Backend Engineer", "department": "Engineering", "openings": 6, "filled": 4, "target_days": 35, "avg_days": 41, "candidates": 128}]}
```

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1272","porta":12720}` |
| GET | `/api/demo` | panel de la demo determinista |
| POST | `/api/panel` | crea el panel desde `{"roles":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

Las pruebas cubren las matemáticas del panel, errores de validación, determinismo del gráfico, la API y la página y los README trilingües (mismo conjunto de claves i18n en EN/PT/ES, los tres README presentes y enlazados entre sí).

## Privacidad

Funciona solo en `127.0.0.1:12720`, sin conexión, sin telemetría, sin CDN y sin nube. Tus números de contratación nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es un panel local de los números que aportas. **No** sustituye a un sistema de seguimiento de candidatos (ATS) ni a un profesional de RR. HH., no filtra candidatos y no toma decisiones de contratación. Las medias y metas son tan buenas como los datos que introduces.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
