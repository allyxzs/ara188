# ARA 188 · Clima & Tempo

![Demonstração do ARA 188](assets/demo.gif)

<p align="center"><img src="assets/logo.svg" width="96" alt="Logo do ARA 188"></p>

> **A estação meteorológica da sua mesa: leia a semana, entenda o céu.**

**Previsão, estações e fenômenos explicados** sem depender de serviço nenhum: você informa os dias (mínima, máxima, chuva, vento, umidade) e o ARA 188 resume o período, aponta alertas, estima a tendência e explica fenômenos como frente fria, El Niño e inversão térmica em português claro.

Local e privado por desenho: roda só na sua máquina, em `127.0.0.1:1880`, sem rede externa, sem CDN, sem telemetria e sem dependências além da biblioteca padrão. Nenhum dado sai do seu computador.

## O que ele faz

- Resumo do período: média, extremos, amplitude térmica, chuva total e dias com chuva.
- Tendência por regressão linear da temperatura média + estimativa simples do próximo dia.
- Alertas didáticos: calor forte, frio/geada, chuva muito forte, vento forte e umidade baixa.
- Glossário de fenômenos (`fenomeno "frente fria"`) e estações do hemisfério sul (`estacao 7` → inverno).
- Sensação térmica estimada a partir de temperatura e umidade.
- Interface de estação meteorológica escura premium, acento azul-céu, termômetro-herói e números grandes.

## Demonstração (saída real, determinística e offline)

A demo usa dados fictícios fixos e data de referência fixa (2026-12-16), então a saída é sempre a mesma:

```text
Demonstração determinística (dados fictícios, referência 2026-12-16)
ARA 188 · Clima & Tempo — Vale do Sol (fictícia) (7 dias, verão no hemisfério sul)
Temperatura média 25.1 °C · mínima do período 17.0 °C · máxima 34.0 °C · amplitude média 9.6 °C
Chuva total 56.0 mm em 4 dia(s) · vento máximo 38 km/h · umidade média 66%
Tendência -0.9 °C/dia (tendência de resfriamento no período (cara de frente fria passando)) · estimativa simples p/ próximo dia: média de 22.1 °C
Alertas:
  - 2026-12-14: chuva muito forte — atenção a alagamentos (32.0 mm)
Fenômeno do período — frente fria: Massa de ar frio que avança e empurra o ar quente: costuma trazer chuva na passagem e queda de temperatura depois.
Sensação térmica a 33 °C com 70% de umidade ≈ 40.4 °C (estimativa didática).
```

## A interface

![Print da interface do ARA 188](assets/print.png)

## Gráfico

Gerado pelo próprio código (comando `grafico`), byte a byte determinístico — o `make check` confere com `diff`:

![Gráfico do ARA 188](assets/grafico.svg)

## Como rodar

```sh
./bin/ara188 demo
./bin/ara188 analisar exemplo/clima.json
./bin/ara188 fenomeno "frente fria"
./bin/ara188 serve
```

Depois abra <http://127.0.0.1:1880> no navegador. Para parar, `Ctrl+C`.

## API JSON (só localhost)

- `GET /api/health` → `{"ok":true,"agente":"ara188","porta":1880}`
- `GET /api/demo` → entrada fictícia + resumo
- `POST /api/analisar` → corpo como `exemplo/clima.json`, devolve o resumo
- `GET /api/fenomeno?nome=frente%20fria` → explicação do glossário

## Testes

```sh
make check
```

Testes Go cobrem estações, sensação térmica, classificação de chuva, glossário, análise da demo, erros de validação, determinismo da demo/gráfico e o servidor (health, página, demo, POST válido e inválido).

## Privacidade

- Servidor preso a `127.0.0.1:1880` — não escuta na rede local nem na internet.
- Zero dependências externas, zero chamadas de rede, zero telemetria.
- Os dados que você digita ficam na memória do processo e somem ao fechar.

> **Ressalva honesta:** isto é uma ferramenta de aprendizado. A "estimativa do próximo dia" é uma extrapolação simples da tendência dos dados que você digitou — não é previsão meteorológica oficial. Para decisões reais (viagem, agricultura, segurança), consulte o INMET e a Defesa Civil.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
