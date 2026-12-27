import numpy as np
G=lambda a:np.array([-a[2],-a[0],a[1]],float)*.01
D=lambda a:np.array([-a[2],-a[0],a[1]],float)
def grid(m,n,wrap): return np.array([[i*n+k,i*n+(k+1)%n,(i+1)*n+(k+1)%n,(i+1)*n+k] for i in range(m-1) for k in range(n if wrap else n-1)])
def side(u): a=np.cross(u,[0,0,1.] if abs(u[2])<.9 else [1.,0,0]); a/=np.linalg.norm(a); return a,np.cross(u,a)
def revolve(c,u,prof,n=48,close=False):
    a,b=side(u); t=np.linspace(0,2*np.pi,n,endpoint=False); prof=prof+[prof[0]] if close else prof
    v=np.concatenate([c+u*h+r*(np.cos(t)[:,None]*a+np.sin(t)[:,None]*b) for r,h in prof]); return v,grid(len(prof),n,True)
def make(s):
    c,k,r=G(s['C']),s['Kind'],np.array(s['R'])*.01; e=s['R1']*.01
    if k=='cylinder':
        u=D(s['U']); R,H,I=r; e=min(e if e else .0035,H*.9,R*.5); q=np.radians(np.linspace(0,90,4)); top=[(R-e+e*np.cos(a),H-e+e*np.sin(a)) for a in q]; bot=[(R-e+e*np.cos(a),-(H-e+e*np.sin(a))) for a in q[::-1]]
        if I>0: return revolve(c,u,bot+top+[(I+e,H),(I,H-e),(I,-H+e),(I+e,-H)],56,True)
        return revolve(c,u,[(1e-5,-H)]+bot+top+[(1e-5,H)],40)
    if k=='cone':
        b=G(s['B']); u=b-c; L=np.linalg.norm(u); u=u/max(L,1e-9); a,z=s['R1']*.01,s['R2']*.01; q=np.radians(np.linspace(0,90,5))
        return revolve(c,u,[(1e-5+a*np.sin(x),-a*np.cos(x)) for x in q]+[(1e-5+z*np.cos(x),L+z*np.sin(x)) for x in q],20)
    u,f=D(s['U']),D(s['F']); w=np.cross(u,f)
    if k=='ellipsoid':
        t=np.linspace(0,np.pi,24); p=np.linspace(0,2*np.pi,40,endpoint=False); v=np.concatenate([c+u*r[0]*np.cos(a)+np.sin(a)*(np.cos(p)[:,None]*f*r[1]+np.sin(p)[:,None]*w*r[2]) for a in t]); return v,grid(24,40,True)
    V=[];Q=[];n=8; g=np.linspace(-1,1,n); g=np.tan(g*np.pi/4)
    for ax in range(3):
        for sg in(1,-1):
            A,B=np.meshgrid(g,g,indexing='ij'); p=np.zeros((n*n,3)); p[:,ax]=sg; p[:,(ax+1)%3]=A.ravel(); p[:,(ax+2)%3]=B.ravel()*sg; m=p/np.linalg.norm(p,axis=1)[:,None]; x=np.sign(p)*np.maximum(r-e,0)+m*e; Q.append(grid(n,n,False)+len(V)*n*n); V.append(c+x[:,:1]*u+x[:,1:2]*f+x[:,2:]*w)
    return np.concatenate(V),np.concatenate(Q)
TONE={'pad':.045,'metal':.30,'plate':.085}
def build(shapes):
    P={}
    for s in shapes: v,q=make(s); L=P.setdefault(s['Group'],[[],[],0]); L[0].append(v); L[1].append(q+L[2]); L[2]+=len(v)
    return {g:(np.concatenate(a),np.concatenate(b)) for g,(a,b,_) in P.items()}
