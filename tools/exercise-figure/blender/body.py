import numpy as np, scipy.sparse as sp, sys
sys.path.insert(0,'.')
from charts import *; from muscles import *
R=np.load('mr.npz'); mv=R['male'].astype(float); mn=normals(mv,R['maleq']); mlab=label(mv,mn)
def build(s):
    v,q=rest(s); N=len(v); n=normals(v,q)
    e=np.concatenate([q[:,[0,1]],q[:,[1,2]],q[:,[2,3]],q[:,[3,0]]]); A=sp.coo_matrix((np.ones(len(e)),(e[:,0],e[:,1])),(N,N)).tocsr(); A=((A+A.T)>0).astype(float); A=sp.diags(1/np.maximum(A.sum(1).A1 if hasattr(A.sum(1),'A1') else np.asarray(A.sum(1)).ravel(),1))@A
    k=1 if s=='male' else .45
    d,i=cKDTree(R[s]).query(v,workers=-1); lab=mlab[i]
    # round corners and even borders: let the labels spread a little over the skin
    ids=np.arange(lab.max()+1); O=np.zeros((N,len(ids)),np.float32); O[np.arange(N),lab]=1; A=A.astype(np.float32); B=A@A
    for _ in range(14): O=.3*O+.7*(B@O)
    keep=lab.copy(); lab=O.argmax(1)
    # featureless face
    H=v[:,2].max(); w=np.clip((-.028-v[:,1])/.02,0,1)*np.clip((v[:,2]-(H-.235))/.02,0,1)*np.clip((.066-np.abs(v[:,0]))/.012,0,1)
    w=w[:,None]
    for _ in range(46): v=v+w*.9*(A@v-v)
    hg=np.zeros(N)
    for name,(id,reg,mm,rise) in M.items():
        a=lab==id
        if not a.any(): print('empty',name); continue
        o=~a; near=cKDTree(v[o]); dd,_=near.query(v[a],workers=-1); t=np.clip(dd/(rise/1000),0,1)
        g=k*mm/1000
        if s=='female' and name in('pecUp','pecLow'): g=0
        hg[a]=g*(np.sin(t*np.pi/2)**1.15)
    mid=np.clip(np.abs(v[:,0])/.007,0,1)**.8; hg*=.25+.75*mid
    if s=='female': hg*=np.where(v[:,2]<.80,.45,1)
    for _ in range(9): hg=.5*hg+.5*(A@hg)
    base=v.copy()
    v=v+n*(hg-0.0012*k*(lab>0))[:,None]
    for _ in range(3): v=v+.5*(A@v-v)
    heat=np.zeros((N,len(REG)),np.float32)
    for name,(id,reg,*_) in M.items():
        if reg: heat[lab==id,REG.index(reg)]=1
    z=v[:,2]; ax=np.abs(v[:,0]); heat[:,REG.index('abs')]*=z>.93; heat[:,REG.index('adductors')]*=(z<.755)&(ax>.018)
    for _ in range(4): heat=.4*heat+.6*(A@heat)
    np.savez(f'{s}_body.npz',v=v.astype(np.float32),q=q,heat=heat.astype(np.float32),lab=lab,base=base.astype(np.float32))
    print(s,N,'labelled',round((lab>0).mean(),2))
REG=['upperChest','lowerChest','frontDelts','sideDelts','rearDelts','biceps','triceps','forearms','abs','obliques','upperTraps','midBack','lats','lowerBack','glutes','quads','adductors','hamstrings','calves']
if __name__=='__main__':
    for s in sys.argv[1:] or ('male','female'): build(s)
