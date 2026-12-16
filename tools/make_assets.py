#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
REAL de `./bin/ara992 demo` — cenários e fatias parseados na hora.
Cena: observatório com cúpula, luneta e cartas de cenários.
Simulação rotulada, como no resto do agente."""
import math
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    return ImageFont.truetype(FD + nome, tam)


SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)  # noqa: E731
SERIF = lambda t: fonte("DejaVuSerif.ttf", t)  # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)  # noqa: E731


def ler_demo():
    saida = subprocess.run([str(RAIZ / "bin" / "ara992"), "demo"],
                           capture_output=True, text=True, check=True,
                           cwd=RAIZ).stdout
    cenarios = re.findall(r"^  \d+\. (.+?) — ([\d,]+)% dos pontos", saida, re.M)
    if len(cenarios) < 4:
        sys.exit("demo inesperada: sem cenários")
    return cenarios[:4]


def estrela(d, cx, cy, r, cor=(232, 201, 106)):
    pontos = []
    for i in range(8):
        ang = math.pi / 4 * i - math.pi / 2
        raio = r if i % 2 == 0 else r * 0.38
        pontos.append((cx + raio * math.cos(ang), cy + raio * math.sin(ang)))
    d.polygon(pontos, fill=cor)


def cena(cenarios, revelar=1.0, piscar=0):
    img = Image.new("RGB", (L, A), (35, 32, 56))
    d = ImageDraw.Draw(img, "RGBA")
    # céu estrelado determinístico
    for i in range(70):
        x = (i * 173 + 41) % L
        y = (i * 97 + 23) % 300
        r = 1 + (i % 3) * 0.7
        if i % 9 == piscar % 9:
            estrela(d, x, y, 7)
        else:
            d.ellipse([x - r, y - r, x + r, y + r], fill=(244, 236, 217))
    d.ellipse([716, 30, 762, 76], fill=(244, 236, 217))
    d.ellipse([702, 24, 744, 68], fill=(35, 32, 56))
    d.text((32, 22), "ARA 992 · Observatório de Futuros", font=SERIF_B(25),
           fill=(244, 236, 217))
    d.text((32, 56), "Futurologia — simulação rotulada, sinais fictícios",
           font=SERIF_I(14), fill=(185, 179, 217))
    # cúpula do observatório
    d.pieslice([70, 150, 390, 470], 180, 360, fill=(55, 49, 92),
               outline=(138, 132, 173), width=3)
    d.rectangle([70, 310, 390, 430], fill=(55, 49, 92),
                outline=(138, 132, 173), width=3)
    d.polygon([(218, 158), (292, 196), (252, 262), (218, 214)],
              fill=(35, 32, 56))
    # luneta apontada para os sinais
    d.line([226, 286, 330, 182], fill=(201, 138, 45), width=26)
    d.line([226, 286, 330, 182], fill=(217, 156, 61), width=16)
    d.ellipse([318, 166, 352, 200], fill=(169, 118, 63),
              outline=(122, 84, 16), width=3)
    d.ellipse([328, 176, 344, 192], fill=(185, 217, 232))
    d.line([226, 292, 176, 430], fill=(138, 132, 173), width=7)
    d.line([226, 292, 276, 430], fill=(138, 132, 173), width=7)
    d.rounded_rectangle([202, 356, 250, 430], radius=22, fill=(23, 20, 42),
                        outline=(138, 132, 173), width=2)
    d.ellipse([238, 392, 245, 399], fill=(232, 201, 106))
    # cartas de cenários sobre a mesa
    posicoes = [(448, 104), (618, 104), (448, 252), (618, 252)]
    for i, ((nome, fatia), (x, y)) in enumerate(zip(cenarios, posicoes)):
        if i / 4 >= revelar:
            continue
        valor = float(fatia.replace(",", "."))
        destaque = i == 0
        d.rounded_rectangle([x, y, x + 158, y + 132], radius=8,
                            fill=(255, 250, 240),
                            outline=(201, 138, 45) if destaque else (138, 132, 173),
                            width=4 if destaque else 2)
        palavras = nome.split()
        linha, linhas = "", []
        for palavra in palavras:
            if d.textlength(linha + " " + palavra, font=SERIF_B(15)) > 132:
                linhas.append(linha)
                linha = palavra
            else:
                linha = (linha + " " + palavra).strip()
        linhas.append(linha)
        ty = y + 12
        for linha in linhas:
            d.text((x + 12, ty), linha, font=SERIF_B(15), fill=(51, 48, 77))
            ty += 19
        d.text((x + 12, ty + 2), fatia + "%", font=SERIF_B(20), fill=(51, 48, 77))
        d.rectangle([x + 12, y + 104, x + 146, y + 114], fill=(226, 217, 194))
        d.rectangle([x + 12, y + 104, x + 12 + 134 * valor / 100, y + 114],
                    fill=(201, 138, 45))
    d.text((448, 404), "fatias dos pontos inventados — não probabilidades",
           font=SERIF_I(13), fill=(185, 179, 217))
    return img


def main():
    cenarios = ler_demo()
    cena(cenarios).save(RAIZ / "assets" / "print.png")
    quadros = [cena(cenarios, revelar=p / 4, piscar=p) for p in range(0, 5)]
    quadros += [cena(cenarios, piscar=p) for p in (5, 6)]
    quadros += [quadros[-1]] * 3
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=460, loop=0)
    print("assets/print.png e assets/demo.gif gerados")


if __name__ == "__main__":
    main()
