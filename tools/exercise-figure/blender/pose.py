"""Bends the male figure into the poses of the exercises. Args: poses.json outdir name..."""
import json, sys, numpy as np, scipy.sparse as sp
sys.path.insert(0,'.')
from scipy.spatial import cKDTree
from scipy.sparse.csgraph import dijkstra, connected_components
from charts import normals, limb, J
from cloth2 import adj, ss, smooth
K=1.02
JR=dict(sh=(.186,.008,1.342),el=(.286,.012,1.100),wr=(.373,-.058,.888),hip=(.092,.004,.880),kn=(.131,.010,.475),an=(.171,.052,.085))  # joints, in the middle of the limbs
un=lambda a:np.asarray(a,float)/np.linalg.norm(a)
orth=lambda h,u:un(np.asarray(h,float)-u*np.dot(h,u))
def swing(a,b):
    """smallest rotation from direction a to b"""
    a,b=un(a),un(b); c=a@b; w=np.cross(a,b)
    if c<-.9999: w=orth([1,0,.1],a); return 2*np.outer(w,w)-np.eye(3)
    W=np.array([[0,-w[2],w[1]],[w[2],0,-w[0]],[-w[1],w[0],0]]); return np.eye(3)+W+W@W/(1+c)
def turn(p,u,a):
    """rotate points p round the unit axis u by the angles a"""
    c,s=np.cos(a)[:,None],np.sin(a)[:,None]; return p*c+np.cross(u,p)*s+u*(p@u)[:,None]*(1-c)
def angle(a,b,u): a,b=orth(a,u),orth(b,u); return np.arctan2(np.cross(a,b)@u,a@b)
class Rig:
    reach=.027
    turns={}
    def __init__(s):
        d=np.load('male_body.npz'); F=np.load('male_figure.npz'); s.F=F; s.v=d['v'].astype(float)*K; s.q=d['q']; s.lab=d['lab']; v=s.v; N=len(v)
        s.A=adj(s.q,N); s.n0=normals(v,s.q); j={k:np.array(x)*K for k,x in JR.items()}; j['an'][2]=.068*K; s.j=j; X=v*[1,1,1]; X[:,0]=np.abs(X[:,0]); s.left=v[:,0]>0; s.X=X
        x,y,z=X.T
        # which bone: 0 trunk 1 upper arm 2 forearm 3 hand 4 thigh 5 shank 6 foot 7 head
        L=np.zeros(N,int); uk=lambda x:x*K
        ta,_=limb(X,j['sh'],j['el'],j['wr'],(0,-1,0)); tl,_=limb(X,j['hip'],j['kn'],j['an'],(0,-1,0)); s.ta,s.tl=ta,tl
        arm=((x-.205*K)*.95+(1.25*K-z)*.25>-.010)&(z>.6)&(z<1.42*K)&((z>1.2*K)|(x>.19*K+(1.2*K-z)*.35)); L[arm]=1; L[arm&(ta>1)]=2; L[arm&(ta>2)]=3
        leg=(z<.79*K+.9*x)&~arm&(z<1.0*K); L[leg]=4; L[leg&(tl>1)]=5; L[leg&(tl>2)]=6; L[(z>1.455*K+.25*(y+.03))]=7
        W=np.zeros((N,8),np.float32); W[np.arange(N),L]=1; A=s.A.astype(np.float32); B=A@A
        for _ in range(35): W=.35*W+.65*(B@W)
        near=np.exp(-((X-j['sh'])**2).sum(1)/.085**2)+np.exp(-((X-j['hip'])**2).sum(1)/.13**2)+np.exp(-((z-1.44*K)/.05)**2)*(x<.1); near=np.clip(near*1.6,0,1)[:,None].astype(np.float32)
        for _ in range(55): W=W+near*.65*(B@W-W)
        pit=ss(z,1.232*K,1.31*K); inner=arm|(L==2)|(L==3); W[inner,0]*=pit[inner]; low=(L==0)&(z<1.31*K); W[low,1:4]*=pit[low][:,None]; W/=W.sum(1,keepdims=True)
        for _ in range(9): W=.5*W+.5*(A@W)
        far=ss(tl,.30,.6)*(L==4); W[:,0]*=1-far
        s.W=W/W.sum(1,keepdims=True); s.L=L; s.fingers()
        # delta mush: remember the detail that smoothing removes
        s.its=9; S0=v
        for _ in range(s.its): S0=.3*S0+.7*(s.B2(S0))
        s.e=np.zeros(N,int); s.e[s.q[:,0]]=s.q[:,1]; s.e[s.q[:,1]]=s.q[:,2]; s.e[s.q[:,2]]=s.q[:,3]; s.e[s.q[:,3]]=s.q[:,0]
        s.dl=np.einsum('nij,ni->nj',s.frames(S0),v-S0)
        s.pits()
        # clothes
        s.parts={}; T=cKDTree(v)
        for p in ('shorts','shoes'):
            a=F[p+'_v'].astype(float)*K; r=dict(v=a,q=F[p+'_q'],c=F[p+'_c'],h=F[p+'_h'],A=adj(F[p+'_q'],len(a)))
            r['left']=a[:,0]>0; s.parts[p]=r
        r=s.parts['shorts']; a=r['v']; ax=np.abs(a[:,0]); w=np.zeros((len(a),3)); th=a[:,2]<.79*K+.9*ax; w[:,0]=~th; w[:,1]=th&r['left']; w[:,2]=th&~r['left']
        BB=r['A']@r['A']
        for _ in range(110): w=.35*w+.65*(BB@w)
        s.medius=(ss(ax,.085,.11)*ss(a[:,2],.80*K,.84*K)*(1-ss(a[:,2],.95*K,.965*K))*(1-ss(np.abs(a[:,1]+.02),.105,.13))).astype(np.float32)
        r['W']=w; c=r['c'].astype(float); lo,hi=c.min(),c.max(); c=(c-lo)/(hi-lo); hh=r['h'].astype(float)
        for _ in range(7): c=.4*c+.6*(r['A']@c); hh=.4*hh+.6*(r['A']@hh)
        r['c']=(lo+(hi-lo)*ss(c,.32,.68)).astype(np.float32); r['h']=ss(hh,.2,.8).astype(np.float32) # clean edges of stripes and red zones
        for r in s.parts.values(): r['X']=r['v']*[1,1,1]; r['X'][:,0]=np.abs(r['X'][:,0])
        k=F['body_v'].astype(float)*K; s.show=np.zeros(N,bool); s.bc=np.zeros(N,np.float32); s.bh=np.zeros((N,19),np.float32); dd,i=T.query(k); s.bc[:]=.40; s.bc[i]=F['body_c']; s.bh=d['heat'].copy(); s.bh[:,14]*=1-ss(z,.945*K,.960*K)
        lo=v[:,2].min(); s.show[:]=~((z<lo+.066)|((x<.205*K)&(z>.64*K)&(z<.905*K)&~arm))
    def pits(s):
        """the skin of the armpit: a membrane that pulls tight when the arm goes up"""
        from scipy.sparse.linalg import splu
        a,b=np.array([.196,-.040,1.200])*K,np.array([.200,.070,1.205])*K; d=b-a; t=np.clip((s.X-a)@d/(d@d),0,1); r=np.linalg.norm(s.X-a-t[:,None]*d,axis=1); s.pit=[]
        def soft(k,o,b=25.): # membrane with a little bending stiffness, so that it meets the skin around it smoothly
            Lp=(sp.eye(s.A.shape[0])-s.A).tocsr(); Q=(Lp+b*(Lp@Lp)).tocsr()[k]; return splu(Q[:,k].tocsc()),-Q[:,o]
        for left in(False,True):
            k=np.where((r<.075)&(s.left==left)&(s.ta<.95))[0]; o=np.setdiff1d(np.arange(len(r)),k); A=s.A.tocsr(); s.pit.append((k,o,*soft(k,o),np.where(s.L[k]==1,1-ss(s.ta[k],.55,.93),1)))
    def tighten(s,P,fr):
        loose=np.zeros(len(P))
        for i,(k,o,lu,B,w) in enumerate(s.pit):
            u=un(fr['Elbow'][i]-fr['Shoulder'][i]); r0=un(s.j['el']-s.j['sh'])*[-1 if i==0 else 1,1,1]; r0=r0[0]*np.array([1.,0,0])-r0[1]*fr['ChestF']+r0[2]*fr['ChestU'] # the arm as it hangs at rest
            el=np.degrees(np.arccos(np.clip(u@un(r0),-1,1))); a=ss(np.array([el]),10,48)[0]
            if a>0: Q=lu.solve(B@P[o]); P[k]+=a*w[:,None]*(Q-P[k]); loose[k]=a*w
        if loose.max()>0: # small dents go away, only round the armpits
            if not hasattr(s,'ring'):
                m=np.zeros(len(P)); 
                for k,*_ in s.pit: m[k]=1
                for _ in range(12): m=np.maximum(m,(s.A@m)>0)
                i=np.where(m>0)[0]; o=np.setdiff1d(np.arange(len(P)),i); s.ring=(i,o,s.A.tocsr()[i][:,i],s.A.tocsr()[i][:,o])
            i,o,Ai,Ao=s.ring; near=loose[i]
            for _ in range(10): near=np.maximum(near,.93*(Ai@near))
            near=np.clip(near*1.5,0,1)[:,None]*.7; p=P[i]; rim=Ao@P[o]
            for _ in range(28): p=p+near*(Ai@(Ai@p+rim)+rim-p)
            P[i]=p
        return P,loose
    def B2(s,v): return s.A@(s.A@v)
    def frames(s,S):
        n=normals(S,s.q); t=S[s.e]-S; t-=n*(t*n).sum(1)[:,None]; t/=np.maximum(np.linalg.norm(t,axis=1),1e-12)[:,None]; return np.stack([n,t,np.cross(n,t)],2)
    def fingers(s):
        """finds the five fingers and their joints on the hand of the x>0 side; the other hand mirrors it"""
        v,j=s.v,s.j; u=un(j['wr']-j['el']); s.fing=[]; s.fw=np.zeros((len(v),16),np.float32); s.fw[:,0]=1
        base=None
        for side in(1,-1):
            M=np.array([side,1,1]); ids=np.where(((v*M-j['wr'])@u>-.005)&(v[:,0]*side>.25))[0]; mp=-np.ones(len(v),int); mp[ids]=np.arange(len(ids)); h=v[ids]*M
            e=mp[np.concatenate([s.q[:,[0,1]],s.q[:,[1,2]],s.q[:,[2,3]],s.q[:,[3,0]]])]; e=e[(e>=0).all(1)]
            G=sp.coo_matrix((np.linalg.norm(h[e[:,0]]-h[e[:,1]],axis=1)+1e-9,(e[:,0],e[:,1])),(len(h),)*2).tocsr(); G=G.maximum(G.T)
            g=dijkstra(G,indices=np.where(((h-j['wr'])@u)<.004)[0],min_only=True); g[~np.isfinite(g)]=0
            if base is None:
                def comps(lev):
                    m=np.where(g>lev)[0]; n,c=connected_components(G[m][:,m]); return [k for k in (m[c==i] for i in range(n)) if len(k)>100]
                for lev in np.arange(.08,.16,.004):
                    c=comps(lev)
                    if len(c)==2: th=min(c,key=len); break
                for lev in np.arange(.11,.22,.002):
                    fi=[c for c in comps(lev) if len(np.intersect1d(c,th))<5]
                    if len(fi)==4: break
                fi=sorted(fi,key=lambda c:h[c][:,1].mean()); print('fingers at',round(lev,3),[len(c) for c in fi]); assert len(fi)==4
                base=[]
                for c in [th]+fi:
                    p=h[c]; ax=un(p[g[c]>np.quantile(g[c],.8)].mean(0)-p[g[c]<np.quantile(g[c],.2)].mean(0)); tip=p[np.argmax(p@ax)]; root=p[g[c]<np.quantile(g[c],.15)].mean(0); base.append((root,ax,tip))
                ks=[b[0] for b in base[1:]]; s.fd=un(np.mean([b[1] for b in base[1:]],0)); s.acr=un(ks[3]-ks[0]); s.palm=orth(np.cross(s.fd,s.acr),s.fd); s.palm*=np.sign(s.palm@[-1,0,0]); s.acr=np.cross(s.palm,s.fd)
                s.fj=[]
                for k,(root,ax,tip) in enumerate(base):
                    if k==0: L0=np.linalg.norm(tip-root); s.fj.append([root-ax*.022,root+ax*L0*.10,root+ax*L0*.52,ax])
                    else: mcp=root-ax*.026; L0=(tip-mcp)@ax; s.fj.append([mcp,mcp+ax*L0*.47,mcp+ax*L0*.74,ax])
            mc=np.mean([f[0] for f in s.fj[1:]],0); s.gp=mc-s.fd*.010+s.palm*s.reach; hh=v[ids]*M; s.thick=np.quantile((hh[g>.03]-j['wr'])@s.palm,.90)
            # weights: thumb and four fingers by nearest line, then three joints along it
            D=[]
            for k,(a,b,c,ax) in enumerate(s.fj):
                t=np.clip((h-a)@ax,0,.09); D.append(np.linalg.norm(h-a-t[:,None]*ax,axis=1))
            D=np.array(D); f=D.argmin(0); lab=np.zeros(len(h),int)
            for k,(a,b,c,ax) in enumerate(s.fj):
                m=f==k; t=(h-a)@ax; r=(D[k]<.022)|(k>0); m&=r&(t>0); lab[m]=1+3*k+(t[m]>(b-a)@ax).astype(int)+(t[m]>(c-a)@ax)
            w=np.zeros((len(h),16)); w[np.arange(len(h)),lab]=1; a=sp.coo_matrix((np.ones(len(e)),(e[:,0],e[:,1])),(len(h),)*2).tocsr(); a=((a+a.T)>0).astype(float); a=sp.diags(1/np.maximum(np.asarray(a.sum(1)).ravel(),1))@a
            for _ in range(7): w=.4*w+.6*(a@w)
            s.fw[ids]=w
    def grip(s,X,W,closed,amount=1.):
        """curls the fingers round a handle; X in the space of the resting x>0 hand"""
        out=X*W[:,:1]; P=s.palm
        if not closed: # an open hand lies flat: every fingertip comes down to the level of the palm
            for k,(a,b,c,ax) in enumerate(s.fj):
                L0=.055 if k==0 else .085; now=np.arcsin(np.clip(ax@P,-1,1)); want=np.arcsin(np.clip((s.thick-.008-(a-s.j['wr'])@P)/L0,-.5,.5)); w=un(np.cross(ax,P)); t=want-now
                C=np.array([[0,-w[2],w[1]],[w[2],0,-w[0]],[-w[1],w[0],0]]); Ri=np.eye(3)+np.sin(t)*C+(1-np.cos(t))*C@C; out=out+W[:,1+3*k:4+3*k].sum(1,keepdims=True)*((X-a)@Ri.T+a)
            return out
        for k,(a,b,c,ax) in enumerate(s.fj):
            if k==0: axis=[un(s.fd*.75+P*.35),un(np.cross(ax,P)*.8+s.fd*.4),un(np.cross(ax,P))]; ang=[-38,18,30]
            else: axis=[un(np.cross(ax,P))]*3; ang=[76,96,58]
            p=X; Q=[a,b,c]; ax3=axis; R=np.eye(3); T=np.zeros(3)
            if k: # close the fingers together
                al=orth(ax,P); R=swing(al,un(s.fd*1.0+al*.15)); T=a-R@a
            for i in range(3):
                o=R@Q[i]+T; w=R@ax3[i]; r=np.radians(ang[i]*amount); C=np.array([[0,-w[2],w[1]],[w[2],0,-w[0]],[-w[1],w[0],0]]); Ri=np.eye(3)+np.sin(r)*C+(1-np.cos(r))*C@C
                R,T=Ri@R,Ri@(T-o)+o; wt=W[:,1+3*k+i:2+3*k+i]; out=out+wt*(X@R.T+T)
        return out
    def trunk(s,X,fr,sx):
        """X: resting points with their real side; returns them on the posed spine"""
        j=s.j; g=np.array; up,ft,cu,cf=fr['Up'],fr['Front'],fr['ChestU'],fr['ChestF']; hz=j['hip'][2]; sh=j['sh'][2]-hz; k=.445/sh
        h=X[:,2]-hz; f=-(X[:,1]-j['hip'][1]); h=np.where(h>0,np.where(h>sh,h-sh+.445,h*k),h); f=f+.014*ss(h,.05,.42); o=X[:,0]
        curl=np.radians(fr['Curl']); lat=g([1.,0,0]); a0,a1=.06,.40
        if abs(curl)>1e-6:
            r=(a1-a0)/curl; a=(np.clip(h,a0,a1)-a0)/r; e=np.maximum(h-a1,0); xx=np.where(h>a0,a0+(r-f)*np.sin(a)+e*np.cos(a),h); yy=np.where(h>a0,r-(r-f)*np.cos(a)+e*np.sin(a),f)
        else: xx,yy=h,f
        P=fr['Pelvis']+xx[:,None]*up+yy[:,None]*ft+o[:,None]*lat
        w=ss(np.abs(o),.05,.165)*ss(h,.22,.38)
        for i,sg in((0,-1),(1,1)):
            m=np.sign(o)==sg; P[m]+=w[m,None]*(fr['Shoulder'][i]-fr['SpineTop'][i])
        return P
    def limbs(s,fr):
        """for every side: functions that carry resting points (mirrored to x>0) with each bone"""
        j=s.j; out=[]; Rc=np.stack([np.array([1.,0,0]),-fr['ChestF'],fr['ChestU']],1); Rp=np.stack([np.array([1.,0,0]),-fr['Front'],fr['Up']],1)
        for i,sg in((0,-1),(1,1)):
            s.seen=[]; M=np.array([sg,1,1.]); m=lambda a:np.asarray(a)*M; fn={}
            def bone(a,b,A,B,parent,frest,fpose,t0,t1,k=0,top=0,M=M):
                ur=un(b-a); up=un(B-A); L0,L1=np.linalg.norm(b-a),np.linalg.norm(B-A); R0=swing(parent@m(ur),up)@parent; phi=angle(R0@m(un(frest)),fpose,up); key=(sg,len(s.seen)); old=s.turns.get(key); s.seen.append(1)
                if top: phi=0. if abs(phi)>2 else np.clip(phi,-np.radians(top),np.radians(top))
                elif key[1]==1: # the forearm turns the short way
                    pu=s.turns[(sg,0)]; phi=min((phi+t for t in(-2*np.pi,0,2*np.pi)),key=lambda x:abs(x)+.5*abs(x+pu))
                s.turns[key]=phi
                def go(X):
                    d=X-a; t=d@ur; d=d+ur*(np.clip(t,0,L0)*(L1/L0-1))[:,None]; p=(d*M)@R0.T; return A+turn(p,up,phi*(k+(1-k)*ss(t/L0,t0,t1)))
                full=swing(up,up)@R0; c,sn=np.cos(phi),np.sin(phi); C=np.array([[0,-up[2],up[1]],[up[2],0,-up[0]],[-up[1],up[0],0]]); return go,(np.eye(3)+sn*C+(1-c)*C@C)@R0
            flat=np.linalg.norm(fr['Flat'][i])>.5
            if flat: fd=un(fr['Flat'][i]); pl=orth(fr['Palm'][i],fd)
            else:
                fd=fr['HandU'][i]; fd=un(fd) if np.linalg.norm(fd)>.5 else un(fr['Wrist'][i]-fr['Elbow'][i]); pl=orth(fr['FlexF'][i],fd)
            r=np.stack([m(s.fd),m(s.palm),np.cross(m(s.fd),m(s.palm))],1); p=np.stack([fd,pl,np.cross(fd,pl)],1); Rh=p@r.T
            S,E,Wr=fr['Shoulder'][i],fr['Elbow'][i],fr['Wrist'][i]; Wr=fr['Bar'][i]-Rh@m(s.gp-j['wr']) if not flat else Wr+pl*(.031-s.thick); H,Kn,An=fr['Hip'][i],fr['Knee'][i],fr['Ankle'][i]
            pr=s.palm; fu=fr['FlexU'][i]; ua=un(E-S); st=1-ss(np.array([np.degrees(np.arccos(np.clip(ua@un(Wr-E),-1,1)))]),25,75)[0]
            for again in(0,1): # a straight arm shares its twist between the upper arm and the forearm
                s.seen=[]; fn[1],Ru=bone(j['sh'],j['el'],S,E,Rc,(-.10,-1,0),fu,.05,1.0,.6); fn[2],Rf=bone(j['el'],j['wr'],E,Wr,Ru,pr,fr['FlexF'][i],.12,.95)
                pu,pf=s.turns[(sg,0)],s.turns[(sg,1)]; dt=st*(.4*(pu+pf)-pu)
                if again or abs(dt)<.02: break
                fu=turn(orth(fu,ua)[None],ua,np.array([dt]))[0]
            fn[3]=(lambda X,Rh=Rh,Wr=Wr,M=M:Wr+((X-j['wr'])*M)@Rh.T); s.flat=flat
            fn[4],Rt=bone(j['hip'],j['kn'],H,Kn,Rp,(.12,-1,0),fr['KneeF'][i],-.1,.6,.4,40)
            fn[5],Rs=bone(j['kn'],j['an'],Kn,An,Rt,(.14,-1,0),fr['ShinF'][i],.0,.5,0,25)
            fx=np.load(f"male_foot{'L'}.npz"); ax=np.append(fx['ax'],0.); toes=fr['Toes'][i]
            if np.linalg.norm(toes)>.1: fd=un(toes); fu=orth(un(Kn-An)+.6*fr['ShinF'][i],fd)
            else: fd=np.array([sg*np.sin(.12),-np.cos(.12),0]); fu=np.array([0,0,1.])
            r=np.stack([m(ax),[0,0,1.],np.cross(m(ax),[0,0,1.])],1); p=np.stack([fd,fu,np.cross(fd,fu)],1); Ro=p@r.T
            fn[6]=(lambda X,Ro=Ro,An=An,M=M:An+((X-j['an'])*M)@Ro.T); fn['flat']=flat; out.append(fn)
        return out
    def head(s,X,fr):
        b=np.array([0,.012,1.425])*K; R=np.stack([np.array([1.,0,0]),-fr['HeadF'],fr['HeadU']],1); return fr['Neck']+fr['ChestU']*.0+(X-b)@R.T
    def __call__(s,fr):
        v,W=s.v,s.W; P=np.zeros_like(v); F=s.limbs(fr); k=W[:,0]>1e-4; P[k]+=W[k,:1]*s.trunk(v[k],fr,None); k=W[:,7]>1e-4; P[k]+=W[k,7:]*s.head(v[k],fr)
        for i,left in((0,False),(1,True)):
            for b in range(1,7):
                k=(W[:,b]>1e-4)&(s.left==left)
                X=s.X[k]
                if b==3: X=s.grip(X,s.fw[k],not F[i]['flat'])
                P[k]+=W[k,b:b+1]*F[i][b](X)
        for i,left in((0,False),(1,True)): # the biceps thickens when the elbow bends
            pass
        P,loose=s.tighten(P,fr); S=P
        for _ in range(s.its): S=.3*S+.7*s.B2(S)
        hand=np.clip(W[:,3]*1.2,0,1)[:,None]
        D=S+np.einsum('nij,nj->ni',s.frames(S),s.dl)*(1-.85*loose)[:,None]; D=D*(1-hand)+P*hand; n=normals(D,s.q)
        fl=np.where(s.left,fr['Flex'][1],fr['Flex'][0]); D=D+n*(np.isin(s.lab,s.bi)*fl*.006)[:,None] if hasattr(s,'bi') else D
        out={'body':D}
        r=s.parts['shoes']; Q=np.zeros_like(r['v'])
        for i,left in((0,False),(1,True)): k=r['left']==left; Q[k]=F[i][6](r['X'][k])
        out['shoes']=Q
        r=s.parts['shorts']; Q=r['W'][:,:1]*s.trunk(r['v'],fr,None)
        for i,left,c in((0,False,2),(1,True,1)): Q+=r['W'][:,c:c+1]*F[i][4](np.where((r['v'][:,:1]>0)==left,r['X'],r['X']*[-1,1,1]))
        T=cKDTree(D[s.W[:,3]+s.W[:,2]+s.W[:,1]<.3]); idx=np.where(s.W[:,3]+s.W[:,2]+s.W[:,1]<.3)[0]
        for _ in range(3):
            dd,i=T.query(Q,k=4,workers=2); i=idx[i]; dep=((Q[:,None]-D[i])*n[i]).sum(2).mean(1); band=ss(r['v'][:,2],.935*K,.965*K); mv=np.clip(.007-dep,0,.05)*(dd[:,0]<.06); mv=mv*(1-band)+band*np.clip(.007-dep,-.05,.05); nn=n[i].mean(1); Q=Q+nn*mv[:,None]; Q=smooth(Q,r['A'],4)
        out['shorts']=Q; return out
def load(path):
    A=json.load(open(path)); G=lambda a:np.array([-a[2],-a[0],a[1]])
    for m in A.values():
        for f in m['Frames']:
            for k,x in f.items():
                if k in('X','Curl','Flex','Shapes'): continue
                x=np.array(x,float); s=.01 if k in('Pelvis','Neck','Hip','Knee','Ankle','Shoulder','Elbow','Wrist','Bar','SpineTop') else 1
                f[k]=(np.array([G(a) for a in x]) if x.ndim==2 else G(x))*s
    return A
if __name__=='__main__':
    from muscles import M; A=load(sys.argv[1]); out=sys.argv[2]; R=Rig(); R.bi=[M['bicepsM'][0]]
    q=R.q[R.show[R.q].all(1)]; u,i=np.unique(q,return_inverse=True); np.savez(f'{out}/_static.npz',bq=i.reshape(-1,4),bc=R.bc[u],bh=R.bh[u],bs=R.left[u],med=R.medius,**{f'{p}_{k}':r[k] for p,r in R.parts.items() for k in('q','c','h','left')})
    for name in sys.argv[3:]:
        R.turns={}
        for n,f in enumerate(A[name]['Frames'],1):
            o=R(f); np.savez(f'{out}/{name}-{n}.npz',body=o['body'][u].astype(np.float32),shorts=o['shorts'].astype(np.float32),shoes=o['shoes'].astype(np.float32))
        print(name,flush=True)
