import numpy as np, scipy.sparse as sp, sys
sys.path.insert(0,'.')
from scipy.spatial import cKDTree
from charts import normals
SKIN,DARK,LIGHT=.40,.055,.62
def adj(q,N):
    e=np.concatenate([q[:,[0,1]],q[:,[1,2]],q[:,[2,3]],q[:,[3,0]]]); A=sp.coo_matrix((np.ones(len(e)),(e[:,0],e[:,1])),(N,N)).tocsr(); A=((A+A.T)>0).astype(float)
    return sp.diags(1/np.maximum(np.asarray(A.sum(1)).ravel(),1))@A
ss=lambda x,a,b:(lambda t:t*t*(3-2*t))(np.clip((x-a)/(b-a),0,1))
def smooth(v,A,n,w=1.):
    for _ in range(n): v=v+(w if np.isscalar(w) else w[:,None])*.6*(A@v-v)
    return v
def sub(v,q,keep,*at):
    k=keep[q].all(1); q=q[k]; u,i=np.unique(q,return_inverse=True); return (v[u],i.reshape(-1,4))+tuple(a[u] for a in at)
def load(f): d=np.load(f); return d['v'].astype(float),d['q']
def tube(p,r,n=8):
    p=np.asarray(p); t=np.gradient(p,axis=0); t/=np.linalg.norm(t,axis=1)[:,None]; a=np.cross(t,[0,1,.3]); a/=np.linalg.norm(a,axis=1)[:,None]; b=np.cross(t,a); th=np.linspace(0,2*np.pi,n,endpoint=False)
    v=np.concatenate([p[i]+r*(np.cos(th)[:,None]*a[i]+np.sin(th)[:,None]*b[i]) for i in range(len(p))]); m=len(p)
    q=np.array([[i*n+k,i*n+(k+1)%n,(i+1)*n+(k+1)%n,(i+1)*n+k] for i in range(m-1) for k in range(n)]); return v,q
def shorts():
    v,q=load('male_shorts_vox.npz'); z0,z1=v[:,2].min(),v[:,2].max(); A=adj(q,len(v)); n=normals(v,q)
    cap=((v[:,2]>z1-.0025)&(n[:,2]>.6))|((v[:,2]<z0+.0025)&(n[:,2]<-.6))
    v=smooth(v,A,14); w=np.exp(-((v[:,2]-.80)/.05)**2)*np.clip((np.abs(v[:,0])-.03)/.04,0,1); v=smooth(v,A,260,w); v,q=sub(v,q,~cap); A=adj(q,len(v)); n=normals(v,q)
    x,y,z=v.T; s=np.sign(x); hem=.555; waist=z.max(); zc=.795
    a=np.arctan2((np.abs(x)-.105),-(y+.02)); h=np.clip((z-hem)/(zc-hem),0,1); top=ss(z,zc+.06,zc-.02)
    f=.0045*(1-h*.55)*np.sin(5*a+1.1*np.sin(2*a+s*.6)+s*.8+2.2*h)*top+.002*np.sin(11*a+3*h+s)*(1-h)*top
    r=np.hypot(x,(z-zc)*1.0); an=np.arctan2(z-zc,np.abs(x)); f+=.0016*np.sin(an*5+r*22+s*.9)*np.exp(-((r-.07)/.05)**2)
    g=np.exp(-((z-(waist-.062))/.02)**2); th=np.arctan2(x,-y); f+=.0016*g*np.sin(46*th+3*np.sin(5*th))
    band=ss(z,waist-.040,waist-.036); f=f*(1-band)+band*.0015+.0007*band*np.sin(90*th)
    f-=.0022*np.exp(-((z-(waist-.038))/.0022)**2); f-=.0012*np.exp(-((z-(z.min()+.022))/.0016)**2)
    f-=.0016*np.exp(-(x/.0022)**2)*(z<waist-.04)*(z>zc-.03)
    col=np.full(len(v),DARK); out=np.abs(a-np.pi/2)
    str_=(np.abs(out-.0)<.13)&(z<waist-.04)&(np.abs(x)>.1); col[str_]=.55
    v=v+n*f[:,None]; v=smooth(v,A,2); return v,q,col
def shoes(s):
    P=[]
    for S,sg in(('L',1),('R',-1)):
        F=np.load(f'{s}_foot{S}.npz'); c,ax,lat,u0,u1,lo=(F[k] for k in('c','ax','lat','u0','u1','lo')); L=u1-u0
        loc=lambda v:(((v[:,:2]-c)@ax-u0)/L,(v[:,:2]-c)@lat*sg,v[:,2]-lo)
        v,q=load(f'{s}_shoe{S}_vox.npz'); A=adj(q,len(v)); n=normals(v,q); cap=(v[:,2]>v[:,2].max()-.002)&(n[:,2]>.6); v=smooth(v,A,16); v,q=sub(v,q,~cap); A=adj(q,len(v)); n=normals(v,q); t,l,z=loc(v)
        col=np.full(len(v),LIGHT); f=np.zeros(len(v))
        toe=.79-22*l**2; f-=.0014*np.exp(-((t-toe)/.007)**2)*(z>.012)
        heel=.20+.9*(z-.03); f-=.0013*np.exp(-((t-heel)/.007)**2); col[(t<heel)&(z<.082)]=.12
        tongue=(np.abs(l+.002)<.0145+.012*(t<.42))&(t>.34)&(t<.685)&(n[:,2]>.15); col[tongue]=.16; f[tongue]-=.0014
        for k in(0,1): # two slanted side lines
            u=t-(.47+.07*k)-(z-.03)*1.6; side=(np.abs(n[:,2])<.75)&(z>.014)&(z<.062); col[side&(np.abs(u)<.013)]=.12
        lip=ss(z,.090,.094); f+=.0018*lip; col[(z>.091)]=.12
        v=v+n*f[:,None]; v=smooth(v,A,1); P.append((v,q,col))
        T=cKDTree(np.c_[t,l*4]); mz=n[:,2]>.05
        T=cKDTree(np.c_[t,l*4][mz]); vz=v[mz]
        pts=lambda tt,ll:vz[T.query(np.c_[tt,ll*4],k=4)[1]].mean(1)
        for i,tt in enumerate(np.linspace(.42,.66,6)):
            ll=np.linspace(-.022,.020,13); p=pts(np.full(13,tt)+(.012 if i%2 else -.012)*np.linspace(-1,1,13),ll)+[0,0,.0022]; P.append(tube(p,.0022)+(.8,)) 
        v,q=load(f'{s}_sole{S}_vox.npz'); A=adj(q,len(v)); v=smooth(v,A,5); n=normals(v,q); t,l,z=loc(v)
        f=np.zeros(len(v)); side=np.abs(n[:,2])<.5; zz=z-np.interp(t,[0,.1,.75,1],[0,0,0,.006]); f-=.0016*np.exp(-((zz+.004)/.0014)**2)*side
        col=np.full(len(v),.85); col[(zz<-.0125)]=.10
        P.append((v+n*f[:,None],q,col))
    return P
def merge(P):
    V=[];Q=[];C=[];n=0
    for v,q,c in P: V.append(v);Q.append(q+n);C.append(np.full(len(v),c) if np.isscalar(c) else c);n+=len(v)
    return np.concatenate(V),np.concatenate(Q),np.concatenate(C)
def tight(v,q,mask,off,its,edge=.012):
    """close-fitting cloth: a smoothed copy of the skin"""
    A=adj(q,len(v)); w=mask.astype(float)
    for _ in range(12): w=np.minimum(w,A@w)
    w=np.clip(w*1.2,0,1); g=smooth(v,A,its,w); n=normals(g,q); d=((v-g)*n).sum(1); g=g+n*np.maximum(d+.0012,0)[:,None]*w[:,None]; g=smooth(g,A,6,w); n=normals(g,q)
    return g+n*off
def run(s):
    d=np.load(f'{s}_body.npz'); v,q,heat=d['v'].astype(float),d['q'],d['heat']; x,y,z=v.T; ax=np.abs(x); lo=z.min(); N=len(v)
    G=[]; col=np.full(N,SKIN); hide=(z<lo+.070)
    sock=(z>lo+.05)&(z<lo+.128)&(ax<.25); n=normals(v,q); A=adj(q,N)
    v2=v.copy(); v2[sock]+=n[sock]*.0025; w=np.zeros(N); w[sock]=1; v2=smooth(v2,A,4,w); v2[sock]+=n[sock]*(.0006*np.sin(z[sock]*2*np.pi/.009))[:,None]; col[sock]=.75; v=v2
    if s=='male':
        a,b,c=shorts(); G.append(('shorts',a,b,c)); hide|=(ax<.205)&(z>.585)&(z<.965)
    else:
        mid=np.interp(z,[.8,1.0,1.1,1.25,1.4],[-.01,-.02,-.02,.0,.02]); fr=y<mid
        m=(ax<.21)&(z>.655)&(z<.985); g=tight(v,q,(ax<.21)&(z>.64)&(z<1.0),.0028,70); c=np.full(N,DARK); c[z>.957]=.10; c[(z<.664)]=.10
        a,b,cc=sub(g,q,m,c); G.append(('shorts',a,b,cc)); hide|=(ax<.2)&(z>.675)&(z<.965)
        strap=(ax>np.where(fr,.050,.035)+(z-1.27)*.25)&(ax<np.where(fr,.098,.088)+(z-1.27)*.05)&(z>=1.20)
        neck=np.where(fr,1.262+ax**2*6,1.275+ax**2*4); arm=np.interp(z,[1.10,1.18,1.215,1.25,1.29],[.20,.20,.150,.122,.100])
        body=(z>1.105)&(z<neck)&(ax<arm)&(ax<.158-(z<1.16)*.0)
        m=body|(strap&(z<1.42)&(ax<arm+.02)); O=m.astype(float)
        for _ in range(16): O=A@O
        m=O>.5; far=cKDTree(v[~m]).query(v)[0]; g=tight(v,q,m,.0026,60); c=np.full(N,DARK); c[(far<.005)|(z<1.128)]=.11
        a,b,cc=sub(g,q,m,c); G.append(('top',a,b,cc)); hide|=m&(far>.012)
        # hair pulled back into a bun
        H=np.interp(y,[-.14,-.085,-.055,-.025,.0,.05],[1.598,1.590,1.540,1.498,1.468,1.455]); f=z-H; ear=(ax>.068)&(y>-.062)&(y<.010)&(z<1.560)&(z>1.475)
        m=(f>0)&~ear&(z>1.44); O=m.astype(float)
        for _ in range(10): O=A@O
        m=O>.5; far=cKDTree(v[~m]).query(v)[0]; B=np.array([0,.062,1.585]); g=v+n*((.0095*ss(far,0,.03)+.0012)*m)[:,None]; g=smooth(g,A,10,m.astype(float))
        r=g-np.array([0,-.03,1.56]); e=np.array([0,.82,.57]); th=np.arctan2(r[:,0],r@np.array([0,-.57,.82])); st=np.sin(th*34)+.6*np.sin(th*71+1); n2=normals(g,q); g=g+n2*(.0007*st*ss(far,.004,.02))[:,None]
        a,b,cc=sub(g,q,m,np.where(st>.4,.075,.05)); G.append(('hair',a,b,cc)); hide|=m&(far>.012)
        U,W=np.meshgrid(np.linspace(0,2*np.pi,97)[:-1],np.linspace(.02,np.pi-.02,60)); rr=1+.035*np.sin(3*U+7*W)+.02*np.sin(9*U+5*W)
        p=np.stack([.036*rr*np.sin(W)*np.cos(U),.030*rr*np.cos(W),.036*rr*np.sin(W)*np.sin(U)],-1).reshape(-1,3); R=np.array([[1,0,0],[0,e[1],-e[2]],[0,e[2],e[1]]]); p=p@R.T+np.array([0,.068,1.605])
        Q=np.array([[i*96+k,i*96+(k+1)%96,(i+1)*96+(k+1)%96,(i+1)*96+k] for i in range(59) for k in range(96)]); G.append(('bun',p,Q,np.where((np.sin(3*U+7*W)+.6*np.sin(9*U+5*W)).ravel()>.5,.075,.05)))
    G.append(('shoes',)+merge(shoes(s)))
    a,b,c,h=sub(v,q,~hide,col,heat); parts=[('body',a,b,c)]+G; O={'names':[p[0] for p in parts]}
    T=cKDTree(v)
    for nme,a,b,c in parts:
        O[nme+'_v']=a.astype(np.float32); O[nme+'_q']=b.astype(np.int32); O[nme+'_c']=np.asarray(c,np.float32)
        O[nme+'_h']=h if nme=='body' else (heat[T.query(a)[1]] if nme in('shorts','top') else np.zeros((len(a),heat.shape[1]),np.float32))
    np.savez(f'{s}_figure.npz',**O); print(s,[(p[0],len(p[1])) for p in parts])
if __name__=='__main__': [run(s) for s in sys.argv[1:]]
