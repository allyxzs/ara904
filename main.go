package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 9040

func uso(w io.Writer) {
	fmt.Fprint(w, `ARA 904 — Gêmeo Digital
Réplica viva (de brinquedo) de uma casa: sensores simulados determinísticos,
regras/alarmes, histórico e anomalias. Local e privado, sem sensores reais.

Uso:
  ara904 demo                      simulação de 24h da casa de exemplo
  ara904 simular [--horas N]       histórico resumido (1–720h, padrão 24)
  ara904 comodo <nome> [--horas N] leituras hora a hora de um cômodo
  ara904 alarmes [--horas N]       só os alarmes do período
  ara904 grafico [arquivo]         SVG do consumo/temperatura por hora
  ara904 serve [--porta N]         maquete web em 127.0.0.1:9040
  ara904 --version | --help
`)
}

func main() {
	if err := executar(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string, w io.Writer) error {
	casa, err := CasaPadrao()
	if err != nil {
		return err
	}
	if len(args) == 0 {
		uso(w)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "versao", "version":
		fmt.Fprintf(w, "ara904 %s\n", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		uso(w)
		return nil
	case "demo":
		return demo(w, casa)
	case "grafico":
		saida := "assets/grafico.svg"
		if len(args) > 1 {
			saida = args[1]
		}
		svg, err := GraficoSVG(casa)
		if err != nil {
			return err
		}
		if saida == "-" {
			_, err = io.WriteString(w, svg)
			return err
		}
		if err := os.WriteFile(saida, []byte(svg), 0o644); err != nil {
			return err
		}
		fmt.Fprintf(w, "gráfico gravado em %s (%d bytes)\n", saida, len(svg))
		return nil
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		fs.SetOutput(w)
		porta := fs.Int("porta", portaPadrao, "porta local")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return Servir(casa, *porta)
	case "simular", "alarmes":
		horas, err := flagHoras(args[0], args[1:], w)
		if err != nil {
			return err
		}
		h, err := casa.Simular(horas)
		if err != nil {
			return err
		}
		if args[0] == "alarmes" {
			imprimirAlarmes(w, h)
		} else {
			imprimirResumo(w, h)
		}
		return nil
	case "comodo":
		if len(args) < 2 {
			return fmt.Errorf("uso: ara904 comodo <nome> [--horas N] (cômodos: %s)", nomesComodos(casa))
		}
		idx, ok := casa.BuscarComodo(args[1])
		if !ok {
			return fmt.Errorf("cômodo %q não existe (cômodos: %s)", args[1], nomesComodos(casa))
		}
		horas, err := flagHoras("comodo", args[2:], w)
		if err != nil {
			return err
		}
		if horas < 1 || horas > 24*30 {
			return fmt.Errorf("horas deve estar entre 1 e %d", 24*30)
		}
		fmt.Fprintf(w, "%s — leituras simuladas (%dh)\n", casa.Comodos[idx].Nome, horas)
		fmt.Fprintln(w, "hora  ocup  temp°C  umid%   lux  CO2ppm  consumoW  alarmes")
		for hora := 0; hora < horas; hora++ {
			l := casa.Ler(idx, hora)
			regras := []string{}
			for _, a := range AlarmesDaLeitura(l) {
				regras = append(regras, a.Regra)
			}
			ocup := "  . "
			if l.Ocupado {
				ocup = " sim"
			}
			fmt.Fprintf(w, "%02dh   %s  %5.1f  %5.1f  %4.0f  %5.0f  %7.0f  %s\n",
				l.HoraDoDia, ocup, l.Temperatura, l.Umidade, l.Lux, l.CO2, l.ConsumoW,
				strings.Join(regras, ","))
		}
		return nil
	default:
		uso(w)
		return fmt.Errorf("comando desconhecido: %s", args[0])
	}
}

func flagHoras(nome string, args []string, w io.Writer) (int, error) {
	fs := flag.NewFlagSet(nome, flag.ContinueOnError)
	fs.SetOutput(w)
	horas := fs.Int("horas", 24, "horas de simulação")
	if err := fs.Parse(args); err != nil {
		return 0, err
	}
	return *horas, nil
}

func nomesComodos(c Casa) string {
	nomes := make([]string, len(c.Comodos))
	for i, cm := range c.Comodos {
		nomes[i] = cm.Nome
	}
	return strings.Join(nomes, ", ")
}

func imprimirResumo(w io.Writer, h Historico) {
	fmt.Fprintf(w, "%s — %dh simuladas (sensores de brinquedo, semente fixa)\n", h.Casa, h.Horas)
	fmt.Fprintf(w, "consumo total: %.2f kWh · pico: %.0f W às %02dh · alarmes: %d · anomalias: %d\n\n",
		h.ConsumoTotalKWh, h.PicoW, h.PicoHoraDoDia, len(h.Alarmes), len(h.Anomalias))
	fmt.Fprintln(w, "cômodo      temp min/méd/máx °C   consumo kWh  horas ocup.  alarmes")
	for _, r := range h.Comodos {
		fmt.Fprintf(w, "%-11s %5.1f / %5.1f / %5.1f   %8.2f      %4d        %d\n",
			r.Nome, r.TempMin, r.TempMedia, r.TempMax, r.ConsumoKWh, r.HorasOcupado, r.Alarmes)
	}
	fmt.Fprintln(w, "\nconsumo médio da casa por hora do dia (W):")
	for hod := 0; hod < 24; hod += 6 {
		partes := make([]string, 6)
		for i := 0; i < 6; i++ {
			partes[i] = fmt.Sprintf("%02dh=%4.0f", hod+i, h.ConsumoPorHora[hod+i])
		}
		fmt.Fprintln(w, "  "+strings.Join(partes, "  "))
	}
}

func imprimirAlarmes(w io.Writer, h Historico) {
	fmt.Fprintf(w, "alarmes em %dh simuladas: %d\n", h.Horas, len(h.Alarmes))
	for _, a := range h.Alarmes {
		fmt.Fprintf(w, "%02dh  %-11s %-16s [%s] %s\n", a.HoraDoDia, a.Comodo, a.Regra, a.Nivel, a.Detalhe)
	}
	if len(h.Anomalias) > 0 {
		fmt.Fprintf(w, "\nanomalias (≥2 desvios-padrão da média do cômodo): %d\n", len(h.Anomalias))
		for _, an := range h.Anomalias {
			fmt.Fprintf(w, "%02dh  %-11s %-12s valor %.1f  z=%.1f\n", an.HoraDoDia, an.Comodo, an.Metrica, an.Valor, an.Z)
		}
	}
}
