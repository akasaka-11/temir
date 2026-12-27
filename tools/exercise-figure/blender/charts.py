import numpy as np
from scipy.spatial import cKDTree
# joints of the left side (x>0): male rest pose, metres
J={'male':dict(sh=(.183,.030,1.345),el=(.283,.035,1.100),wr=(.372,-.030,.885),hip=(.092,.010,.880),kn=(.140,.020,.475),an=(.170,.058,.085))}
J['female']={}
def normals(v,q):
    a=v[q[:,2]]-v[q[:,0]]; b=v[q[:,3]]-v[q[:,1]]; n=np.cross(a,b); o=np.zeros_like(v)
    for k in range(4): np.add.at(o,q[:,k],n)
    return o/np.maximum(np.linalg.norm(o,axis=1),1e-12)[:,None]
def limb(v,a,b,c,front):
    """t: 0 at a, 1 at b, 2 at c; angle 0 = front, + = outwards (x)."""
    a,b,c=map(np.array,(a,b,c)); 
    u1=(b-a)/np.linalg.norm(b-a); u2=(c-b)/np.linalg.norm(c-b)
    t1=((v-a)@(b-a))/((b-a)@(b-a)); t2=((v-b)@(c-b))/((c-b)@(c-b))
    mid=u1+u2; mid/=np.linalg.norm(mid); low=((v-b)@mid)>0
    t=np.where(low,1+t2,t1)
    t=np.where(low,np.maximum(t,1),np.minimum(t,1))
    s=np.clip(((v-b)@mid)/.06*.5+.5,0,1)[:,None]
    p=np.where(low[:,None],b+np.clip(t2,0,9)[:,None]*(c-b),a+np.clip(t1,-9,1)[:,None]*(b-a))
    u=u1*(1-s)+u2*s; u/=np.linalg.norm(u,axis=1)[:,None]
    f=np.array(front,float)-u*(u@np.array(front,float))[:,None]; f/=np.linalg.norm(f,axis=1)[:,None]
    o=np.cross(f,u); o*=np.sign(o[:,:1])  # outwards
    d=v-p; return t,np.degrees(np.arctan2((d*o).sum(1),(d*f).sum(1)))
def rest(s):
    d=np.load(f'{s}_rest.npz'); return d['v'].astype(float),d['q']
