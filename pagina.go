package main

import (
	"fmt"
	"strings"
)

// paginaMaquete: a UI-objeto é uma maquete de casa em corte sobre uma
// prancheta de arquiteto — telhado de papelão, cômodos que acendem
// conforme a hora (slider), plaquinha de latão com o aviso de brinquedo.
func paginaMaquete(casa Casa) string {
	// grade da maquete: andar de cima, andar de baixo (ordem visual fixa)
	ordem := []string{"Quarto", "Banheiro", "Escritório", "Sala", "Cozinha", "Garagem"}
	var comodos strings.Builder
	for _, nome := range ordem {
		fmt.Fprintf(&comodos, `<section class="comodo" id="c-%s">
  <h3>%s</h3>
  <div class="janela"></div>
  <p class="temp">-- °C</p>
  <p class="detalhe">--</p>
  <p class="selo"></p>
</section>`, slug(nome), nome)
	}
	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 904 — Gêmeo Digital · maquete da casa</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; min-height:100vh; font-family: Georgia, "Times New Roman", serif;
         background: radial-gradient(1200px 600px at 50% -10%, #4a3a28, #2b2015 70%);
         color:#3d2c1c; display:flex; flex-direction:column; align-items:center; padding:28px 16px 40px; }
  .plaquinha { background:linear-gradient(180deg,#d9b96a,#b8933f); border:2px solid #8a6d2a;
    border-radius:6px; padding:10px 26px; text-align:center; box-shadow:0 4px 14px rgba(0,0,0,.45); }
  .plaquinha h1 { margin:0; font-size:24px; letter-spacing:.14em; text-transform:uppercase; }
  .plaquinha p { margin:3px 0 0; font-style:italic; font-size:14px; }
  .aviso { color:#e8d9b8; font-size:13.5px; margin:14px 0 4px; text-align:center; max-width:760px; }
  /* a maquete */
  .prancheta { margin-top:18px; background:linear-gradient(180deg,#8a6a45,#6f5436);
    padding:26px 30px 18px; border-radius:8px; box-shadow:0 18px 40px rgba(0,0,0,.55); width:min(880px,96vw); }
  .telhado { height:86px; margin:0 26px; background:
      repeating-linear-gradient(90deg,#a8432c 0 26px,#97391f 26px 52px);
    clip-path: polygon(50% 0, 100% 100%, 0 100%); position:relative; }
  .telhado::after { content:""; position:absolute; left:50%; top:26px; width:34px; height:34px;
    transform:translateX(-50%); background:#f7e7bd; border:4px solid #6f5436; border-radius:50%; }
  .casa { background:#f4ead8; border:6px solid #6f5436; border-top:none;
    display:grid; grid-template-columns:1fr 1fr 1fr; }
  .comodo { position:relative; min-height:158px; padding:12px 14px; border:2px solid #d8c6a4;
    background:linear-gradient(180deg,#efe3cb,#e6d5b4); transition:background .5s, box-shadow .5s; }
  .comodo.aceso { background:radial-gradient(circle at 50% 30%, #fff3c4, #f2cf7e 78%);
    box-shadow:inset 0 0 42px rgba(255,190,60,.75); }
  .comodo.ocupado .janela { background:#ffe9a8; }
  .comodo h3 { margin:0; font-size:16px; letter-spacing:.08em; text-transform:uppercase; }
  .janela { position:absolute; top:12px; right:12px; width:34px; height:44px;
    background:#b9cdd6; border:3px solid #6f5436;
    background-image:linear-gradient(90deg,transparent 46%,#6f5436 46%,#6f5436 54%,transparent 54%),
                     linear-gradient(transparent 46%,#6f5436 46%,#6f5436 54%,transparent 54%); }
  .temp { font-size:30px; margin:16px 0 2px; }
  .detalhe { margin:0; font-size:13.5px; color:#5d4930; line-height:1.5; }
  .selo { margin:8px 0 0; font-size:12.5px; font-weight:bold; color:#b3402a; min-height:16px; }
  .base { height:16px; margin:0 -6px; background:linear-gradient(180deg,#5d4930,#45341f); border-radius:3px; }
  .legenda { color:#e8d9b8; font-size:13px; text-align:center; margin-top:10px; font-style:italic; }
  /* controle de hora: régua de madeira */
  .controle { margin-top:22px; width:min(880px,96vw); background:#f4ead8; border:3px solid #6f5436;
    border-radius:8px; padding:16px 22px; box-shadow:0 10px 26px rgba(0,0,0,.4); }
  .controle .linha { display:flex; align-items:center; gap:16px; flex-wrap:wrap; }
  .relogio { font-size:34px; min-width:104px; }
  input[type=range] { flex:1; min-width:200px; accent-color:#b3402a; height:28px; }
  button { font-family:inherit; font-size:15px; background:#b3402a; color:#fff7e6; border:none;
    border-radius:6px; padding:9px 18px; cursor:pointer; }
  button:hover { background:#97391f; }
  .resumo { margin:12px 0 0; font-size:15px; }
  .alarmes { margin:8px 0 0; padding:0; list-style:none; font-size:14.5px; }
  .alarmes li { padding:5px 10px; margin-top:5px; background:#f8e3d8; border-left:5px solid #b3402a; border-radius:3px; }
  .alarmes li:empty { display:none; }
  footer { color:#c9b48c; font-size:13px; margin-top:20px; text-align:center; }
  code { background:rgba(244,234,216,.14); padding:1px 6px; border-radius:4px; }
</style>
</head>
<body>
  <div class="plaquinha">
    <h1>ARA 904 · Gêmeo Digital</h1>
    <p>` + casa.Nome + `</p>
  </div>
  <p class="aviso">Réplica <strong>de brinquedo</strong>: os sensores são simulados por fórmulas com
  semente fixa, nesta máquina. Nenhum sensor real, nenhum dado ao vivo, nada sai daqui.</p>

  <div class="prancheta">
    <div class="telhado"></div>
    <div class="casa">` + comodos.String() + `</div>
    <div class="base"></div>
    <p class="legenda">maquete em corte — arraste a hora e veja os cômodos acenderem</p>
  </div>

  <div class="controle">
    <div class="linha">
      <span class="relogio" id="relogio">19h00</span>
      <input type="range" id="hora" min="0" max="23" step="1" value="19" aria-label="hora do dia">
      <button id="tocar" type="button">▶ passar o dia</button>
    </div>
    <p class="resumo" id="resumo">carregando o estado da casa…</p>
    <ul class="alarmes" id="alarmes"></ul>
  </div>

  <footer>API local: <code>GET /api/estado?hora=19</code> · <code>GET /api/demo</code> ·
  <code>POST /api/simular</code> · <code>GET /api/health</code></footer>

<script>
const slug = s => s.normalize("NFD").replace(/[\u0300-\u036f]/g,"").toLowerCase();
const slider = document.getElementById("hora");
let tocando = null;

async function mostrar(hora) {
  document.getElementById("relogio").textContent = String(hora).padStart(2,"0") + "h00";
  const r = await fetch("/api/estado?hora=" + hora);
  const d = await r.json();
  for (const l of d.comodos) {
    const el = document.getElementById("c-" + slug(l.comodo));
    if (!el) continue;
    el.classList.toggle("aceso", l.luz_acesa || l.lux > 450);
    el.classList.toggle("ocupado", l.ocupado);
    el.querySelector(".temp").textContent = l.temperatura_c.toFixed(1).replace(".",",") + " °C";
    el.querySelector(".detalhe").innerHTML =
      (l.ocupado ? "ocupado" : "vazio") + " · luz " + (l.luz_acesa ? "acesa" : "apagada") + "<br>" +
      "umidade " + l.umidade_pct.toFixed(1).replace(".",",") + "% · " + Math.round(l.lux) + " lux<br>" +
      "CO₂ " + Math.round(l.co2_ppm) + " ppm · " + Math.round(l.consumo_w) + " W";
    const meus = d.alarmes.filter(a => a.comodo === l.comodo);
    el.querySelector(".selo").textContent = meus.length ? "⚠ " + meus.map(a => a.regra).join(", ") : "";
  }
  document.getElementById("resumo").textContent =
    "consumo da casa às " + String(hora).padStart(2,"0") + "h: " + Math.round(d.consumo_total_w) + " W" +
    " · cômodos ocupados: " + d.comodos.filter(c => c.ocupado).length + " de " + d.comodos.length;
  document.getElementById("alarmes").innerHTML =
    d.alarmes.map(a => "<li>⚠ <strong>" + a.comodo + "</strong> — " + a.detalhe + "</li>").join("");
}
slider.addEventListener("input", () => mostrar(+slider.value));
document.getElementById("tocar").addEventListener("click", ev => {
  if (tocando) { clearInterval(tocando); tocando = null; ev.target.textContent = "▶ passar o dia"; return; }
  ev.target.textContent = "⏸ pausar";
  tocando = setInterval(() => {
    slider.value = (+slider.value + 1) % 24;
    mostrar(+slider.value);
  }, 900);
});
mostrar(19);
</script>
</body>
</html>`
}

func slug(s string) string {
	r := strings.NewReplacer("á", "a", "à", "a", "â", "a", "é", "e", "ê", "e",
		"í", "i", "ó", "o", "ô", "o", "ú", "u", "ç", "c")
	return r.Replace(strings.ToLower(s))
}
