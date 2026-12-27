"""Turns a sculpted body into one closed, even mesh without a detailed face. Args: outdir sex"""
import bpy, sys, numpy as np
out,sex=sys.argv[-2:]
src=bpy.data.objects[f'GEO-body_{sex}_realistic']
sc=bpy.data.scenes.new('p'); bpy.context.window.scene=sc
sc.collection.objects.link(src); src.matrix_world.identity()
src.modifiers[0].levels=3
eyes=[c for c in src.children if '.eye.' in c.name]
for e in eyes: sc.collection.objects.link(e)
bpy.context.view_layer.update(); dg=bpy.context.evaluated_depsgraph_get()
V=[];F=[];n=0
def add(o,scale=1):
    global n
    ev=o.evaluated_get(dg); me=ev.to_mesh(); mw=o.matrix_world
    v=np.empty(len(me.vertices)*3,np.float32); me.vertices.foreach_get('co',v); v=v.reshape(-1,3)
    v=v@np.array(mw.to_3x3()).T+np.array(mw.translation)
    if scale!=1: c=v.mean(0); v=c+(v-c)*scale
    F.extend([[i+n for i in p.vertices] for p in me.polygons]); V.append(v); n+=len(v); print('part',o.name,v.min(0),v.max(0))
add(src)
for e in eyes: add(e,1.12)
me=bpy.data.meshes.new('b'); me.from_pydata(np.concatenate(V).tolist(),[],F); me.validate()
o=bpy.data.objects.new('b',me); sc.collection.objects.link(o)
m=o.modifiers.new('r','REMESH'); m.mode='VOXEL'; m.voxel_size=.0025; m.use_smooth_shade=True
bpy.context.view_layer.update()
r=bpy.data.meshes.new_from_object(o.evaluated_get(bpy.context.evaluated_depsgraph_get()))
v=np.empty(len(r.vertices)*3,np.float32); r.vertices.foreach_get('co',v); v=v.reshape(-1,3)
q=np.empty(len(r.loops),np.int32); r.loops.foreach_get('vertex_index',q); print('verts',len(v),'loops',len(q),'faces',len(r.polygons)); q=q.reshape(-1,4)
np.savez(f'{out}/{sex}_rest.npz',v=v,q=q)
