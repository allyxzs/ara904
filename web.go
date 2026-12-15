package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// Servidor local da maquete. Só 127.0.0.1, sem rede externa, sem CDN.
func novoMux(casa Casa) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			erroJSON(w, http.StatusNotFound, "rota não encontrada")
			return
		}
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, paginaMaquete(casa))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		jsonOK(w, map[string]any{
			"status": "ok", "agente": "ara904", "nome": "Gêmeo Digital",
			"versao": versao, "casa": casa.Nome, "comodos": len(casa.Comodos),
			"aviso": "sensores simulados — réplica de brinquedo, sem dados reais",
		})
	})
	mux.HandleFunc("/api/estado", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		hora, err := strconv.Atoi(r.URL.Query().Get("hora"))
		if err != nil || hora < 0 || hora > 23 {
			erroJSON(w, http.StatusBadRequest, "parâmetro hora deve ser inteiro de 0 a 23")
			return
		}
		leituras := casa.Estado(hora)
		alarmes := []Alarme{}
		totalW := 0.0
		for _, l := range leituras {
			totalW += l.ConsumoW
			alarmes = append(alarmes, AlarmesDaLeitura(l)...)
		}
		jsonOK(w, map[string]any{
			"hora_do_dia": hora, "comodos": leituras,
			"consumo_total_w": totalW, "alarmes": alarmes,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		h, err := casa.Simular(24)
		if err != nil {
			erroJSON(w, http.StatusInternalServerError, err.Error())
			return
		}
		jsonOK(w, h)
	})
	mux.HandleFunc("/api/simular", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			erroJSON(w, http.StatusMethodNotAllowed, "use POST")
			return
		}
		var pedido struct {
			Horas int `json:"horas"`
		}
		dec := json.NewDecoder(io.LimitReader(r.Body, 4096))
		if err := dec.Decode(&pedido); err != nil {
			erroJSON(w, http.StatusBadRequest, "corpo JSON inválido; esperado {\"horas\": N}")
			return
		}
		h, err := casa.Simular(pedido.Horas)
		if err != nil {
			erroJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		jsonOK(w, h)
	})
	return mux
}

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func erroJSON(w http.ResponseWriter, codigo int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(map[string]string{"erro": msg})
}

func Servir(casa Casa, porta int) error {
	if porta < 1 || porta > 65535 {
		return fmt.Errorf("porta inválida: %d", porta)
	}
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 904 — maquete do gêmeo digital em http://%s (Ctrl+C para parar)\n", endereco)
	return http.ListenAndServe(endereco, novoMux(casa))
}
