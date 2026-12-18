# ara1940 · Farmers Market Trip Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Una lista de mercado puesto a puesto que cabe en la estación, la bolsa y el presupuesto.**

## Qué hace

Planifica la cesta del mercado desde un catálogo fijo de puestos: filtra por estación, ajusta cantidades a personas y comidas, respeta la capacidad de la bolsa y el presupuesto y ordena los puestos en una ruta a pie.

## Demo (determinista, sin conexión)

```bash
./bin/ara1940 demo
./bin/ara1940 market exemplo/market.json
```

```json
{
  "season": "summer",
  "total_cost": 107,
  "budget_left": 13,
  "total_kg": 7.8,
  "items_count": 11,
  "stalls_visited": 4,
  "cost_per_meal": 26.75,
  "route": "produce -\u003e bakery -\u003e dairy \u0026 eggs -\u003e pantry",
  "basket": "leafy greens, eggs (dozen), tomatoes, sourdough loaf, carrots, dry beans, herbs bunch, corn, farm cheese, honey jar, jam jar",
  "warnings": [
    "bring_cooler",
    "seasonal_gaps"
  ]
}
```

![Captura de pantalla](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1940 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1940 serve        # http://127.0.0.1:19400
./bin/ara1940 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1940","porta":19400}` |
| `GET /api/demo` | resultado determinista de la demo |
| `POST /api/market` | cálculo principal, cuerpo JSON como `exemplo/market.json` |

Todos los endpoints son JSON local; nada sale de tu máquina.

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos centrales, validación, determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Local-first: escucha solo en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

Catálogo, precios y estaciones son datos fijos de demostración, no precios reales; la disponibilidad varía por región y semana. Lava los productos y mantén huevos y queso frescos de camino a casa.

## Licencia

MIT — ver [LICENSE](LICENSE). Parte de la familia ARA (allyxzs).
