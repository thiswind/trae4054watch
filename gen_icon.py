#!/usr/bin/env python3
"""生成 App 图标 icon.png（1024x1024，圆角深色底 + T4054 字样）"""
from PIL import Image, ImageDraw, ImageFont

S = 1024
img = Image.new("RGBA", (S, S), (0, 0, 0, 0))
d = ImageDraw.Draw(img)

# 圆角底
r = 180
d.rounded_rectangle([0, 0, S - 1, S - 1], radius=r, fill=(22, 30, 46, 255))
# 顶部亮色条
d.rounded_rectangle([0, 0, S - 1, 300], radius=r, fill=(30, 64, 175, 255))
d.rectangle([0, 150, S - 1, 300], fill=(30, 64, 175, 255))

# 文案
font_paths = [
    "/System/Library/Fonts/Supplemental/Arial Bold.ttf",
    "/System/Library/Fonts/Helvetica.ttc",
]
font_big = font_small = None
for p in font_paths:
    try:
        font_big = ImageFont.truetype(p, 300)
        font_small = ImageFont.truetype(p, 120)
        break
    except Exception:
        continue
if font_big is None:
    font_big = ImageFont.load_default()
    font_small = font_big

def center(text, y, font, fill):
    bbox = d.textbbox((0, 0), text, font=font)
    w = bbox[2] - bbox[0]
    d.text(((S - w) / 2 - bbox[0], y), text, font=font, fill=fill)

center("4054", 360, font_big, (255, 255, 255, 255))
center("TRAE WATCH", 760, font_small, (147, 197, 253, 255))

img.save("icon.png")
print("已生成 icon.png")
