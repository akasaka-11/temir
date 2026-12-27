"""Joins the rendered frames into a looping GIF: up 1-5, down 5-1.

Usage: python -I make-gif.py <output.gif> <exercise> [<exercise> ...]   (several are placed side by side)
"""
import sys
from PIL import Image

ORDER = [(1, 450), (2, 120), (3, 120), (4, 120), (5, 450), (4, 180), (3, 180), (2, 180)]
output, names = sys.argv[1], sys.argv[2:]
size = 600 if len(names) == 1 else 420
frames = []
for number, _ in ORDER:
    sheet = Image.new("L", (size * len(names), size), 21)
    for i, name in enumerate(names):
        frame = Image.open(f"out/{name}-{number}.png").convert("L").resize((size, size), Image.LANCZOS)
        sheet.paste(frame, (i * size, 0))
    frames.append(sheet.quantize(32))
frames[0].save(output, save_all=True, append_images=frames[1:], duration=[ms for _, ms in ORDER], loop=0)
