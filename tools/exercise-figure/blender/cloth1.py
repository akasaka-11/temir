"""Rough closed shapes for the clothes; Blender joins them (remesh.py), cloth2.py finishes them."""
import numpy as np, sys
from scipy.spatial import ConvexHull
sys.path.insert(0,'.')
from charts import normals
def ring(p,m,n=96):
    """convex outline of 2D points, m outwards, resampled by angle"""
    h=p[ConvexHull(p).vertices]; c=(h.min(0)+h.max(0))/2; a=np.linspace(0,2*np.pi,n,endpoint=False); r=[]
    e=np.roll(h,-1,0)
    for t in a:
        d=np.array([np.cos(t),np.sin(t)]); f=e-h; g=h-c
        den=d[0]*f[:,1]-d[1]*f[:,0]; k=np.abs(den)>1e-12
        s=np.where(k,(g[:,0]*f[:,1]-g[:,1]*f[:,0])/np.where(k,den,1),-1); u=np.where(k,(g[:,0]*d[1]-g[:,1]*d[0])/np.where(k,den,1),-1)
        r.append(s[(s>0)&(u>=-1e-6)&(u<=1+1e-6)].max())
    r=np.array(r); 
    for _ in range(3): r=(np.roll(r,1)+2*r+np.roll(r,-1))/4
    return c+(r+m)[:,None]*np.stack([np.cos(a),np.sin(a)],1)
def loft(rings):
    n=len(rings[0]); v=np.concatenate(rings); F=[]
    for i in range(len(rings)-1):
        for k in range(n): F.append([i*n+k,i*n+(k+1)%n,(i+1)*n+(k+1)%n,(i+1)*n+k])
    v=np.concatenate([v,[rings[0].mean(0)],[rings[-1].mean(0)]]); a=len(v)-2; b=a+1; o=(len(rings)-1)*n
    for k in range(n): F.append([a,(k+1)%n,k,-1]); F.append([b,o+k,o+(k+1)%n,-1])
    return v,np.array(F)
def save(name,parts):
    V=[];F=[];n=0
    for v,f in parts: V.append(v); F.append(np.where(f>=0,f+n,-1)); n+=len(v)
    np.savez(name,v=np.concatenate(V),f=np.concatenate(F))
for s in('male','female'):
    d=np.load(f'{s}_body.npz'); v=d['v'].astype(float)
    if s=='male':
        zc,waist,hem=.795,.985,.555; trunk=np.abs(v[:,0])<.205; P=[]; R=[]
        for z in np.arange(zc-.012,waist+.001,.012):
            k=trunk&(np.abs(v[:,2]-z)<.006); r=ring(v[k][:,:2],np.interp(z,[zc,.86,.95,waist],[.013,.013,.007,.004])); R.append(np.c_[r,np.full(len(r),z)])
        P.append(loft(R))
        for q in(1,-1):
            R=[]
            for z in np.arange(hem,zc+.05,.012):
                k=(v[:,0]*q>-.004)&trunk&(np.abs(v[:,2]-z)<.006); p=v[k][:,:2]; r=ring(p,np.interp(z,[hem,.66,zc],[.026,.019,.013]))
                r[:,0]=q*np.maximum(q*r[:,0],.0015 if z<zc-.03 else -.01); R.append(np.c_[r,np.full(len(r),z)])
            P.append(loft(R))
        save(f'{s}_shorts_raw.npz',P)
    # shoes: slices along the foot
    for q,side in((1,'L'),(-1,'R')):
        f=v[(v[:,0]*q>0)&(v[:,2]<.052)]; c=f[:,:2].mean(0); _,_,vt=np.linalg.svd(f[:,:2]-c,full_matrices=False); ax=vt[0]*(-np.sign(vt[0][1])); lat=np.array([-ax[1],ax[0]])
        w=v[(v[:,0]*q>0)&(v[:,2]<.125)]; u=(w[:,:2]-c)@ax; l=(w[:,:2]-c)@lat; z=w[:,2]; lo=v[:,2].min(); u0,u1=u[z<.05].min(),u[z<.05].max()
        R=[]
        top=lambda t:np.interp(t,[0,.25,.42,.62,.85,1],[.088,.092,.098,.082,.056,.045])+lo
        for t in np.linspace(0,1,46):
            x=u0+(u1-u0)*t; k=(np.abs(u-x)<.007)&(z<top(t)); p=np.c_[l[k],z[k]]
            r=ring(np.r_[p,p+[0,.001]],np.interp(t,[0,.3,.7,1],[.006,.0055,.006,.007]),64); y=np.clip(r[:,1],lo-.004,None); R.append(np.c_[c+x*ax+r[:,:1]*lat,y])
        e=.55
        cap=lambda r,dx,k:np.c_[r[:,:2].mean(0)+(r[:,:2]-r[:,:2].mean(0))*k+dx*ax,(r[:,2]-lo-.02)*k+lo+.02]
        R=[cap(R[0],-.007,.55),cap(R[0],-.004,.85)]+R+[cap(R[-1],.005,.85),cap(R[-1],.010,.5)]
        parts=[loft(R)]
        # collar round the ankle
        C=[]
        for zz in np.linspace(.05,.100,7)+lo:
            k=(np.abs(z-zz)<.004)&(u<u0+(u1-u0)*.52); C.append(np.c_[ring(w[k][:,:2],.007,64),np.full(64,zz)])
        parts.append(loft(C)); save(f'{s}_shoe{side}_raw.npz',parts)
        out=ring(np.c_[u[z<.05],l[z<.05]],.0125,96); S=[]; t=(out[:,0]-u0)/(u1-u0)
        rise=np.interp(t,[-.05,.1,.75,1.05],[.002,0,0,.012]); hi=np.interp(t,[-.05,.35,.7,1.05],[.021,.015,.014,.024])
        for zz,m in((0,.93),(.004,.985),(1,1.0),(1.02,.99)):
            o=out.mean(0)+(out-out.mean(0))*m
            y=lo-.020+rise+zz if zz<.5 else lo+hi+(zz-1)*.2
            S.append(np.c_[c+o[:,:1]*ax+o[:,1:]*lat,y])
        save(f'{s}_sole{side}_raw.npz',[loft(S)])
        np.savez(f'{s}_foot{side}.npz',c=c,ax=ax,lat=lat,u0=u0,u1=u1,lo=lo)
