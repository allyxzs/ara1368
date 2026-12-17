#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL) mirroring the real UI:
dark premium dashboard, bonfire-orange celebration map with clickable nodes."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(ROOT, "assets")

BG = (20, 11, 5)
CARD = (43, 24, 11)
LINE = (249, 115, 22)
AMBER = (251, 191, 36)
TEXT = (255, 247, 237)
MUTED = (253, 186, 116)
GREY = (120, 113, 108)

# Fictional demo festivals: (name, degree)
FESTIVALS = [
    ("Emberfall Gathering", 6), ("River Lantern Night", 3),
    ("Harvest Moon Fair", 4), ("Masked Street Parade", 5),
    ("Boat Blessing Day", 3), ("Sweet Corn Festival", 3),
    ("Drum Circle Solstice", 4), ("Kite Hill Celebration", 0),
]
EDGES = [(0, 1), (0, 2), (0, 3), (0, 4), (0, 5), (0, 6), (1, 3), (1, 4),
         (2, 3), (2, 5), (2, 6), (3, 4), (3, 6), (5, 6)]


def font(size, bold=False):
    names = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for path in names:
        if os.path.exists(path):
            return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def positions(cx, cy, scale):
    pts = []
    n = len(FESTIVALS)
    for i in range(n):
        ang = i * 2.39996
        dist = 185 * math.sqrt((i + 0.5) / n) * scale
        pts.append((cx + dist * 1.72 * math.cos(ang), cy + dist * 1.22 * math.sin(ang)))
    return pts


def draw_map(d, cx, cy, scale, highlight=(), pulse=0):
    pts = positions(cx, cy, scale)
    for r in (105, 185, 248):
        rr = r * scale
        d.ellipse([cx - rr * 1.35, cy - rr, cx + rr * 1.35, cy + rr],
                  outline=(90, 48, 18), width=1)
    for a, b in EDGES:
        hot = a in highlight and b in highlight
        d.line([pts[a], pts[b]], fill=AMBER if hot else (146, 64, 14),
               width=4 if hot else 2)
    for i, ((name, deg), (x, y)) in enumerate(zip(FESTIVALS, pts)):
        r = (13 + deg * 2.4) * scale
        fill = GREY if deg == 0 else (AMBER if deg == 6 else LINE)
        if i in highlight:
            d.ellipse([x - r - 8 - pulse, y - r - 8 - pulse,
                       x + r + 8 + pulse, y + r + 8 + pulse],
                      outline=AMBER, width=3)
        d.ellipse([x - r, y - r, x + r, y + r], fill=fill, outline=(255, 237, 213), width=2)
        d.text((x, y), str(deg), font=font(max(11, int(14 * scale)), True),
               fill=(67, 20, 7), anchor="mm")
        d.text((x, y + r + 12 * scale), name, font=font(max(10, int(13 * scale)), True),
               fill=TEXT, anchor="mm")


def make_print():
    img = Image.new("RGB", (1200, 675), BG)
    d = ImageDraw.Draw(img)
    d.ellipse([-220, -260, 520, 240], fill=(60, 28, 8))
    d.text((48, 34), "ARA 1368", font=font(20, True), fill=MUTED)
    d.text((48, 66), "Popular Festival Explorer", font=font(44, True), fill=TEXT)
    d.text((48, 122), "A local celebration map — lines are shared traits.",
           font=font(20), fill=MUTED)
    d.rounded_rectangle([48, 158, 470, 190], 16, outline=AMBER, width=2)
    d.text((64, 165), "Demo data is fictional · 2026-12-17", font=font(16, True), fill=(253, 230, 138))
    d.rounded_rectangle([40, 214, 820, 640], 26, fill=CARD, outline=(120, 66, 20), width=2)
    draw_map(d, 430, 427, 0.82, highlight=(1, 0, 6))
    kpis = [("8", "FESTIVALS"), ("14", "CONNECTIONS"), ("2", "GROUPS"), ("6", "HUB DEGREE")]
    for i, (value, label) in enumerate(kpis):
        x = 848 + (i % 2) * 158
        y = 214 + (i // 2) * 118
        d.rounded_rectangle([x, y, x + 146, y + 104], 20, fill=CARD, outline=(120, 66, 20), width=2)
        d.text((x + 18, y + 14), value, font=font(38, True), fill=MUTED)
        d.text((x + 18, y + 64), label, font=font(13, True), fill=TEXT)
    d.rounded_rectangle([848, 458, 1154, 640], 20, fill=CARD, outline=(120, 66, 20), width=2)
    d.text((868, 476), "Most connected", font=font(16, True), fill=MUTED)
    d.text((868, 502), "Emberfall Gathering", font=font(21, True), fill=(253, 230, 138))
    d.text((868, 542), "Path: River Lantern Night", font=font(16), fill=TEXT)
    d.text((868, 568), "→ Emberfall Gathering", font=font(16), fill=TEXT)
    d.text((868, 594), "→ Drum Circle Solstice", font=font(16), fill=TEXT)
    img.save(os.path.join(ASSETS, "print.png"))


def make_gif():
    frames = []
    path = [(1,), (1, 0), (1, 0, 6), (1, 0, 6), (0,), ()]
    for step, highlight in enumerate(path):
        img = Image.new("RGB", (880, 520), BG)
        d = ImageDraw.Draw(img)
        d.text((36, 26), "ARA 1368 — Celebration Map", font=font(30, True), fill=TEXT)
        d.text((36, 66), "Fictional demo · click a node · shortest path lights up",
               font=font(17), fill=MUTED)
        d.rounded_rectangle([30, 104, 850, 492], 24, fill=CARD, outline=(120, 66, 20), width=2)
        draw_map(d, 440, 298, 0.72, highlight=highlight, pulse=(step % 2) * 3)
        frames.append(img)
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=650, loop=0)


if __name__ == "__main__":
    os.makedirs(ASSETS, exist_ok=True)
    make_print()
    make_gif()
    print("wrote assets/print.png and assets/demo.gif")
