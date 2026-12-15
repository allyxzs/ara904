package main

import (
	"fmt"
	"math"
	"strings"
)

// GraficoSVG desenha, pelo próprio código, o consumo médio da casa por
// hora do dia (barras) e a temperatura média dos cômodos (linha), a
// partir da simulação determinística de 24h. Byte a byte reproduzível.
func GraficoSVG(casa Casa) (string, error) {
	h, err := casa.Simular(24)
	if err != nil {
		return "", err
	}
	const W, H = 820, 460
	const esq, dir, topo, base = 70.0, 790.0, 70.0, 390.0
	maxW := 0.0
	for _, v := range h.ConsumoPorHora {
		maxW = math.Max(maxW, v)
	}
	maxW = math.Ceil(maxW/500) * 500
	larguraBarra := (dir - esq) / 24

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", W, H, W, H)
	b.WriteString(`<rect width="820" height="460" fill="#f4ead8"/>` + "\n")
	b.WriteString(`<text x="70" y="36" font-family="Georgia,serif" font-size="21" fill="#3d2c1c">ARA 904 · Gêmeo Digital — um dia na casa maquete</text>` + "\n")
	fmt.Fprintf(&b, `<text x="70" y="56" font-family="Georgia,serif" font-size="13" fill="#7a6248">consumo médio por hora (barras, W) e temperatura média dos cômodos (linha, °C) · total %.2f kWh · pico %.0f W às %02dh · sensores simulados</text>`+"\n",
		h.ConsumoTotalKWh, h.PicoW, h.PicoHoraDoDia)
	// grade horizontal
	for i := 0; i <= 4; i++ {
		y := base - (base-topo)*float64(i)/4
		fmt.Fprintf(&b, `<line x1="%.0f" y1="%.1f" x2="%.0f" y2="%.1f" stroke="#d8c6a4" stroke-width="1"/>`+"\n", esq, y, dir, y)
		fmt.Fprintf(&b, `<text x="62" y="%.1f" text-anchor="end" font-family="Georgia,serif" font-size="11" fill="#7a6248">%.0f</text>`+"\n", y+4, maxW*float64(i)/4)
	}
	// barras de consumo; a hora do pico ganha cor de telha
	for hod, v := range h.ConsumoPorHora {
		altura := (base - topo) * v / maxW
		x := esq + float64(hod)*larguraBarra
		cor := "#c98f4e"
		if hod == h.PicoHoraDoDia {
			cor = "#b3402a"
		}
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`+"\n",
			x+2, base-altura, larguraBarra-4, altura, cor)
		if hod%3 == 0 {
			fmt.Fprintf(&b, `<text x="%.1f" y="408" text-anchor="middle" font-family="Georgia,serif" font-size="11" fill="#7a6248">%02dh</text>`+"\n",
				x+larguraBarra/2, hod)
		}
	}
	// linha de temperatura média (escala 18–28 °C mapeada na mesma área)
	pontos := make([]string, 24)
	for hod, t := range h.TempMediaPorHora {
		x := esq + (float64(hod)+0.5)*larguraBarra
		y := base - (base-topo)*(t-18)/10
		pontos[hod] = fmt.Sprintf("%.1f,%.1f", x, y)
	}
	fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#3f6d5a" stroke-width="2.5"/>`+"\n", strings.Join(pontos, " "))
	for hod, t := range h.TempMediaPorHora {
		if hod%6 == 0 || hod == 15 {
			x := esq + (float64(hod)+0.5)*larguraBarra
			y := base - (base-topo)*(t-18)/10
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.5" fill="#3f6d5a"/>`+"\n", x, y)
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" font-family="Georgia,serif" font-size="11" fill="#3f6d5a">%.1f°</text>`+"\n", x, y-9, t)
		}
	}
	fmt.Fprintf(&b, `<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#3d2c1c" stroke-width="2"/>`+"\n", esq, base, dir, base)
	b.WriteString(`<text x="70" y="436" font-family="Georgia,serif" font-size="12" fill="#7a6248">réplica de brinquedo gerada pelo próprio ara904 (comando grafico) — nenhum sensor real foi consultado</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String(), nil
}
