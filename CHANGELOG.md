# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 904 — Gêmeo Digital (Go, só biblioteca padrão).
- Réplica viva **de brinquedo** de uma casa, rotulada como tal no README e
  na UI: sensores simulados determinísticos (semente fixa), sem sensores
  reais, sem dados ao vivo e sem rede externa.
- Estado hora a hora de 6 cômodos (temperatura, umidade, lux, CO₂,
  ocupação, luz, consumo) a partir de `exemplo/casa.json` embutido:
  curvas do dia, agenda de ocupação, janela de cada cômodo e eventos
  plantados rotulados (vazamento, sol da tarde, forno, visitas, luz
  esquecida).
- Regras/alarmes (calor, frio, umidade com nível crítico, CO₂, consumo,
  luz sem ninguém), histórico de 1–720h com kWh/pico/resumo por cômodo e
  anomalias por desvio-padrão (≥ 2σ da média do cômodo).
- Demo determinística de 24h: 17,82 kWh, pico de 2.943 W às 19h,
  6 alarmes (1 crítico) e 9 anomalias.
- Maquete web em `127.0.0.1:9040`: casa em corte sobre prancheta, cômodos
  acendendo conforme o slider de hora (via API local) e animação do dia;
  API JSON com `/api/health`, `/api/estado?hora=`, `/api/demo` e
  `POST /api/simular` (400/404/405 em JSON, `Cache-Control: no-store`).
- CLI `demo`, `simular`, `comodo`, `alarmes`, `grafico`, `serve`,
  `--version` e `--help`; gráfico SVG gerado pelo próprio código,
  determinístico byte a byte.
