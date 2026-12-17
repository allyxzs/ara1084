<p align="center"><img src="assets/demo.gif" alt="ARA 1084 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1084 logo" width="120"></p>

# ARA 1084 — Laboratorio de Edificios

**Desliza aislamiento, sombreado, ocupación y clima — proyecta energía y confort estimados.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1084/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1084 es un banco de experimentos con edificios: un modelo transparente y simplificado proyecta intensidad energética anual (kWh/m²·año), confort térmico, clase y CO₂ a partir de aislamiento, sombreado, densidad de ocupación y clima, y ordena los escenarios.

- Controles deslizantes como héroe: aislamiento, sombreado, ocupación y clima actualizan la proyección en vivo
- Modelo de envolvente con rendimientos decrecientes, idéntico en página, CLI y API
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1084](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1084 demo
./bin/ara1084 simulate exemplo/cenario.json
./bin/ara1084 grafico assets/grafico.svg
./bin/ara1084 serve   # http://127.0.0.1:10840
make check
```

## Demo determinista

```text
ARA 1084 — Building Lab (demo, 2026-12-17)
- Shading + insulation           64.54 kWh/m2/yr  grade A  comfort 82.4%  total 154907 kWh/yr  CO2 13942 kg/yr
- Dense office, mild climate     68.92 kWh/m2/yr  grade A  comfort 73.4%  total 82710 kWh/yr  CO2 7444 kg/yr
- Insulation retrofit            78.03 kWh/m2/yr  grade B  comfort 69.2%  total 187276 kWh/yr  CO2 16855 kg/yr
- Baseline 1990s                105.32 kWh/m2/yr  grade C  comfort 44.0%  total 252772 kWh/yr  CO2 22749 kg/yr
best Shading + insulation · saving vs worst 38.7%
```

## Ejemplo de entrada

Consulta [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1084","porta":10840}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/simulate` | `{"scenarios":[...]}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Modelo transparente y simplificado para comparar opciones, **no** una auditoría energética. No sustituye a ingenieros habilitados, la certificación energética ni las normas oficiales.

## Licencia

MIT © 2026 allyxzs. Consulta [LICENSE](LICENSE).
