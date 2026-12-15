#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 904 com PIL.

Desenha o mesmo objeto da UI: maquete de casa em corte sobre prancheta,
com os cômodos acendendo conforme a hora. Os valores são os reais da
demo determinística (`./bin/ara904 demo`): consumo por hora do dia,
ocupação da agenda de exemplo/casa.json e, no print (19h), temperatura
e consumo de cada cômodo.
"""
from PIL import Image, ImageDraw, ImageFont

W, H = 820, 460
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"

# grade visual da maquete: (nome, ocupacao [(inicio, fim), ...])
COMODOS = [
    ("Quarto", [(0, 7), (22, 24)]),
    ("Banheiro", [(7, 8), (21, 22)]),
    ("Escritório", [(9, 12), (14, 18)]),
    ("Sala", [(7, 9), (18, 23)]),
    ("Cozinha", [(7, 8), (12, 13), (19, 20)]),
    ("Garagem", [(18, 19)]),
]
# consumo total da casa por hora do dia (W) — saída conferida da demo
CONSUMO_HORA = [391, 394, 385, 392, 398, 389, 381, 2580, 558, 496, 494, 496,
                1764, 244, 511, 489, 515, 497, 671, 2943, 554, 1158, 715, 408]
# estado às 19h (print): nome -> (temperatura °C, consumo W, ocupado)
ESTADO_19H = {
    "Sala": ("25,1 °C", "365 W", True),
    "Cozinha": ("25,4 °C", "2469 W", True),
    "Quarto": ("23,7 °C", "31 W", False),
    "Banheiro": ("23,8 °C", "25 W", False),
    "Escritório": ("23,7 °C", "37 W", False),
    "Garagem": ("21,9 °C", "16 W", False),
}


def fonte(tamanho, negrito=False):
    return ImageFont.truetype(SERIF_B if negrito else SERIF, tamanho)


def ocupado(agenda, hora):
    return any(ini <= hora < fim for ini, fim in agenda)


def aceso(agenda, hora):
    """Luz acesa: ocupado fora do miolo do dia (mesma regra do núcleo,
    simplificada para as horas pares do GIF) ou luz esquecida às 23h."""
    return ocupado(agenda, hora) and (hora < 8 or hora >= 17)


def cena(hora, detalhe_19h=False):
    img = Image.new("RGB", (W, H), (43, 32, 21))  # mesa escura
    d = ImageDraw.Draw(img, "RGBA")
    # plaquinha de latão
    d.rounded_rectangle([250, 14, 570, 58], 6, fill=(201, 164, 79), outline=(138, 109, 42), width=2)
    d.text((410, 36), "ARA 904 · GÊMEO DIGITAL", font=fonte(19, True), fill=(61, 44, 28), anchor="mm")
    # prancheta de madeira
    d.rounded_rectangle([70, 72, 750, 424], 8, fill=(122, 94, 61))
    for y in range(84, 424, 34):
        d.line([78, y, 742, y], fill=(110, 84, 54), width=1)
    # telhado de telhas (triângulo) + janela redonda do sótão
    d.polygon([(410, 92), (700, 176), (120, 176)], fill=(168, 67, 44))
    for y in (112, 130, 148, 164):  # fileiras de telha, estreitando rumo ao topo
        meia = 290 * (y - 92) / 84
        d.line([410 - meia, y, 410 + meia, y], fill=(140, 52, 32), width=2)
        for x in range(int(410 - meia) + 18, int(410 + meia), 36):
            d.line([x, y, x, y + 14], fill=(140, 52, 32), width=1)
    d.ellipse([392, 122, 428, 158], fill=(247, 231, 189), outline=(111, 84, 54), width=4)
    # corpo da casa: 3 x 2 cômodos em corte
    x0, y0, cw, ch = 120, 176, 193, 104
    for i, (nome, agenda) in enumerate(COMODOS):
        cx, cy = x0 + (i % 3) * cw, y0 + (i // 3) * ch
        esta_aceso = aceso(agenda, hora) or (detalhe_19h and ESTADO_19H[nome][2])
        if nome == "Escritório" and hora == 23:
            esta_aceso = True  # luz esquecida (evento plantado)
        fundo = (250, 222, 150) if esta_aceso else (239, 227, 203)
        d.rectangle([cx, cy, cx + cw, cy + ch], fill=fundo, outline=(111, 84, 54), width=4)
        if esta_aceso:
            d.ellipse([cx + cw // 2 - 52, cy + 8, cx + cw // 2 + 52, cy + 74],
                      fill=(255, 240, 190, 130))
        # janela com caixilho
        jx, jy = cx + cw - 46, cy + 12
        d.rectangle([jx, jy, jx + 32, jy + 42],
                    fill=(255, 233, 168) if ocupado(agenda, hora) else (185, 205, 214),
                    outline=(111, 84, 54), width=3)
        d.line([jx + 16, jy, jx + 16, jy + 42], fill=(111, 84, 54), width=2)
        d.line([jx, jy + 21, jx + 32, jy + 21], fill=(111, 84, 54), width=2)
        d.text((cx + 12, cy + 10), nome.upper(), font=fonte(14, True), fill=(61, 44, 28))
        if detalhe_19h:
            temp, consumo, ocup = ESTADO_19H[nome]
            d.text((cx + 12, cy + 36), temp, font=fonte(24, True), fill=(61, 44, 28))
            d.text((cx + 12, cy + 72), ("ocupado · " if ocup else "vazio · ") + consumo,
                   font=fonte(14), fill=(93, 73, 48))
            if nome == "Cozinha":
                d.text((cx + 12, cy + 86), "» alarme: consumo alto", font=fonte(13, True), fill=(179, 64, 42))
        else:
            estado = "ocupado" if ocupado(agenda, hora) else "vazio"
            if nome == "Escritório" and hora == 23:
                estado = "luz esquecida!"
            d.text((cx + 12, cy + 44), estado, font=fonte(16), fill=(93, 73, 48))
            d.ellipse([cx + 12, cy + 74, cx + 26, cy + 88],
                      fill=(255, 190, 60) if esta_aceso else (190, 175, 150),
                      outline=(111, 84, 54), width=2)
    # base da maquete
    d.rectangle([112, 384, 708, 400], fill=(69, 52, 31))
    # relógio + consumo da hora (valores reais da demo)
    d.text((410, 438), f"{hora:02d}h00 · casa consumindo {CONSUMO_HORA[hora]} W"
           + (" · pico do dia" if hora == 19 else ""),
           font=fonte(17, True), fill=(232, 217, 184), anchor="mm")
    return img


def main():
    print_img = cena(19, detalhe_19h=True)
    print_img.save("assets/print.png")
    # GIF: 12 quadros, horas pares do dia + 23h (luz esquecida) no fim
    horas = list(range(0, 24, 2)) + [23]
    quadros = [cena(h) for h in horas]
    quadros[0].save("assets/demo.gif", save_all=True, append_images=quadros[1:],
                    duration=650, loop=0)
    print(f"print.png e demo.gif ({len(quadros)} quadros) gerados em assets/")


if __name__ == "__main__":
    main()
