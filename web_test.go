package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func servidorTeste(t *testing.T) http.Handler {
	t.Helper()
	c, err := CasaPadrao()
	if err != nil {
		t.Fatal(err)
	}
	return novoMux(c)
}

func pedir(t *testing.T, h http.Handler, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(t, servidorTeste(t), "GET", "/api/health", "")
	if rec.Code != 200 {
		t.Fatalf("health = %d", rec.Code)
	}
	var v map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v["status"] != "ok" || v["agente"] != "ara904" || v["comodos"] != float64(6) {
		t.Fatalf("health inesperado: %v", v)
	}
}

func TestPaginaMaquete(t *testing.T) {
	rec := pedir(t, servidorTeste(t), "GET", "/", "")
	if rec.Code != 200 {
		t.Fatalf("/ = %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{"Gêmeo Digital", "maquete", "brinquedo", `id="hora"`, "/api/estado", "Cozinha", "Garagem"} {
		if !strings.Contains(corpo, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if strings.Contains(corpo, "http://") && !strings.Contains(corpo, "127.0.0.1") {
		// nenhum recurso externo: só pode haver texto, sem CDN
		if strings.Contains(corpo, "src=\"http") || strings.Contains(corpo, "href=\"http") {
			t.Error("página referencia recurso externo")
		}
	}
}

func TestEstado19h(t *testing.T) {
	rec := pedir(t, servidorTeste(t), "GET", "/api/estado?hora=19", "")
	if rec.Code != 200 {
		t.Fatalf("estado = %d: %s", rec.Code, rec.Body)
	}
	var v struct {
		HoraDoDia     int       `json:"hora_do_dia"`
		Comodos       []Leitura `json:"comodos"`
		ConsumoTotalW float64   `json:"consumo_total_w"`
		Alarmes       []Alarme  `json:"alarmes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v.HoraDoDia != 19 || len(v.Comodos) != 6 || v.ConsumoTotalW <= 2000 {
		t.Fatalf("estado 19h inesperado: %+v", v)
	}
	achou := false
	for _, a := range v.Alarmes {
		if a.Comodo == "Cozinha" && a.Regra == "consumo" {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("alarme de consumo da cozinha ausente às 19h: %+v", v.Alarmes)
	}
}

func TestEstadoInvalido(t *testing.T) {
	h := servidorTeste(t)
	for _, caminho := range []string{"/api/estado", "/api/estado?hora=24", "/api/estado?hora=abc", "/api/estado?hora=-1"} {
		if rec := pedir(t, h, "GET", caminho, ""); rec.Code != 400 {
			t.Errorf("%s = %d, esperava 400", caminho, rec.Code)
		}
	}
	if rec := pedir(t, h, "GET", "/nada", ""); rec.Code != 404 {
		t.Errorf("/nada = %d, esperava 404", rec.Code)
	}
	if rec := pedir(t, h, "POST", "/api/estado?hora=19", ""); rec.Code != 405 {
		t.Errorf("POST estado = %d, esperava 405", rec.Code)
	}
}

func TestDemoESimularAPI(t *testing.T) {
	h := servidorTeste(t)
	rec := pedir(t, h, "GET", "/api/demo", "")
	if rec.Code != 200 {
		t.Fatalf("demo api = %d", rec.Code)
	}
	var hist Historico
	if err := json.Unmarshal(rec.Body.Bytes(), &hist); err != nil {
		t.Fatal(err)
	}
	if hist.Horas != 24 || hist.PicoHoraDoDia != 19 || len(hist.Alarmes) == 0 {
		t.Fatalf("histórico inesperado: %+v", hist)
	}
	rec = pedir(t, h, "POST", "/api/simular", `{"horas":48}`)
	if rec.Code != 200 {
		t.Fatalf("simular = %d: %s", rec.Code, rec.Body)
	}
	json.Unmarshal(rec.Body.Bytes(), &hist)
	if hist.Horas != 48 {
		t.Fatalf("simular 48h veio %dh", hist.Horas)
	}
	for _, corpo := range []string{`{"horas":0}`, `{"horas":99999}`, `lixo`} {
		if rec := pedir(t, h, "POST", "/api/simular", corpo); rec.Code != 400 {
			t.Errorf("simular %s = %d, esperava 400", corpo, rec.Code)
		}
	}
	if rec := pedir(t, h, "GET", "/api/simular", ""); rec.Code != 405 {
		t.Errorf("GET simular = %d, esperava 405", rec.Code)
	}
}
