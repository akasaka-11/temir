import bpy, sys, glob, os, numpy as np
out=sys.argv[-1]; bpy.ops.wm.read_factory_settings(use_empty=True)
for f in sorted(glob.glob(out+'/*_raw.npz')):
    d=np.load(f); me=bpy.data.meshes.new('a'); me.from_pydata(d['v'].tolist(),[],[[int(i) for i in r if i>=0] for r in d['f']]); o=bpy.data.objects.new('a',me); bpy.context.collection.objects.link(o)
    b=__import__('bmesh').new(); b.from_mesh(me); __import__('bmesh').ops.recalc_face_normals(b,faces=b.faces); b.to_mesh(me)
    m=o.modifiers.new('r','REMESH'); m.mode='VOXEL'; m.voxel_size=.004 if 'shorts' in f else .0018
    dg=bpy.context.evaluated_depsgraph_get(); r=bpy.data.meshes.new_from_object(o.evaluated_get(dg))
    v=np.empty(len(r.vertices)*3,np.float32); r.vertices.foreach_get('co',v); q=np.empty(len(r.loops),np.int32); r.loops.foreach_get('vertex_index',q)
    np.savez(f.replace('_raw','_vox'),v=v.reshape(-1,3),q=q.reshape(-1,4)); print('ok',os.path.basename(f),len(v)//3); bpy.data.objects.remove(o)
