#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#a78bfa"; ACCENT2 = "#f472b6"; BG = "#120826"; TITLE = 'ARA 1724 · Tennis Serve Lab'; SUB = 'Service box targets'; CARDS = [('FIRST SERVE IN', '70%'), ('AVG SPEED IN', '170 km/h'), ('FASTEST', '191 km/h')]; HERO = "targets"
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))
def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), hx(BG)); d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        f = y / H; d.line([(0, y), (W, y)], fill=tuple(int(hx(BG)[i] + 26 * f) for i in range(3)))
    d.ellipse([-200, -240, 440, 300], fill=hx(ACCENT) + (52,))
    d.ellipse([840, 430, 1380, 920], fill=hx(ACCENT2) + (42,))
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((72, 50), TITLE, font=font(25, True), fill=(240, 248, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(8, 12, 16) if i == 0 else (225, 240, 250))
    d.text((52, 118), SUB, font=font(30, True), fill=(242, 250, 255))
    d.rounded_rectangle([48, 180, 700, 690], 32, fill=(255, 255, 255, 15), outline=hx(ACCENT) + (140,), width=2)
    hero(d, t)
    for i, (lab, val) in enumerate(CARDS):
        y = 180 + i * 132
        d.rounded_rectangle([732, y, 1152, y + 112], 28, fill=(255, 255, 255, 17), outline=(255, 255, 255, 45))
        d.text((762, y + 18), lab, font=font(19, True), fill=hx(ACCENT))
        d.text((762, y + 48), val, font=font(38, True), fill=(255, 255, 255))
    d.rounded_rectangle([732, 576, 1152, 690], 28, fill=hx(ACCENT) + (36,), outline=hx(ACCENT) + (150,))
    d.text((762, 600), "127.0.0.1 · EN / PT / ES", font=font(23, True), fill=(240, 250, 255))
    d.text((762, 640), "local · private · offline", font=font(20), fill=(205, 225, 240))
    return img
def hero(d, t):
    # two service boxes with target rings
    d.rounded_rectangle([110, 250, 640, 640], 18, fill=(167, 139, 250, 34), outline=(245, 240, 255, 230), width=5)
    d.line([(375, 250), (375, 640)], fill=(245, 240, 255, 220), width=4)
    d.line([(110, 445), (640, 445)], fill=(245, 240, 255, 220), width=4)
    d.rectangle([110, 428, 640, 462], fill=(0, 0, 0, 110))
    for cx, lab in [(190, "WIDE"), (375, "BODY"), (560, "T")]:
        for r in (58, 36):
            d.ellipse([cx - r, 348 - r, cx + r, 348 + r], outline=hx(ACCENT) + (235,), width=5)
        d.ellipse([cx - 13, 335, cx + 13, 361], fill=hx(ACCENT2))
        d.text((cx - 30, 268), lab, font=font(22, True), fill=(196, 181, 232))
    bx = 240 + int(240 * t); by = 560 - int(60 * math.sin(t * 3.14))
    d.ellipse([bx - 20, by - 20, bx + 20, by + 20], fill=(217, 249, 157), outline=(54, 83, 20), width=4)
    d.text((150, 580), "DEUCE", font=font(24, True), fill=(196, 181, 232))
    d.text((500, 580), "AD", font=font(24, True), fill=(196, 181, 232))

def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
if __name__ == "__main__": main()
