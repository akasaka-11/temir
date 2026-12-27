import bpy, sys, numpy as np
out=sys.argv[-1]; sc=bpy.data.scenes.new('p'); bpy.context.window.scene=sc
R={}
for s in('male','female'):
    o=bpy.data.objects[f'GEO-body_{s}_realistic']; sc.collection.objects.link(o); o.matrix_world.identity(); o.modifiers[0].levels=2
bpy.context.view_layer.update(); dg=bpy.context.evaluated_depsgraph_get()
for s in('male','female'):
    o=bpy.data.objects[f'GEO-body_{s}_realistic']; me=o.evaluated_get(dg).to_mesh()
    v=np.empty(len(me.vertices)*3,np.float32); me.vertices.foreach_get('co',v); R[s]=v.reshape(-1,3)
    q=np.empty(len(me.loops),np.int32); me.loops.foreach_get('vertex_index',q); R[s+'q']=q.reshape(-1,4)
    b=o.data; v=np.empty(len(b.vertices)*3,np.float32); b.vertices.foreach_get('co',v); R[s+'b']=v.reshape(-1,3)
print('same',(R['maleq']==R['femaleq']).all(),len(R['male']))
np.savez(out+'/mr.npz',**R)
