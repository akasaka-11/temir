"""Joins the rendered frames into a looping GIF: up 1-5, down 5-1.
Cyclic exercises (running, cycling; marked by out/<name>.loop) simply repeat 1-5.

Usage: python -I make-gif.py <output.gif> <exercise> [<exercise> ...]   (several are placed side by side)
"""
import os
import sys
from PIL import Image

ORDER = [(1, 450), (2, 120), (3, 120), (4, 120), (5, 450), (4, 180), (3, 180), (2, 180)]
LOOP = [(n, 130) for n in range(1, 6)]
output, names = sys.argv[1], sys.argv[2:]
cyclic = [os.path.exists(f"out/{name}.loop") for name in names]
if any(cyclic) != all(cyclic):
    sys.exit("Cyclic and up-and-down exercises need separate GIFs")
order = LOOP if all(cyclic) else ORDER
size = 600 if len(names) == 1 else 420
frames = []
for number, _ in order:
    sheet = Image.new("RGB", (size * len(names), size), (21, 21, 21))
    for i, name in enumerate(names):
        frame = Image.open(f"out/{name}-{number}.png").convert("RGB").resize((size, size), Image.LANCZOS)
        sheet.paste(frame, (i * size, 0))
    frames.append(sheet.quantize(96))
frames[0].save(output, save_all=True, append_images=frames[1:], duration=[ms for _, ms in order], loop=0)
