"""Builds one self-contained page with every animation, grouped by muscle, to look them all through.

Usage: python gallery.py <output.html> [cell px]
Names come from the app's Russian translations, groups from its list of built-in exercises.
"""
import base64
import io
import json
import os
import re
import sys
from concurrent.futures import ThreadPoolExecutor
from html import escape
from PIL import Image

APP = "../../src"
UP_DOWN = [(1, 450), (2, 120), (3, 120), (4, 120), (5, 450), (4, 180), (3, 180), (2, 180)]
CYCLE = [(n, 130) for n in range(1, 6)]
output, cell = sys.argv[1], int(sys.argv[2]) if len(sys.argv) > 2 else 300

seed = open(f"{APP}/db/seed/exercises.ts", encoding="utf-8").read()
listed = re.findall(r"nameKey: '(\w+)', muscleGroup: '(\w+)'", seed)
ru = json.load(open(f"{APP}/locales/ru.json", encoding="utf-8"))


def animation(name):
    order = CYCLE if os.path.exists(f"out/{name}.loop") else UP_DOWN
    frames = [Image.open(f"out/{name}-{n}.png").convert("RGB").resize((cell, cell), Image.LANCZOS).quantize(48) for n, _ in order]
    data = io.BytesIO()
    frames[0].save(data, "GIF", save_all=True, append_images=frames[1:], duration=[ms for _, ms in order], loop=0)
    return base64.b64encode(data.getvalue()).decode()


with ThreadPoolExecutor(6) as pool:
    images = dict(zip([n for n, _ in listed], pool.map(animation, [n for n, _ in listed])))

groups = {}
for name, group in listed:
    groups.setdefault(group, []).append(name)
page = ["""<!doctype html><html lang="ru"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Анимации Temir</title><style>
body{background:#151515;color:#fff;font:16px system-ui;margin:0 auto;padding:16px;max-width:1300px}
h2{margin:32px 0 8px}section{display:grid;grid-template-columns:repeat(auto-fill,minmax(220px,1fr));gap:12px}
figure{margin:0}img{width:100%;display:block}figcaption{text-align:center;color:#bbb;padding:4px}</style>"""]
page.append(f"<h1>Анимации: {len(listed)}</h1>")
for group, names in groups.items():
    page.append(f"<h2>{escape(ru['muscleGroups'][group])}</h2><section>")
    for name in names:
        title = escape(ru["exerciseNames"][name])
        page.append(f'<figure><img loading="lazy" alt="{title}" src="data:image/gif;base64,{images[name]}"><figcaption>{title}</figcaption></figure>')
    page.append("</section>")
open(output, "w", encoding="utf-8").write("\n".join(page))
print(len(listed), "animations,", os.path.getsize(output) // 1024, "KB")
