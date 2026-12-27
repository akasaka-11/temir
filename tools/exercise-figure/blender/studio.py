"""Shared Blender set-up: meshes, clay material, lights, camera."""
import bpy, math, numpy as np
from mathutils import Vector
RED,HELP=(.60,.035,.03),(.42,.10,.09)
def reset():
    bpy.ops.wm.read_factory_settings(use_empty=True); sc=bpy.context.scene
    w=sc.world=bpy.data.worlds.new('w'); w.use_nodes=True; w.node_tree.nodes['Background'].inputs[0].default_value=(.055,.055,.055,1)
    sc.render.engine='CYCLES'; sc.cycles.use_denoising=True; sc.render.film_transparent=True; sc.view_settings.view_transform='Standard'
    sc.render.image_settings.color_mode='RGBA'; bpy.ops.preferences.addon_enable(module='cycles'); P=bpy.context.preferences.addons['cycles'].preferences
    try:
        P.compute_device_type='OPTIX'; P.get_devices(); 
        for g in P.devices: g.use=g.type=='OPTIX'
        sc.cycles.device='GPU'
    except TypeError: pass
    sc.render.use_persistent_data=True
    return sc
def clay(name='clay',rough=.5):
    m=bpy.data.materials.new(name); m.use_nodes=True; b=m.node_tree.nodes['Principled BSDF']; b.inputs['Roughness'].default_value=rough
    t=m.node_tree.nodes.new('ShaderNodeVertexColor'); t.layer_name='c'; m.node_tree.links.new(t.outputs[0],b.inputs['Base Color']); return m
def flat():
    m=bpy.data.materials.new('flat'); m.use_nodes=True; n=m.node_tree; n.nodes.clear(); e=n.nodes.new('ShaderNodeEmission'); o=n.nodes.new('ShaderNodeOutputMaterial'); t=n.nodes.new('ShaderNodeVertexColor'); t.layer_name='c'
    n.links.new(t.outputs[0],e.inputs[0]); n.links.new(e.outputs[0],o.inputs[0]); return m
def mesh(sc,name,v,q,mat):
    me=bpy.data.meshes.new(name); me.vertices.add(len(v)); me.vertices.foreach_set('co',v.astype(np.float32).ravel()); me.loops.add(q.size); me.loops.foreach_set('vertex_index',q.astype(np.int32).ravel()); me.polygons.add(len(q)); me.polygons.foreach_set('loop_start',np.arange(len(q),dtype=np.int32)*q.shape[1]); me.update(); me.shade_smooth()
    me.color_attributes.new('c','FLOAT_COLOR','POINT'); me.materials.append(mat); o=bpy.data.objects.new(name,me); sc.collection.objects.link(o); return o
def paint(o,rgb): 
    rgb=np.asarray(rgb,np.float32); rgb=np.c_[rgb,rgb,rgb] if rgb.ndim==1 else rgb
    o.data.color_attributes['c'].data.foreach_set('color',np.c_[rgb,np.ones(len(rgb))].astype(np.float32).ravel()); o.data.update()
LIGHTS=(((-1.2,-1.7,2.6),78,.7),((2.6,-1.6,.8),14,1.6),((1.9,2.2,1.8),80,1.0),((-2.2,2.0,1.4),60,1.0))
def stage(sc,size=1.):
    rig=bpy.data.objects.new('rig',None); sc.collection.objects.link(rig)
    for loc,e,s in LIGHTS:
        l=bpy.data.lights.new('l','AREA'); l.energy=e*size*size; l.size=s*size; p=bpy.data.objects.new('l',l); p.location=Vector(loc)*size; p.rotation_euler=(-p.location).to_track_quat('-Z','Y').to_euler(); p.parent=rig; sc.collection.objects.link(p)
    piv=bpy.data.objects.new('piv',None); piv.parent=rig; sc.collection.objects.link(piv)
    cam=bpy.data.cameras.new('c'); cam.type='ORTHO'; co=bpy.data.objects.new('c',cam); co.location=(0,-8,0); co.rotation_euler=(math.pi/2,0,0); co.parent=piv; sc.collection.objects.link(co); sc.camera=co
    return rig,piv,cam
