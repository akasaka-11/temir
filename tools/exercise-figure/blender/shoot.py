"""Renders posed exercises. Args: gendir poses.json posed out size samples name..."""
import sys, os, math, json; sys.path.insert(0,sys.argv[sys.argv.index('--')+1])
from studio import *; import gear
_,PJ,PO,OUT,SIZE,SAMP,*names=sys.argv[sys.argv.index('--')+1:]; REG=['upperChest','lowerChest','frontDelts','sideDelts','rearDelts','biceps','triceps','forearms','abs','obliques','upperTraps','midBack','lats','lowerBack','glutes','quads','adductors','hamstrings','calves']
A=json.load(open(PJ)); MU=json.load(open(os.path.dirname(PJ)+'/muscles.json'))['exercises']; st=dict(np.load(PO+'/_static.npz')); only=os.environ.get('FRAMES')
sc=reset(); C=clay(); cloth=clay('cloth',.75); rubber=clay('rubber',.45); steel=clay('steel',.32); rig,piv,cam=stage(sc,1.25); steel.node_tree.nodes['Principled BSDF'].inputs['Metallic'].default_value=.55
sc.render.resolution_x=sc.render.resolution_y=int(SIZE); sc.cycles.samples=int(SAMP)
def heat(name,h,left):
    w=MU[name]; k=np.zeros(len(h)); 
    a=sum((h[:,REG.index(m)] for m in w['main']),np.zeros(len(h))); b=sum((h[:,REG.index(m)] for m in w['help']),np.zeros(len(h))); k=np.clip(a+.42*np.minimum(b,1-np.minimum(a,1)),0,1)
    sd=A[name]['Side']
    if sd: k=k*(left==(sd==2))
    return np.clip(k,0,1)
def tint(c,k,cloth=False):
    r=np.array(RED)*(.5 if cloth else 1); c=np.c_[c,c,c]; return c*(1-k[:,None])+r*k[:,None]
objs=[]
for name in names:
    m=A[name]; F=[np.load(f'{PO}/{name}-{n}.npz') for n in range(1,6)]; gr=[gear.build(f['Shapes'] or []) for f in m['Frames']]
    az,el=math.radians(m['Az']),math.radians(m['El']); right=np.array([math.cos(az),-math.sin(az),0]); d=np.array([-math.cos(el)*math.sin(az),-math.cos(el)*math.cos(az),math.sin(el)]); up=np.cross(d,right); up*=np.sign(up[2])
    def box(ix):
        pts=[p for i in ix for p in [F[i][k] for k in('body','shorts','shoes')]+[g[0] for g in gr[i].values()]]; a=np.concatenate([np.c_[p@right,p@up] for p in pts]); lo,hi=a.min(0),a.max(0); return (lo+hi)/2,(hi-lo).max()*1.04
    rig.rotation_euler=(0,0,-az); piv.rotation_euler=(-el,0,0)
    th=m['Thumb']-1; jobs=[(str(i+1),i,range(5)) for i in range(5) if not only or str(i+1) in only]+([('thumb',th,[th])] if not only or 't' in only else [])
    cur=None
    for tag,i,ix in jobs:
        if cur!=i:
            for o in objs: me=o.data; bpy.data.objects.remove(o); bpy.data.meshes.remove(me)
            objs=[]; cur=i
            for p,mat in(('body',C),('shorts',cloth),('shoes',rubber)):
                q,c,h,l=((st['bq'],st['bc'],st['bh'],st['bs']) if p=='body' else tuple(st[f'{p}_{k}'] for k in('q','c','h','left'))); o=mesh(sc,p,F[i][p],q,mat); paint(o,tint(c,np.zeros(len(c)) if p=='shoes' else np.maximum(heat(name,h,l),st['med']) if p=='shorts' and name=='hip_abduction' else heat(name,h,l),p=='shorts')); objs.append(o)
            for g,(v,q) in gr[i].items():
                o=mesh(sc,g,v,q,steel if g=='metal' else rubber); paint(o,np.full(len(v),gear.TONE[g])); o.data.set_sharp_from_angle(angle=.7); objs.append(o)
        c,s=box(ix); cam.ortho_scale=s; rig.location=tuple(right*c[0]+up*c[1]); sc.render.filepath=f'{OUT}/{name}-{tag}.png'; bpy.ops.render.render(write_still=True)
    print('done',name,flush=True)
