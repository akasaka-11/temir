import numpy as np
def inside(p,poly):
    x,y=p[:,0],p[:,1]; r=np.zeros(len(p),bool); n=len(poly)
    for i in range(n):
        (a,b),(c,d)=poly[i],poly[i-1]
        k=(b>y)!=(d>y); r^=k&(x<(c-a)*(y-b)/((d-b) or 1e-9)+a)
    return r
