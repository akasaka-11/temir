"""Large review sheet: all five final frames of each exercise, one exercise per row.

Usage: python -I review.py <output.png> <cell px> <exercise> [<exercise> ...]
"""
import sys
from PIL import Image, ImageDraw

output, cell, names = sys.argv[1], int(sys.argv[2]), sys.argv[3:]
sheet = Image.new("L", (cell * 5, cell * len(names)), 21)
draw = ImageDraw.Draw(sheet)
for row, name in enumerate(names):
    for n in range(5):
        frame = Image.open(f"out/{name}-{n + 1}.png").convert("L").resize((cell, cell), Image.LANCZOS)
        sheet.paste(frame, (n * cell, row * cell))
    draw.text((6, row * cell + 4), name, fill=255)
sheet.save(output)
