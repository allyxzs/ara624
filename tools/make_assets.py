#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): a mesa de triagem
postal do ARA 624, com os valores reais da demo (4 mensagens, 7 anexos,
367 bytes, 1 duplicado). O envelope desliza para o escaninho no GIF."""
import math
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
FONTE = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
FONTE_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
W, H = 820, 460
ESCANINHOS = [("Documentos", 3, "#b3543f"), ("Planilhas", 1, "#3f7d4e"),
              ("Imagens", 1, "#3f6391"), ("Compactados", 1, "#7a5c2e"),
              ("Áudio", 1, "#6b4e8e"), ("Duplicados", 1, "#8e2f22")]


def fonte(tamanho, bold=False):
    return ImageFont.truetype(FONTE_B if bold else FONTE, tamanho)


def envelope(d, x, y, rot, remetente, assunto):
    img = Image.new("RGBA", (240, 150), (0, 0, 0, 0))
    e = ImageDraw.Draw(img)
    e.rounded_rectangle([2, 2, 238, 148], 6, fill="#f7ecd2", outline="#c9ab7c", width=3)
    e.line([2, 6, 120, 84], fill="#dcc294", width=3)
    e.line([238, 6, 120, 84], fill="#dcc294", width=3)
    e.rectangle([188, 14, 226, 60], fill="#b3543f", outline="#fdf3dd", width=2)
    e.text((207, 37), "624", font=fonte(15, True), fill="#fdf3dd", anchor="mm")
    e.text((16, 66), remetente, font=fonte(16, True), fill="#3d2a18")
    e.text((16, 92), assunto, font=fonte(14), fill="#7a5c40")
    return img.rotate(rot, expand=True, resample=Image.BICUBIC), (x, y)


def cena(t):
    """t em [0,1]: progresso do envelope a caminho do escaninho."""
    img = Image.new("RGB", (W, H), "#7d512c")
    d = ImageDraw.Draw(img)
    for x in range(0, W, 92):  # tábuas da mesa
        d.line([x, 0, x, H], fill="#6e4625", width=3)
    d.text((36, 30), "ARA 624 · Extrator de Anexos", font=fonte(31, True), fill="#fdf3dd")
    d.text((36, 70), "mesa de triagem postal — 4 mensagens · 7 anexos · 367 bytes · 1 duplicado",
           font=fonte(16), fill="#f0dcba")
    # pilha de envelopes
    for i, (rem, ass) in enumerate([("marina@exemplo.com", "Relatorio de dezembro"),
                                    ("joao@exemplo.com", "Foto e copia"),
                                    ("equipe@exemplo.com", "Backup e notas")]):
        env, pos = envelope(d, 36 + i * 10, 130 + i * 52, -3 + i * 3, rem, ass)
        img.paste(env, pos, env)
    # envelope em trânsito
    ex = int(120 + t * 330)
    ey = int(330 - math.sin(t * math.pi) * 90)
    env, _ = envelope(d, ex, ey, -8 + t * 8, "anexo triado", "relatorio-dezembro.pdf")
    img.paste(env, (ex, ey), env)
    # abridor de cartas
    d.polygon([(300, 400), (430, 320), (470, 306), (442, 344), (340, 416)], fill="#c8ccd2", outline="#7d838c")
    d.ellipse([292, 388, 344, 420], fill="#6e4625")
    # móvel de escaninhos
    d.rounded_rectangle([520, 110, 788, 430], 8, fill="#54331a")
    for i, (nome, conta, cor) in enumerate(ESCANINHOS):
        cx = 536 + (i % 2) * 128
        cy = 126 + (i // 2) * 102
        d.rounded_rectangle([cx, cy, cx + 116, cy + 90], 4, fill="#3d2612", outline="#8a5a33", width=2)
        d.rectangle([cx + 10, cy + 10, cx + 106, cy + 34], fill="#f7ecd2")
        d.text((cx + 58, cy + 22), nome, font=fonte(13, True), fill="#3d2a18", anchor="mm")
        d.ellipse([cx + 40, cy + 44, cx + 76, cy + 80], fill=cor)
        d.text((cx + 58, cy + 62), str(conta), font=fonte(20, True), fill="#fdf3dd", anchor="mm")
    return img


def main():
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    cena(0.55).save(assets / "print.png")
    quadros = [cena(i / 11) for i in range(12)]
    quadros[0].save(assets / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=130, loop=0)
    print("assets gerados: print.png, demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
