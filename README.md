# ARA 904 — Gêmeo Digital

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo do ARA 904: maquete de casa em corte">

> **Uma casa inteira numa maquete que acende.** Réplicas vivas de sistemas,
> casas e cidades — aqui, uma casa em corte com sensores simulados, regras,
> alarmes, histórico e anomalias, rodando 100% na sua máquina.

> ⚠️ **Réplica de brinquedo, dito com todas as letras:** os sensores são
> **simulados** por fórmulas determinísticas com semente fixa. Não há sensor
> real, dado ao vivo, previsão de verdade nem rede externa. O valor está no
> modelo — estado, regras e histórico verificáveis — não em fingir que a
> casa existe.

## O que ele faz

- **Estado vivo simulado** de 6 cômodos (Sala, Cozinha, Quarto, Banheiro,
  Escritório e Garagem), hora a hora: temperatura, umidade, luminosidade
  (lux), CO₂, ocupação, luz acesa e consumo em watts.
- **Curvas do dia honestas**: temperatura com pico às 15h, luz do dia entre
  6h e 18h conforme o tamanho da janela de cada cômodo, agenda de ocupação
  por cômodo e um ruído de "sensor" determinístico (mesma semente, mesmo
  valor, sempre).
- **Eventos plantados** na configuração de exemplo, rotulados como
  simulados: possível vazamento na garagem às 3h, sol da tarde na sala às
  15h, forno + cooktop às 19h, visitas na sala às 20h e luz esquecida no
  escritório às 23h.
- **Regras e alarmes**: calor ≥ 28 °C, frio ≤ 16 °C, umidade ≥ 70%
  (crítico ≥ 75%), CO₂ ≥ 1000 ppm, consumo ≥ 2000 W num cômodo e luz acesa
  sem ninguém.
- **Histórico e anomalias**: simulação de 1 a 720 horas com consumo total
  em kWh, pico, resumo por cômodo e anomalias estatísticas (leituras a
  ≥ 2 desvios-padrão da média do próprio cômodo).
- **Maquete web interativa**: casa em corte sobre prancheta de arquiteto;
  arraste o slider de hora e os cômodos acendem/apagam conforme a API
  local responde. Botão "passar o dia" anima as 24 horas.

## Exemplo real (saída conferida da demo)

```console
$ ./bin/ara904 demo
ARA 904 — Gêmeo Digital (demo)
Réplica de brinquedo: sensores simulados com semente fixa, sem dados reais.

Casa Maquete — Rua das Hortênsias, 904 (endereço fictício) — 24h simuladas (sensores de brinquedo, semente fixa)
consumo total: 17.82 kWh · pico: 2943 W às 19h · alarmes: 6 · anomalias: 9

cômodo      temp min/méd/máx °C   consumo kWh  horas ocup.  alarmes
Sala         21.7 /  23.9 /  30.1       3.36         7        2
Cozinha      22.0 /  24.0 /  25.9       7.46         3        1
Quarto       21.3 /  22.7 /  24.6       2.06         9        0
Banheiro     20.9 /  23.0 /  25.0       1.79         2        1
Escritório   21.3 /  23.2 /  25.6       2.69         7        1
Garagem      19.0 /  20.9 /  23.1       0.46         1        1
```

Os 6 alarmes do dia simulado:

```console
03h  Garagem     umidade          [critico] 79.9% (limite 75%) — possível vazamento
07h  Banheiro    umidade          [alerta] 70.0% (limite 70%)
15h  Sala        calor            [alerta] 30.1 °C (limite 28 °C) — ventilar/fechar cortina
19h  Cozinha     consumo          [alerta] 2469 W (limite 2000 W) no cômodo
20h  Sala        co2              [alerta] 1323 ppm (limite 1000 ppm) — ventilar
23h  Escritório  luz-sem-ninguem  [alerta] luz acesa sem ocupação — desperdício
```

E a maquete às 19h, hora do pico (2.943 W na casa):

![print da maquete às 19h](assets/print.png)

```
  Sala        ocupado  luz acesa     25.1 °C  umid 55.7%   350 lux  CO2  948 ppm    365 W
  Cozinha     ocupado  luz acesa     25.4 °C  umid 60.6%   350 lux  CO2  788 ppm   2469 W
  Quarto      vazio    luz apagada   23.7 °C  umid 51.3%     0 lux  CO2  409 ppm     31 W
  Banheiro    vazio    luz apagada   23.8 °C  umid 60.4%     0 lux  CO2  417 ppm     25 W
  Escritório  vazio    luz apagada   23.7 °C  umid 49.7%     0 lux  CO2  424 ppm     37 W
  Garagem     vazio    luz apagada   21.9 °C  umid 55.4%     0 lux  CO2  411 ppm     16 W
```

## Gráfico do dia

Gerado pelo próprio código (`./bin/ara904 grafico`), byte a byte
reproduzível: consumo médio por hora (barras) e temperatura média dos
cômodos (linha). Repare no pico das 19h e no banho das 7h (2.580 W).

![gráfico de consumo e temperatura por hora](assets/grafico.svg)

## Como rodar (CLI)

Requer Go 1.22+ (só biblioteca padrão). O lançador compila na primeira
chamada:

```bash
./bin/ara904 demo                      # 24h da casa de exemplo
./bin/ara904 simular --horas 168       # uma semana de histórico resumido
./bin/ara904 comodo cozinha            # leituras hora a hora da cozinha
./bin/ara904 alarmes --horas 48        # só alarmes e anomalias do período
./bin/ara904 grafico assets/grafico.svg
./bin/ara904 serve                     # maquete web em 127.0.0.1:9040
./bin/ara904 --version
./bin/ara904 --help
```

A casa simulada é a de [`exemplo/casa.json`](exemplo/casa.json) — cômodos,
agendas de ocupação, janelas, consumos e eventos plantados — embutida no
binário e usada pela demo e pelos testes. Edite o JSON (e recompile) para
montar outra casa: a validação recusa cômodo repetido, agenda inválida e
evento para cômodo inexistente.

## Interface web

```bash
./bin/ara904 serve          # http://127.0.0.1:9040
```

Maquete de casa em corte sobre prancheta de madeira, com plaquinha de
latão, telhado de telhas e cômodos que acendem conforme a hora. O slider
(0–23h) consulta a API local a cada mudança; o botão **▶ passar o dia**
anima as 24 horas. Alarmes da hora aparecem como selos nos cômodos e numa
lista abaixo da maquete. Sem CDN, sem fonte externa, sem rede: HTML/CSS/JS
inline servidos pelo próprio binário, só em `127.0.0.1`.

## API JSON

| Rota | Descrição |
| --- | --- |
| `GET /api/health` | `{"status":"ok","agente":"ara904",...}` |
| `GET /api/estado?hora=19` | leituras dos 6 cômodos na hora, consumo total e alarmes da hora |
| `GET /api/demo` | histórico completo de 24h (resumo, alarmes, anomalias) |
| `POST /api/simular` | corpo `{"horas":48}` → histórico do período (1–720h) |

Erros respondem JSON com `400` (parâmetro/corpo inválido), `404` (rota
desconhecida) e `405` (método errado), sempre com `Cache-Control: no-store`.

```bash
curl 'http://127.0.0.1:9040/api/estado?hora=19'
curl -X POST -d '{"horas":48}' http://127.0.0.1:9040/api/simular
```

## Testes

```bash
make test    # go vet + go test
make check   # testes + gráfico byte a byte + demo
make assets  # regenera print.png e demo.gif (Python + PIL)
```

São 14 testes cobrindo o núcleo (configuração, determinismo, ocupação/luz,
eventos plantados gerando os alarmes esperados, resumo de 24h, limites,
gráfico determinístico), a CLI (demo, comodo, grafico, versão, erro) e o
servidor (health, página da maquete, estado das 19h, erros 400/404/405,
demo/simular via API).

## Privacidade

Tudo local e privado: nenhum dado sai da máquina, nenhuma conta, nenhuma
nuvem, nenhum sensor real é consultado — porque não há sensor nenhum. A
casa, o endereço e os moradores são fictícios; a simulação é determinística
e roda offline.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.

Parte da família **ARA** (agentes locais e privados). ARA 904 · Gêmeo
Digital · Go, só biblioteca padrão · porta `127.0.0.1:9040`.
