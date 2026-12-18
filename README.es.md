<p align="center"><img src="assets/demo.gif" alt="ARA 1724 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1724 logo" width="120"></p>

# ARA 1724 — Laboratorio de Saque de Tenis

**Apunta pequeño: abierto, cuerpo o T — y conoce tus números.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1724/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1724 analiza una sesión de saques registrada: porcentajes de primer y segundo saque, velocidad media y máxima dentro, acierto y puntos ganados por objetivo (abierto/cuerpo/T) y por lado (ventaja/iguales), mezcla de efectos y recomendación para el próximo bloque — más kick en el segundo, más saque al cuerpo o proteger el lado débil.

- Héroe objetivos-del-cuadro con control explorador y barras de acierto por objetivo
- Análisis de primer/segundo saque, velocidad, colocación y efecto, comprobable
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión

## Interfaz

![ARA 1724](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go, standard library only)

```bash
./bin/ara1724 demo
./bin/ara1724 analyze exemplo/saques.json
./bin/ara1724 grafico assets/grafico.svg
./bin/ara1724 serve   # http://127.0.0.1:17240
make check
```

## Demo determinista

```text
ARA 1724 — Tennis Serve Lab (demo, 2026-12-18)
12 serves · first in 70% · second in 100% · points won 50%
avg speed in 170 km/h · fastest in 191 km/h
wide 2/4 in · body 3/4 in · T 4/4 in
deuce in 83% · ad in 67% · spin flat:5 kick:3 slice:4
next block: balanced
```

## Ejemplo de entrada

[`exemplo/saques.json`](exemplo/saques.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1724","porta":17240}` |
| GET | `/api/demo` | demo determinista |
| POST | `/api/analyze` | analiza tu JSON |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Corre solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Límites honestos: velocidad y colocación son lo que registraste (radar, app o estimación honesta); el laboratorio no ve tu lanzamiento, hombro ni técnica. El dolor de hombro es señal de parar, no variable de entrenamiento; busca un entrenador o profesional sanitario cualificado.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
