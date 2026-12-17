#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the dark turquoise recruitment panel UI: fill-rate donut hero,
KPI cards and per-role progress bars with the fixed demo numbers.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = (45, 212, 191)
ACCENT2 = (94, 234, 212)
AMBER = (251, 191, 36)
ROSE = (251, 113, 133)


def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    path = "/usr/share/fonts/truetype/dejavu/" + name
    if os.path.exists(path):
        return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (4, 21, 26))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(4 + int(6 * y / H), 21 + int(14 * y / H), 26 + int(12 * y / H)))
    d.ellipse([-200, -240, 420, 320], fill=ACCENT + (48,))
    d.ellipse([840, 430, 1380, 920], fill=(13, 148, 136) + (42,))
    # top bar pills
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 16), outline=ACCENT + (90,))
    d.text((72, 50), "ARA 1272 · Recruitment Panel", font=font(26, True), fill=(230, 255, 249))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=ACCENT if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(3, 33, 28) if i == 0 else (210, 245, 236))
    d.text((52, 116), "Fill rate · time to hire vs target", font=font(30, True), fill=(240, 255, 251))
    # hero donut panel
    d.rounded_rectangle([48, 176, 520, 700], 32, fill=(255, 255, 255, 14), outline=ACCENT + (70,), width=2)
    cx, cy, r = 284, 408, 150
    frac = 0.606 * (0.25 + 0.75 * t)
    d.arc([cx - r, cy - r, cx + r, cy + r], 0, 360, fill=(18, 60, 58), width=42)
    d.arc([cx - r, cy - r, cx + r, cy + r], -90, -90 + 360 * frac, fill=ACCENT, width=42)
    d.text((cx - 88, cy - 42), "60.6%", font=font(64, True), fill=(255, 255, 255))
    d.text((cx - 62, cy + 34), "FILL RATE", font=font(20, True), fill=ACCENT2)
    d.text((120, 612), "20 filled · 13 still open", font=font(26, True), fill=(220, 250, 242))
    # KPI cards right
    cards = [("AVG TIME TO HIRE", "32.5 days"), ("TARGET", "30.1 days (+2.4)"),
             ("LATE ROLES", "3"), ("CANDIDATES / OPEN", "68.7")]
    for i, (lab, val) in enumerate(cards):
        x = 552 + (i % 2) * 308
        y = 176 + (i // 2) * 136
        d.rounded_rectangle([x, y, x + 292, y + 120], 28, fill=(255, 255, 255, 16), outline=ACCENT + (55,))
        d.text((x + 26, y + 18), lab, font=font(18, True), fill=ACCENT2)
        d.text((x + 26, y + 50), val, font=font(36, True), fill=(255, 255, 255))
    # role bars
    roles = [("Data Analyst", 0.25, AMBER, "1/4 · 58d/40d"),
             ("Engineering Manager", 0.0, AMBER, "0/2 · 67d/50d"),
             ("Backend Engineer", 0.67, AMBER, "4/6 · 41d/35d"),
             ("Support Specialist", 0.70, ACCENT, "7/10 · 19d/21d")]
    for i, (name, f, col, lab) in enumerate(roles):
        y = 470 + i * 56
        d.text((552, y), name, font=font(20, True), fill=(220, 250, 242))
        d.rounded_rectangle([552, y + 28, 952, y + 44], 8, fill=(255, 255, 255, 28))
        w = 400 * f * (0.3 + 0.7 * t)
        if w > 4:
            d.rounded_rectangle([552, y + 28, 552 + w, y + 44], 8, fill=col)
        d.text((968, y + 18), lab, font=font(19, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
