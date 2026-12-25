import io
import json
import sys
from pathlib import Path

from fontTools.ttLib import TTFont
from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "internal" / "overlay" / "glyphs"
SCALES = {"100": 1.0, "125": 1.25, "150": 1.5, "200": 2.0}
STYLES = {
    "title": ("geist.woff2", 17, 650),
    "label": ("geist.woff2", 14, 450),
    "value": ("geist-mono.woff2", 14, 550),
    "lead": ("geist-mono.woff2", 17, 650),
    "huge": ("geist-mono.woff2", 34, 650),
}
CHARS = [chr(c) for c in range(0x20, 0x7F)] + [chr(c) for c in range(0xA1, 0x100) if c != 0xAD] + ["…", "—", "™"]
WIDTH = 1024
PAD = 1


def ttf(name):
    font = TTFont(ROOT / "web" / "fonts" / name)
    font.flavor = None
    data = io.BytesIO()
    font.save(data)
    return data.getvalue(), set(font.getBestCmap())


def build(scale, fonts):
    glyphs, metrics = [], {}
    for style, (name, size, weight) in STYLES.items():
        data, cmap = fonts[name]
        font = ImageFont.truetype(io.BytesIO(data), size * scale, layout_engine=ImageFont.Layout.BASIC)
        font.set_variation_by_axes([weight])
        ascent = round(-font.getbbox("H", anchor="ls")[1])
        metrics[style] = {"cap": ascent, "glyphs": {}}
        for ch in CHARS:
            if ord(ch) not in cmap:
                continue
            x0, y0, x1, y1 = (int(v) for v in font.getbbox(ch, anchor="ls"))
            w, h = max(0, x1 - x0), max(0, y1 - y0)
            image = Image.new("L", (max(1, w), max(1, h)))
            ImageDraw.Draw(image).text((-x0, -y0), ch, font=font, fill=255, anchor="ls")
            glyphs.append((style, ch, image, w, h, x0, y0, round(font.getlength(ch))))
    x = y = row = 0
    placed = []
    for style, ch, image, w, h, ox, oy, advance in sorted(glyphs, key=lambda g: (-g[4], g[0], g[1])):
        if x + w + PAD > WIDTH:
            x, y, row = 0, y + row + PAD, 0
        placed.append((image, x, y, w, h))
        metrics[style]["glyphs"][str(ord(ch))] = [x, y, w, h, ox, oy, advance]
        x += w + PAD
        row = max(row, h)
    atlas = Image.new("L", (WIDTH, y + row))
    for image, gx, gy, w, h in placed:
        if w and h:
            atlas.paste(image, (gx, gy))
    return atlas, metrics


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    fonts = {name: ttf(name) for name, _, _ in STYLES.values()}
    for label, scale in SCALES.items():
        atlas, metrics = build(scale, fonts)
        atlas.save(OUT / f"{label}.png", optimize=True)
        (OUT / f"{label}.json").write_text(json.dumps(metrics, sort_keys=True, separators=(",", ":")) + "\n")
        print(label, atlas.size)


if __name__ == "__main__":
    sys.exit(main())
