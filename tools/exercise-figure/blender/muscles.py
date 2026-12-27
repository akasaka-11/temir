"""Which muscle every point of the skin belongs to, painted once on the male body."""
import numpy as np
from matplotlib_path import inside
from charts import *
# name: (region in the app or None, bulge mm, distance over which it rises mm)
M={}
def m(name,region,mm,rise): M[name]=(len(M)+1,region,mm,rise)
for a in (('pecUp','upperChest',4,34),('pecLow','lowerChest',9,34),('deltF','frontDelts',7,24),('deltS','sideDelts',8,24),('deltR','rearDelts',7,24),
 ('bicepsM','biceps',9,20),('brachialis','biceps',4,12),('triLat','triceps',8,20),('triLong','triceps',7,20),('flexor','forearms',5,20),('brachior','forearms',5,16),('extensor','forearms',5,16),
 ('ab1','abs',6.5,15),('ab2','abs',6.5,15),('ab3','abs',6.5,15),('ab4','abs',5,20),('oblique','obliques',4,25),('serr1','obliques',5,9),('serr2','obliques',5,9),('serr3','obliques',5,9),
 ('trapUp','upperTraps',4,30),('trapMid','midBack',5,25),('blade','midBack',6,20),('teres','midBack',5,12),('lat','lats',8,35),('erector','lowerBack',7,16),
 ('glute','glutes',5,35),('hipSide','glutes',4,20),('rectus','quads',5,26),('vastL','quads',5,26),('vastM','quads',7,24),('adductor','adductors',4,25),('hamL','hamstrings',7,20),('hamM','hamstrings',7,20),
 ('gasL','calves',7,18),('gasM','calves',8,18),('soleus','calves',3,15),('tibialis',None,4,14)): m(*a)
def label(v,n):
    """v: male points in the rest pose; both sides."""
    j=J['male']; x=np.abs(v[:,0]); p=np.stack([x,v[:,1],v[:,2]],1); z=v[:,2]; ny=n[:,1]
    L=np.zeros(len(v),int)
    def put(name,mask,over=True):
        k=mask if over else mask&(L==0); L[k]=M[name][0]
    ta,aa=limb(p,j['sh'],j['el'],j['wr'],(0,-1,0)); tl,al=limb(p,j['hip'],j['kn'],j['an'],(0,-1,0))
    mid=np.interp(z,[.8,1.0,1.1,1.25,1.4,1.5],[-.01,-.03,-.03,-.01,.02,.0])
    front=p[:,1]<mid; xz=np.stack([x,z],1); ats=np.stack([aa,ta],1); lts=np.stack([al,tl],1)
    fr=lambda *g:front&inside(xz,g); bk=lambda *g:~front&inside(xz,g)
    # trunk, front
    put('oblique',(z>.985)&(z<1.165)&(x>.05)&(x<.2)&(front|(x>np.interp(z,[.98,1.06,1.17],[.105,.125,.15]))))
    s1=lambda lo:(x>.10)&(x<.19)&(p[:,1]<.03)&(p[:,1]>-.10)&(np.abs(z-(lo+(p[:,1]+.04)*.55))<.0135)
    for k,lo in (('serr1',1.205),('serr2',1.175),('serr3',1.145)): put(k,s1(lo))
    w=np.interp(z,[.84,.92,1.0,1.1,1.2],[.018,.045,.062,.066,.066])
    for k,a,b in (('ab4',.845,1.018),('ab3',1.018,1.078),('ab2',1.078,1.134),('ab1',1.134,1.196)): put(k,front&(x<w)&(x>.0035)&(z>a+.0*x)&(z<b+.12*x))
    put('pecLow',fr((.004,1.337),(.165,1.302),(.20,1.295),(.186,1.25),(.150,1.207),(.105,1.186),(.05,1.189),(.004,1.206)))
    put('pecUp',fr((.004,1.337),(.165,1.302),(.20,1.295),(.178,1.335),(.160,1.375),(.10,1.386),(.05,1.384),(.004,1.372)))
    # back
    put('lat',bk((0,1.15),(.045,1.215),(.10,1.205),(.15,1.215),(.20,1.27),(.20,1.13),(.135,1.055),(.075,1.0),(0,.985))|((p[:,1]<=.06)&(p[:,1]>.0)&(x>.13)&(x<.2)&(z>1.15)&(z<1.26)&~front))
    put('erector',bk((.004,1.13),(.026,1.13),(.046,1.05),(.046,.99),(.030,.945),(.004,.905)))
    put('blade',bk((.072,1.345),(.145,1.362),(.20,1.335),(.20,1.285),(.125,1.243),(.092,1.225)))
    put('teres',bk((.092,1.225),(.125,1.243),(.20,1.285),(.20,1.258),(.15,1.217),(.10,1.205)))
    put('trapMid',bk((.003,1.36),(.075,1.35),(.15,1.366),(.105,1.33),(.066,1.25),(.03,1.18),(.003,1.13)))
    put('trapUp',bk((.003,1.36),(.075,1.35),(.15,1.366),(.18,1.385),(.18,1.44),(.07,1.48),(.05,1.52),(.003,1.52))|(front&(p[:,1]>-.03)&(z>1.392+np.clip(.1-x,0,1)*.35)&(z<1.47)&(x>.045)&(x<.16)))
    # hips and legs
    legs=(z<1.02)&(x<.24)
    put('hipSide',bk((.055,.965),(.10,1.005),(.19,1.0),(.19,.86),(.165,.89),(.125,.955))|(legs&(al>60)&(al<100)&(z>.87)&(z<.985)))
    put('glute',bk((.005,.925),(.055,.965),(.125,.955),(.165,.89),(.19,.845),(.15,.79),(.10,.775),(.05,.776),(.005,.785)))
    lp=lambda *g:legs&(z<.885)&inside(lts,g)&(L!=M['glute'][0])&(L!=M['hipSide'][0])
    put('adductor',lp((-15,.10),(-45,.02),(-140,.10),(-140,.45),(-110,.70),(-72,.70),(-50,.42)))
    put('vastL',lp((36,.10),(60,.02),(96,.10),(106,.5),(98,.80),(62,.93),(34,.86),(30,.5)))
    put('rectus',lp((-2,-.02),(22,-.04),(32,.12),(32,.5),(33,.82),(4,.84),(-14,.5)))
    put('vastM',lp((-14,.45),(4,.84),(-10,.99),(-50,1.0),(-72,.88),(-66,.62),(-36,.40)))
    put('hamL',lp((112,.22),(179,.22),(179,.80),(150,1.0),(118,1.02),(112,.6)))
    put('hamM',lp((-179,.22),(-130,.28),(-112,.65),(-108,1.02),(-150,1.0),(-179,.80)))
    cp=lambda *g:legs&inside(lts,g)
    put('soleus',cp((75,1.35),(180,1.4),(180,1.72),(100,1.72))|cp((-75,1.35),(-180,1.4),(-180,1.72),(-105,1.72)))
    put('gasL',cp((92,1.08),(179,1.04),(179,1.50),(140,1.53),(98,1.40)))
    put('gasM',cp((-82,1.10),(-179,1.04),(-179,1.50),(-140,1.62),(-92,1.45)))
    put('tibialis',cp((8,1.12),(48,1.10),(60,1.4),(30,1.75),(8,1.75)))
    # arms
    arm=(x>.165)&(z>.8)&(z<1.42)&((x-.205)*.95+(1.25-z)*.25>-.012)
    ap=lambda *g:arm&inside(ats,g)
    d1=arm|((x>.148)&(z>1.27)&(z<1.42))
    dp=lambda *g:d1&inside(ats,g)&(L!=M['trapUp'][0])
    lo=lambda a:np.interp(a,[-60,-20,30,62,95,140,180],[.22,.30,.44,.56,.46,.34,.26])
    top=(ta<lo(aa))&d1&(L!=M['trapUp'][0])&(x>.150)
    put('deltF',top&(aa>-60)&(aa<=30)&(L!=M['pecLow'][0])&(x>.168)); put('deltS',top&(aa>30)&(aa<=96)); put('deltR',top&(aa>96)&(aa<=179)&(z>1.27)); 
    free=~np.isin(L,[M[k][0] for k in('deltF','deltS','deltR','pecLow','pecUp','blade','teres','lat','trapUp')])
    put('bicepsM',free&ap((-52,.28),(34,.42),(40,.7),(24,.97),(-22,1.0),(-55,.75)))
    put('brachialis',free&ap((40,.52),(66,.56),(68,.90),(36,1.0),(28,.97),(40,.7)))
    put('triLat',free&ap((70,.52),(100,.42),(168,.28),(168,.60),(140,.90),(76,.92)))
    put('triLong',free&(ap((172,.22),(181,.22),(181,.72),(172,.66))|ap((-181,.22),(-120,.30),(-84,.55),(-92,.88),(-150,.90),(-181,.72))))
    put('brachior',ap((0,1.06),(40,.92),(76,.92),(64,1.3),(30,1.62),(4,1.5)))
    put('extensor',ap((78,1.02),(176,1.10),(176,1.55),(110,1.72),(40,1.62),(66,1.3)))
    put('flexor',ap((-4,1.08),(0,1.5),(-20,1.70),(-120,1.70),(-179,1.5),(-179,1.12),(-90,1.0)))
    return L
