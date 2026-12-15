package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func casaTeste(t *testing.T) Casa {
	t.Helper()
	c, err := CasaPadrao()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCasaExemploDoArquivo(t *testing.T) {
	dados, err := os.ReadFile("exemplo/casa.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := LerCasa(dados)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Comodos) != 6 || len(c.Eventos) != 5 || c.Semente != 904 {
		t.Fatalf("casa inesperada: %+v", c)
	}
}

func TestConfigInvalida(t *testing.T) {
	for _, dados := range []string{
		`{"comodos":[]}`,
		`{"comodos":[{"nome":"A"},{"nome":"A"}]}`,
		`{"comodos":[{"nome":"A","ocupacao":[[9,9]]}]}`,
		`{"comodos":[{"nome":"A"}],"eventos":[{"hora":3,"comodo":"B","tipo":"luz"}]}`,
		`{"comodos":[{"nome":"A"}],"eventos":[{"hora":3,"comodo":"A","tipo":"magia"}]}`,
		`não é json`,
	} {
		if _, err := LerCasa([]byte(dados)); err == nil {
			t.Errorf("esperava erro para %s", dados)
		}
	}
}

func TestDeterminismo(t *testing.T) {
	c := casaTeste(t)
	a, _ := c.Simular(48)
	b, _ := c.Simular(48)
	if a.ConsumoTotalKWh != b.ConsumoTotalKWh || len(a.Alarmes) != len(b.Alarmes) ||
		a.Leituras[100] != b.Leituras[100] {
		t.Fatal("simulação não é determinística")
	}
	// dia 2 repete o dia 1 (agenda diária + eventos diários), só o ruído muda
	if c.Ler(0, 19).Ocupado != c.Ler(0, 43).Ocupado {
		t.Fatal("agenda diária não se repete")
	}
}

func TestOcupacaoELuz(t *testing.T) {
	c := casaTeste(t)
	estado19 := c.Estado(19)
	porNome := map[string]Leitura{}
	for _, l := range estado19 {
		porNome[l.Comodo] = l
	}
	if !porNome["Cozinha"].Ocupado || !porNome["Sala"].Ocupado {
		t.Fatal("às 19h cozinha e sala deveriam estar ocupadas")
	}
	if porNome["Escritório"].Ocupado || porNome["Quarto"].Ocupado {
		t.Fatal("às 19h escritório e quarto deveriam estar vazios")
	}
	if !porNome["Cozinha"].LuzAcesa {
		t.Fatal("cozinha ocupada à noite deveria estar com a luz acesa")
	}
	// meio-dia: luz do dia forte na sala, sem lâmpada
	sala12 := c.Estado(12)[0]
	if sala12.Lux < 500 || sala12.LuzAcesa {
		t.Fatalf("sala ao meio-dia inesperada: %+v", sala12)
	}
}

func TestEventosPlantadosGeramAlarmes(t *testing.T) {
	c := casaTeste(t)
	h, err := c.Simular(24)
	if err != nil {
		t.Fatal(err)
	}
	quer := map[string]bool{
		"3/Garagem/umidade":             false,
		"15/Sala/calor":                 false,
		"19/Cozinha/consumo":            false,
		"20/Sala/co2":                   false,
		"23/Escritório/luz-sem-ninguem": false,
	}
	for _, a := range h.Alarmes {
		chave := itoa(a.HoraDoDia) + "/" + a.Comodo + "/" + a.Regra
		if _, ok := quer[chave]; ok {
			quer[chave] = true
		}
	}
	for chave, achou := range quer {
		if !achou {
			t.Errorf("alarme esperado não disparou: %s (alarmes: %+v)", chave, h.Alarmes)
		}
	}
	// umidade da garagem às 3h é o único crítico (possível vazamento)
	criticos := 0
	for _, a := range h.Alarmes {
		if a.Nivel == "critico" {
			criticos++
		}
	}
	if criticos != 1 {
		t.Fatalf("esperava 1 alarme crítico, veio %d", criticos)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

func TestResumo24h(t *testing.T) {
	c := casaTeste(t)
	h, err := c.Simular(24)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Leituras) != 24*6 || len(h.ConsumoPorHora) != 24 {
		t.Fatalf("tamanhos inesperados: %d leituras", len(h.Leituras))
	}
	if h.PicoHoraDoDia != 19 {
		t.Fatalf("pico deveria ser às 19h, foi às %dh (%.0f W)", h.PicoHoraDoDia, h.PicoW)
	}
	if h.ConsumoTotalKWh <= 0 || h.PicoW <= 2000 {
		t.Fatalf("consumo/picos inesperados: %.2f kWh, %.0f W", h.ConsumoTotalKWh, h.PicoW)
	}
	soma := 0.0
	for _, r := range h.Comodos {
		soma += r.ConsumoKWh
		if r.TempMin > r.TempMedia || r.TempMedia > r.TempMax {
			t.Fatalf("temperaturas fora de ordem em %s: %+v", r.Nome, r)
		}
	}
	if diff := soma - h.ConsumoTotalKWh; diff < -0.05 || diff > 0.05 {
		t.Fatalf("soma por cômodo %.2f != total %.2f", soma, h.ConsumoTotalKWh)
	}
	if len(h.Anomalias) == 0 {
		t.Fatal("eventos plantados deveriam gerar anomalias")
	}
	for _, an := range h.Anomalias {
		if an.Z < 2.0 {
			t.Fatalf("anomalia com z baixo: %+v", an)
		}
	}
}

func TestSimularLimites(t *testing.T) {
	c := casaTeste(t)
	for _, horas := range []int{0, -1, 24*30 + 1} {
		if _, err := c.Simular(horas); err == nil {
			t.Errorf("horas=%d deveria falhar", horas)
		}
	}
	if _, err := c.Simular(1); err != nil {
		t.Fatal(err)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	c := casaTeste(t)
	a, err := GraficoSVG(c)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := GraficoSVG(c)
	if a != b || !strings.Contains(a, "<svg") || !strings.Contains(a, "19h") {
		t.Fatal("gráfico não determinístico ou incompleto")
	}
}

func TestCLI(t *testing.T) {
	var buf bytes.Buffer
	if err := executar([]string{"demo"}, &buf); err != nil {
		t.Fatal(err)
	}
	saida := buf.String()
	for _, trecho := range []string{"Gêmeo Digital", "kWh", "alarmes", "19h", "brinquedo"} {
		if !strings.Contains(saida, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
	buf.Reset()
	if err := executar([]string{"comodo", "cozinha", "--horas", "24"}, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Cozinha") || !strings.Contains(buf.String(), "consumo") {
		t.Fatalf("comodo inesperado: %s", buf.String())
	}
	if err := executar([]string{"comodo", "porão"}, &bytes.Buffer{}); err == nil {
		t.Fatal("cômodo inexistente deveria falhar")
	}
	buf.Reset()
	if err := executar([]string{"--version"}, &buf); err != nil || !strings.Contains(buf.String(), versao) {
		t.Fatalf("versão inesperada: %q %v", buf.String(), err)
	}
	buf.Reset()
	if err := executar([]string{"grafico", "-"}, &buf); err != nil || !strings.Contains(buf.String(), "<svg") {
		t.Fatal("grafico - deveria imprimir o SVG")
	}
	if err := executar([]string{"inexistente"}, &bytes.Buffer{}); err == nil {
		t.Fatal("comando desconhecido deveria falhar")
	}
}
