// ARA 904 — Gêmeo Digital: réplica viva (de brinquedo) de uma casa.
//
// Núcleo determinístico e 100% local: sensores SIMULADOS por fórmulas
// com semente fixa — nenhum sensor real, nenhum dado ao vivo, nenhuma
// rede. O mesmo arquivo de configuração produz sempre o mesmo histórico.
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

//go:embed exemplo/casa.json
var casaExemplo []byte

type Comodo struct {
	Nome            string   `json:"nome"`
	AreaM2          float64  `json:"area_m2"`
	Pessoas         int      `json:"pessoas"`
	Janela          float64  `json:"janela"` // 0..1, fração de luz do dia que entra
	TempBase        float64  `json:"temp_base"`
	UmidadeBase     float64  `json:"umidade_base"`
	ConsumoBaseW    float64  `json:"consumo_base_w"`
	ConsumoOcupadoW float64  `json:"consumo_ocupado_w"`
	Ocupacao        [][2]int `json:"ocupacao"` // intervalos [início, fim) da hora do dia
}

type Evento struct {
	Hora   int     `json:"hora"` // hora do dia em que o evento plantado acontece
	Comodo string  `json:"comodo"`
	Tipo   string  `json:"tipo"` // temperatura|umidade|consumo|co2|luz
	Delta  float64 `json:"delta"`
	Rotulo string  `json:"rotulo"`
}

type Casa struct {
	Nome    string   `json:"nome"`
	Semente int64    `json:"semente"`
	Comodos []Comodo `json:"comodos"`
	Eventos []Evento `json:"eventos"`
}

func CasaPadrao() (Casa, error) { return LerCasa(casaExemplo) }

func LerCasa(dados []byte) (Casa, error) {
	var c Casa
	if err := json.Unmarshal(dados, &c); err != nil {
		return c, fmt.Errorf("configuração inválida: %w", err)
	}
	if len(c.Comodos) == 0 {
		return c, fmt.Errorf("configuração sem cômodos")
	}
	nomes := map[string]bool{}
	for _, cm := range c.Comodos {
		if cm.Nome == "" || nomes[cm.Nome] {
			return c, fmt.Errorf("cômodo com nome vazio ou repetido: %q", cm.Nome)
		}
		nomes[cm.Nome] = true
		for _, iv := range cm.Ocupacao {
			if iv[0] < 0 || iv[1] > 24 || iv[0] >= iv[1] {
				return c, fmt.Errorf("intervalo de ocupação inválido em %s: %v", cm.Nome, iv)
			}
		}
	}
	for _, ev := range c.Eventos {
		if !nomes[ev.Comodo] || ev.Hora < 0 || ev.Hora > 23 {
			return c, fmt.Errorf("evento inválido: %+v", ev)
		}
		switch ev.Tipo {
		case "temperatura", "umidade", "consumo", "co2", "luz":
		default:
			return c, fmt.Errorf("tipo de evento desconhecido: %q", ev.Tipo)
		}
	}
	return c, nil
}

// ruido devolve um valor determinístico em [-1, 1) a partir de uma chave.
// É o "sensor" de brinquedo: mesma chave, mesmo valor, sempre.
func ruido(semente int64, comodo, horaAbsoluta, canal int) float64 {
	x := uint64(semente)*0x9E3779B97F4A7C15 + uint64(comodo+1)*0xBF58476D1CE4E5B9 +
		uint64(horaAbsoluta+1)*0x94D049BB133111EB + uint64(canal+1)*0x2545F4914F6CDD1D
	x ^= x >> 30
	x *= 0xBF58476D1CE4E5B9
	x ^= x >> 27
	x *= 0x94D049BB133111EB
	x ^= x >> 31
	return float64(x%20000)/10000.0 - 1.0
}

type Leitura struct {
	Hora        int     `json:"hora"` // hora absoluta da simulação
	HoraDoDia   int     `json:"hora_do_dia"`
	Comodo      string  `json:"comodo"`
	Ocupado     bool    `json:"ocupado"`
	Temperatura float64 `json:"temperatura_c"`
	Umidade     float64 `json:"umidade_pct"`
	Lux         float64 `json:"lux"`
	LuzAcesa    bool    `json:"luz_acesa"`
	CO2         float64 `json:"co2_ppm"`
	ConsumoW    float64 `json:"consumo_w"`
}

func ocupadoEm(cm Comodo, horaDoDia int) bool {
	for _, iv := range cm.Ocupacao {
		if horaDoDia >= iv[0] && horaDoDia < iv[1] {
			return true
		}
	}
	return false
}

// Ler produz a leitura simulada de um cômodo numa hora absoluta.
// Curvas do dia: temperatura com pico às 15h, luz do dia entre 6h e 18h,
// ocupação pela agenda do cômodo, mais os eventos plantados da configuração.
func (c Casa) Ler(idxComodo, horaAbsoluta int) Leitura {
	cm := c.Comodos[idxComodo]
	hod := ((horaAbsoluta % 24) + 24) % 24
	ocupado := ocupadoEm(cm, hod)
	ciclo := math.Sin(float64(hod-9) * math.Pi / 12) // pico às 15h, vale às 3h

	temp := cm.TempBase + 1.8*ciclo + 0.3*ruido(c.Semente, idxComodo, horaAbsoluta, 1)
	umidade := cm.UmidadeBase - 4*ciclo + 2*ruido(c.Semente, idxComodo, horaAbsoluta, 2)
	if ocupado {
		temp += 0.6
		umidade += 4
	}
	luzDia := 0.0
	if hod > 6 && hod < 18 {
		luzDia = math.Sin(float64(hod-6)/12*math.Pi) * 900 * cm.Janela
	}
	luzArtificial := 0.0
	if ocupado && luzDia < 300 {
		luzArtificial = 350
	}
	co2 := 420 + 15*ruido(c.Semente, idxComodo, horaAbsoluta, 3)
	if ocupado {
		co2 += float64(cm.Pessoas) * 180
	}
	consumo := cm.ConsumoBaseW
	if ocupado {
		consumo += cm.ConsumoOcupadoW
	}
	if luzArtificial > 0 {
		consumo += 12
	}
	consumo *= 1 + 0.05*ruido(c.Semente, idxComodo, horaAbsoluta, 4)

	for _, ev := range c.Eventos {
		if ev.Comodo != cm.Nome || ev.Hora != hod {
			continue
		}
		switch ev.Tipo {
		case "temperatura":
			temp += ev.Delta
		case "umidade":
			umidade += ev.Delta
		case "consumo":
			consumo += ev.Delta
		case "co2":
			co2 += ev.Delta
		case "luz":
			luzArtificial += ev.Delta
			consumo += 12
		}
	}
	return Leitura{
		Hora: horaAbsoluta, HoraDoDia: hod, Comodo: cm.Nome, Ocupado: ocupado,
		Temperatura: arred1(temp), Umidade: arred1(umidade),
		Lux: math.Round(luzDia + luzArtificial), LuzAcesa: luzArtificial > 0,
		CO2: math.Round(co2), ConsumoW: math.Round(consumo),
	}
}

func arred1(v float64) float64 { return math.Round(v*10) / 10 }

// Estado devolve as leituras de todos os cômodos numa hora do dia (0–23).
func (c Casa) Estado(horaDoDia int) []Leitura {
	out := make([]Leitura, len(c.Comodos))
	for i := range c.Comodos {
		out[i] = c.Ler(i, horaDoDia)
	}
	return out
}

type Alarme struct {
	Hora      int    `json:"hora"`
	HoraDoDia int    `json:"hora_do_dia"`
	Comodo    string `json:"comodo"`
	Regra     string `json:"regra"`
	Nivel     string `json:"nivel"` // alerta | critico
	Detalhe   string `json:"detalhe"`
}

// AlarmesDaLeitura aplica as regras do gêmeo a uma leitura.
func AlarmesDaLeitura(l Leitura) []Alarme {
	var out []Alarme
	add := func(regra, nivel, detalhe string) {
		out = append(out, Alarme{l.Hora, l.HoraDoDia, l.Comodo, regra, nivel, detalhe})
	}
	if l.Temperatura >= 28 {
		add("calor", "alerta", fmt.Sprintf("%.1f °C (limite 28 °C) — ventilar/fechar cortina", l.Temperatura))
	}
	if l.Temperatura <= 16 {
		add("frio", "alerta", fmt.Sprintf("%.1f °C (limite 16 °C)", l.Temperatura))
	}
	if l.Umidade >= 75 {
		add("umidade", "critico", fmt.Sprintf("%.1f%% (limite 75%%) — possível vazamento", l.Umidade))
	} else if l.Umidade >= 70 {
		add("umidade", "alerta", fmt.Sprintf("%.1f%% (limite 70%%)", l.Umidade))
	}
	if l.CO2 >= 1000 {
		add("co2", "alerta", fmt.Sprintf("%.0f ppm (limite 1000 ppm) — ventilar", l.CO2))
	}
	if l.ConsumoW >= 2000 {
		add("consumo", "alerta", fmt.Sprintf("%.0f W (limite 2000 W) no cômodo", l.ConsumoW))
	}
	if l.LuzAcesa && !l.Ocupado {
		add("luz-sem-ninguem", "alerta", "luz acesa sem ocupação — desperdício")
	}
	return out
}

type Anomalia struct {
	Hora      int     `json:"hora"`
	HoraDoDia int     `json:"hora_do_dia"`
	Comodo    string  `json:"comodo"`
	Metrica   string  `json:"metrica"`
	Valor     float64 `json:"valor"`
	Z         float64 `json:"z"` // desvios-padrão acima da média do cômodo
}

type ResumoComodo struct {
	Nome         string  `json:"nome"`
	TempMin      float64 `json:"temp_min_c"`
	TempMax      float64 `json:"temp_max_c"`
	TempMedia    float64 `json:"temp_media_c"`
	ConsumoKWh   float64 `json:"consumo_kwh"`
	HorasOcupado int     `json:"horas_ocupado"`
	Alarmes      int     `json:"alarmes"`
}

type Historico struct {
	Casa             string         `json:"casa"`
	Horas            int            `json:"horas"`
	Leituras         []Leitura      `json:"-"`
	ConsumoTotalKWh  float64        `json:"consumo_total_kwh"`
	PicoW            float64        `json:"pico_w"`
	PicoHoraDoDia    int            `json:"pico_hora_do_dia"`
	ConsumoPorHora   []float64      `json:"consumo_por_hora_w"` // média por hora do dia
	TempMediaPorHora []float64      `json:"temp_media_por_hora_c"`
	Alarmes          []Alarme       `json:"alarmes"`
	Anomalias        []Anomalia     `json:"anomalias"`
	Comodos          []ResumoComodo `json:"comodos"`
}

// Simular roda o gêmeo por N horas a partir da meia-noite do dia 1.
// Determinístico: mesma casa + mesmo N = mesmo histórico, byte a byte.
func (c Casa) Simular(horas int) (Historico, error) {
	if horas < 1 || horas > 24*30 {
		return Historico{}, fmt.Errorf("horas deve estar entre 1 e %d", 24*30)
	}
	h := Historico{Casa: c.Nome, Horas: horas}
	consumoHora := make([]float64, 24)
	tempHora := make([]float64, 24)
	contaHora := make([]int, 24)
	resumos := make([]ResumoComodo, len(c.Comodos))
	for i, cm := range c.Comodos {
		resumos[i] = ResumoComodo{Nome: cm.Nome, TempMin: math.Inf(1), TempMax: math.Inf(-1)}
	}
	for hora := 0; hora < horas; hora++ {
		totalHora := 0.0
		for i := range c.Comodos {
			l := c.Ler(i, hora)
			h.Leituras = append(h.Leituras, l)
			totalHora += l.ConsumoW
			h.ConsumoTotalKWh += l.ConsumoW / 1000
			consumoHora[l.HoraDoDia] += l.ConsumoW
			tempHora[l.HoraDoDia] += l.Temperatura
			r := &resumos[i]
			r.TempMin = math.Min(r.TempMin, l.Temperatura)
			r.TempMax = math.Max(r.TempMax, l.Temperatura)
			r.TempMedia += l.Temperatura
			r.ConsumoKWh += l.ConsumoW / 1000
			if l.Ocupado {
				r.HorasOcupado++
			}
			for _, a := range AlarmesDaLeitura(l) {
				h.Alarmes = append(h.Alarmes, a)
				r.Alarmes++
			}
		}
		contaHora[hora%24]++
		if totalHora > h.PicoW {
			h.PicoW, h.PicoHoraDoDia = totalHora, hora%24
		}
	}
	for hod := 0; hod < 24; hod++ {
		if contaHora[hod] > 0 {
			h.ConsumoPorHora = append(h.ConsumoPorHora, math.Round(consumoHora[hod]/float64(contaHora[hod])))
			h.TempMediaPorHora = append(h.TempMediaPorHora, arred1(tempHora[hod]/float64(contaHora[hod]*len(c.Comodos))))
		} else {
			h.ConsumoPorHora = append(h.ConsumoPorHora, 0)
			h.TempMediaPorHora = append(h.TempMediaPorHora, 0)
		}
	}
	for i := range resumos {
		resumos[i].TempMedia = arred1(resumos[i].TempMedia / float64(horas))
		resumos[i].ConsumoKWh = math.Round(resumos[i].ConsumoKWh*100) / 100
	}
	h.Comodos = resumos
	h.ConsumoTotalKWh = math.Round(h.ConsumoTotalKWh*100) / 100
	h.Anomalias = c.anomalias(h.Leituras, horas)
	if h.Alarmes == nil {
		h.Alarmes = []Alarme{}
	}
	if h.Anomalias == nil {
		h.Anomalias = []Anomalia{}
	}
	return h, nil
}

// anomalias marca leituras a >= 2 desvios-padrão da média do próprio
// cômodo (temperatura, umidade e consumo) — estatística simples e honesta.
func (c Casa) anomalias(leituras []Leitura, horas int) []Anomalia {
	if horas < 12 {
		return nil
	}
	type metrica struct {
		nome string
		get  func(Leitura) float64
	}
	metricas := []metrica{
		{"temperatura", func(l Leitura) float64 { return l.Temperatura }},
		{"umidade", func(l Leitura) float64 { return l.Umidade }},
		{"consumo", func(l Leitura) float64 { return l.ConsumoW }},
	}
	var out []Anomalia
	for _, cm := range c.Comodos {
		var doComodo []Leitura
		for _, l := range leituras {
			if l.Comodo == cm.Nome {
				doComodo = append(doComodo, l)
			}
		}
		for _, m := range metricas {
			media, dp := mediaDP(doComodo, m.get)
			if dp == 0 {
				continue
			}
			for _, l := range doComodo {
				z := (m.get(l) - media) / dp
				if z >= 2.0 {
					out = append(out, Anomalia{l.Hora, l.HoraDoDia, l.Comodo, m.nome, m.get(l), arred1(z)})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Hora != out[j].Hora {
			return out[i].Hora < out[j].Hora
		}
		return out[i].Comodo < out[j].Comodo
	})
	return out
}

func mediaDP(ls []Leitura, get func(Leitura) float64) (media, dp float64) {
	for _, l := range ls {
		media += get(l)
	}
	media /= float64(len(ls))
	for _, l := range ls {
		d := get(l) - media
		dp += d * d
	}
	return media, math.Sqrt(dp / float64(len(ls)))
}

// BuscarComodo acha um cômodo pelo nome, sem diferenciar maiúsculas/acentos
// simples (comparação em minúsculas).
func (c Casa) BuscarComodo(nome string) (int, bool) {
	for i, cm := range c.Comodos {
		if strings.EqualFold(cm.Nome, nome) {
			return i, true
		}
	}
	return 0, false
}
