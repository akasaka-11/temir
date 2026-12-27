"""Contact sheet for reviewing drafts. Usage: python -I sheet.py <output.png> <cell px> <exercise> ..."""
import sys
from PIL import Image, ImageDraw

out, cell, names = sys.argv[1], int(sys.argv[2]), sys.argv[3:]
rows = (len(names) + 1) // 2
sheet = Image.new("RGB", (cell * 6, rows * cell), (21, 21, 21))
for k, name in enumerate(names):
    for j, i in enumerate((1, 3, 5)):
        x, y = (k % 2 * 3 + j) * cell, k // 2 * cell
        sheet.paste(Image.open(f"out/{name}-{i}.png").resize((cell, cell), Image.LANCZOS), (x, y))
    ImageDraw.Draw(sheet).text((k % 2 * 3 * cell + 6, k // 2 * cell + 6), name, fill=(255, 210, 0))
sheet.save(out)
