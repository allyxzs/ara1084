<p align="center"><img src="assets/demo.gif" alt="ARA 1084 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1084 logo" width="120"></p>

# ARA 1084 — Laboratório de Prédios

**Deslize isolamento, sombreamento, ocupação e clima — projete energia e conforto estimados.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1084/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1084 é uma bancada de experimentos com prédios: um modelo transparente e simplificado projeta intensidade energética anual (kWh/m²·ano), conforto térmico, classe e CO₂ a partir de isolamento, sombreamento, densidade de ocupação e clima, e ordena os cenários.

- Sliders como herói: isolamento, sombreamento, ocupação e clima atualizam a projeção ao vivo
- Modelo de envelope com retornos decrescentes, idêntico na página, no CLI e na API
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1084](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1084 demo
./bin/ara1084 simulate exemplo/cenario.json
./bin/ara1084 grafico assets/grafico.svg
./bin/ara1084 serve   # http://127.0.0.1:10840
make check
```

## Demo determinística

```text
ARA 1084 — Building Lab (demo, 2026-12-17)
- Shading + insulation           64.54 kWh/m2/yr  grade A  comfort 82.4%  total 154907 kWh/yr  CO2 13942 kg/yr
- Dense office, mild climate     68.92 kWh/m2/yr  grade A  comfort 73.4%  total 82710 kWh/yr  CO2 7444 kg/yr
- Insulation retrofit            78.03 kWh/m2/yr  grade B  comfort 69.2%  total 187276 kWh/yr  CO2 16855 kg/yr
- Baseline 1990s                105.32 kWh/m2/yr  grade C  comfort 44.0%  total 252772 kWh/yr  CO2 22749 kg/yr
best Shading + insulation · saving vs worst 38.7%
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1084","porta":10840}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/simulate` | `{"scenarios":[...]}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Modelo transparente e simplificado para comparar opções, **não** uma auditoria energética. Não substitui engenheiros habilitados, certificação energética nem normas oficiais.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
