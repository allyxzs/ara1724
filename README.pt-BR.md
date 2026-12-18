<p align="center"><img src="assets/demo.gif" alt="ARA 1724 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1724 logo" width="120"></p>

# ARA 1724 — Laboratório de Saque de Tênis

**Mire pequeno: aberto, corpo ou T — e conheça seus números.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1724/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1724 analisa uma sessão de saques registrada: percentuais de primeiro e segundo saque, velocidade média e máxima dentro, acerto e pontos ganhos por alvo (aberto/corpo/T) e por lado (vantagem/iguais), mistura de efeitos e recomendação para o próximo bloco de treino — mais kick no segundo, mais saque no corpo ou proteger o lado fraco.

- Herói alvos-do-quadrado com controle explorador e barras de acerto por alvo
- Análise de primeiro/segundo saque, velocidade, colocação e efeito, testável
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística

## Interface

![ARA 1724](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go, standard library only)

```bash
./bin/ara1724 demo
./bin/ara1724 analyze exemplo/saques.json
./bin/ara1724 grafico assets/grafico.svg
./bin/ara1724 serve   # http://127.0.0.1:17240
make check
```

## Demo determinística

```text
ARA 1724 — Tennis Serve Lab (demo, 2026-12-18)
12 serves · first in 70% · second in 100% · points won 50%
avg speed in 170 km/h · fastest in 191 km/h
wide 2/4 in · body 3/4 in · T 4/4 in
deuce in 83% · ad in 67% · spin flat:5 kick:3 slice:4
next block: balanced
```

## Exemplo de entrada

[`exemplo/saques.json`](exemplo/saques.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1724","porta":17240}` |
| GET | `/api/demo` | demo determinística |
| POST | `/api/analyze` | analisa seu JSON |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Limites honestos: velocidade e colocação são o que você registrou (radar, app ou estimativa honesta) — o laboratório não vê seu lançamento, ombro nem técnica. Dor no ombro é sinal de parar, não variável de treino; procure técnico ou profissional de saúde qualificado.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
