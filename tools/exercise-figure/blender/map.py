import sys,math,json; sys.path.insert(0,sys.argv[-2])
import os
from studio import *
out,sex=sys.argv[-2:]; d=np.load(f'{out}/{sex}_figure.npz'); sc=reset(); C,F=clay(),flat(); rig,piv,cam=stage(sc)
rig.location=(0,-.02,.835); cam.ortho_scale=1.78; sc.render.resolution_x=1000; sc.render.resolution_y=1780
O=[(n,mesh(sc,n,d[n+'_v'],d[n+'_q'],C)) for n in d['names']]; nreg=d['body_h'].shape[1]
def go(name): sc.render.filepath=f'{out}/map/{sex}-{name}.png'; bpy.ops.render.render(write_still=True)
for view,az in (('front',0),('back',180)):
    rig.rotation_euler=(0,0,math.radians(az)); sc.cycles.samples=64; sc.cycles.use_denoising=True; sc.view_settings.view_transform='Standard'
    for n,o in O: o.data.materials[0]=C; paint(o,d[n+'_c'])
    go(view)
    for n,o in O:
        if n in('body','shorts','top'):
            k=1 if n=='body' else .55; paint(o,np.tile(np.array(RED)*k,(len(d[n+'_v']),1)))
    go(view+'-red')
    sc.cycles.samples=8; sc.cycles.use_denoising=False; sc.view_settings.view_transform='Raw'
    for i in range(0,nreg,3):
        for n,o in O:
            h=d[n+'_h'][:,i:i+3]; h=np.c_[h,np.zeros((len(h),3-h.shape[1]))]; o.data.materials[0]=F; paint(o,np.clip(h*1.9-.1,0,1))
        go(f'{view}-m{i//3}')
