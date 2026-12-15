package main

import (
	"fmt"
	"io"
)

// demo roda 24h da casa de exemplo (exemplo/casa.json, embutida no binário).
// Determinística e offline: mesmos valores em qualquer máquina/clone.
func demo(w io.Writer, casa Casa) error {
	h, err := casa.Simular(24)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "ARA 904 — Gêmeo Digital (demo)")
	fmt.Fprintln(w, "Réplica de brinquedo: sensores simulados com semente fixa, sem dados reais.")
	fmt.Fprintln(w)
	imprimirResumo(w, h)
	fmt.Fprintln(w)
	imprimirAlarmes(w, h)
	fmt.Fprintln(w, "\nmaquete às 19h (hora do pico):")
	for _, l := range casa.Estado(19) {
		estado := "vazio "
		if l.Ocupado {
			estado = "ocupado"
		}
		luz := "apagada"
		if l.LuzAcesa {
			luz = "acesa  "
		}
		fmt.Fprintf(w, "  %-11s %s  luz %s  %5.1f °C  umid %4.1f%%  %4.0f lux  CO2 %4.0f ppm  %5.0f W\n",
			l.Comodo, estado, luz, l.Temperatura, l.Umidade, l.Lux, l.CO2, l.ConsumoW)
	}
	return nil
}
