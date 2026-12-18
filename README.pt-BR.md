# ara1940 · Farmers Market Trip Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Uma lista de feira banca a banca que cabe na estação, na sacola e no orçamento.**

## O que faz

Planeja a cesta da feira a partir de um catálogo fixo de bancas: filtra pela estação, ajusta quantidades a pessoas e refeições, respeita a capacidade da sacola e o orçamento e ordena as bancas numa rota a pé.

## Demo (determinística, offline)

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

![Captura de tela](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1940 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1940 serve        # http://127.0.0.1:19400
./bin/ara1940 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês por padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1940","porta":19400}` |
| `GET /api/demo` | resultado determinístico da demo |
| `POST /api/market` | cálculo principal, corpo JSON como `exemplo/market.json` |

Todos os endpoints são JSON local; nada sai da sua máquina.

## Testes

```bash
make check
```

Os testes cobrem os cálculos centrais, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local-first: escuta só em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

Catálogo, preços e estações são dados fixos de demonstração, não preços reais de feira; a disponibilidade varia por região e semana. Lave os produtos e mantenha ovos e queijo frescos no caminho de casa.

## Licença

MIT — veja [LICENSE](LICENSE). Parte da família ARA (allyxzs).
