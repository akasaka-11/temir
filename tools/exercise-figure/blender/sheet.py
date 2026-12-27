import sys; from PIL import Image, ImageDraw
out,frames,cols,*names=sys.argv[1:]; cols=int(cols); T=[(n,f) for n in names for f in frames.split(',')]; W=400
o=Image.new('RGB',(W*cols,W*-(-len(T)//cols)),(21,21,21)); d=ImageDraw.Draw(o)
import os
for k,(n,f) in enumerate(T):
    if not os.path.exists(f'shots/{n}-{f}.png'): print('missing',n,f); continue
    i=Image.open(f'shots/{n}-{f}.png').convert('RGBA').resize((W,W),Image.LANCZOS); o.paste(i,(k%cols*W,k//cols*W),i); d.text((k%cols*W+6,k//cols*W+4),f'{n} {f}',fill=(200,200,90))
o.save(out)
