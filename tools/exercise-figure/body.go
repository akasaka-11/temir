package main

import "math"

const (
	gSkin = iota
	gCloth
	gHair
	gShoe
	gPad
	gMetal
	gPlate
)

// Seg is a limb segment with its own axes: along, front and outer side.
type Seg struct {
	s       *Scene
	a, b    V
	u, f, o V
	l       float64
	g       int
}

func (s *Scene) seg(a, b, front, out V, g int) Seg {
	d := b.sub(a)
	u := d.norm()
	f := ortho(front, u)
	o := ortho(ortho(out, u), f)
	return Seg{s, a, b, u, f, o, d.len(), g}
}
func (g Seg) at(t, f, o float64) V { return mix(g.a, g.b, t).add(g.f.mul(f)).add(g.o.mul(o)) }
func (g Seg) m(t, f, o, ru, rf, ro, k float64) *Prim {
	return g.s.push(&Prim{kind: kEll, c: g.at(t, f, o), u: g.u, f: g.f, s: g.o, r: V{ru, rf, ro}, k: k, group: g.g})
}

// mt is a muscle whose long axis runs between two points of the segment.
func (g Seg) mt(t1, f1, o1, t2, f2, o2, thick, wide, k float64) *Prim {
	a, b := g.at(t1, f1, o1), g.at(t2, f2, o2)
	u := b.sub(a).norm()
	f := ortho(g.f, u)
	return g.s.push(&Prim{kind: kEll, c: mix(a, b, .5), u: u, f: f, s: u.cross(f), r: V{b.sub(a).len() / 2, thick, wide}, k: k, group: g.g})
}
func (s *Scene) cone(a, b V, r1, r2, k float64, g int) *Prim {
	return s.push(&Prim{kind: kCone, c: a, b: b, r1: r1, r2: r2, k: k, group: g})
}

type Pose struct {
	hip, knee, ankle [2]V // index 0: left (+z), 1: right (-z)
	pelvis, neck     V
	shoulder, elbow  [2]V
	wrist, bar       [2]V
	flexU, flexF     [2]V // front of upper arm and forearm
	headU, headF     V
	flex             float64
	thumbsIn         bool // palms turned so that the thumbs point to each other
	toes             V    // where the toes point; zero value = standing on the floor
}

func body(s *Scene, p Pose) {
	t := s.seg(p.pelvis, p.neck, V{1, 0, 0}, side, gSkin)
	// Trunk: the masses first (soft blend), then muscles on top (sharper blend keeps their edges).
	t.m(.70, -0.5, 0, 17, 11.5, 16.5, 5)
	t.m(.36, 0.3, 0, 15, 9.8, 13.6, 7)
	t.m(.05, -0.5, 0, 11, 11, 16, 7)
	for _, z := range []float64{1, -1} {
		t.mt(.80, 5.5, 17*z, .66, 9.0, 2.2*z, 4.4, 8.2, 2.0) // pectoral
		t.mt(.92, -4, 13*z, .30, -4.5, 11.5*z, 6.2, 5.2, 3)  // lat
		t.mt(1.0, -4, 3*z, .55, -9.5, 5*z, 4, 5.5, 3)        // back
		t.mt(.44, 4.5, 12.2*z, .14, 5.5, 11.6*z, 5.0, 3.6, 1.0)
		for i := 0; i < 3; i++ {
			t.m(.50-.125*float64(i), 9.7-.2*float64(i), 3.5*z, 3.6, 2.4, 3.6, .7)
		}
		for i := 0; i < 3; i++ { // serratus
			fi := float64(i)
			t.mt(.58-.075*fi, 4.5, 14.6*z, .52-.075*fi, 8.0, 11.2*z, 1.5, 1.9, .6)
		}
	}

	// Neck and head.
	hc := p.neck.add(p.headU.mul(17)).add(p.headF.mul(4.2))
	s.cone(p.neck.sub(t.u.mul(2)), hc.sub(p.headU.mul(6)).sub(p.headF.mul(1.5)), 7.2, 6.2, 5, gSkin)
	h := Seg{s, hc, hc.add(p.headU), p.headU, p.headF, side, 1, gSkin}
	at := func(u, f, o float64) V { return hc.add(p.headU.mul(u)).add(p.headF.mul(f)).add(side.mul(o)) }
	el := func(u, f, o, ru, rf, ro, k float64, g int) *Prim {
		return s.push(&Prim{kind: kEll, c: at(u, f, o), u: h.u, f: h.f, s: side, r: V{ru, rf, ro}, k: k, group: g})
	}
	el(2, -1, 0, 9.6, 9.8, 7.5, 3, gSkin)
	el(-3.2, 2.6, 0, 7.6, 6.6, 5.9, 4, gSkin)
	el(-8.4, 5.4, 0, 2.6, 2.8, 3.2, 3, gSkin)
	s.cone(at(-6.6, 0, 5.4), at(-9, 4.6, 2), 1.6, 1.6, 3, gSkin)
	s.cone(at(-6.6, 0, -5.4), at(-9, 4.6, -2), 1.6, 1.6, 3, gSkin)
	// A plain head: only its shape and the ears, no facial features.
	el(-1.5, 5.2, 0, 7.6, 4.6, 5.4, 5, gSkin)
	for _, z := range []float64{1, -1} {
		el(-.6, -.8, 7.3*z, 3.1, 1.9, .9, .4, gSkin)
	}
	for i, z := range []float64{1, -1} {
		out := V{0, 0, z}
		// Shoulder girdle.
		sh := p.shoulder[i]
		s.cone(p.neck.add(p.headU.mul(5)).add(V{-2.5, 0, 3.4 * z}), sh.add(V{-3, 3.4, -4 * z}), 3.2, 3.6, 5, gSkin)
		s.cone(p.neck.add(V{4.2, -1, 2 * z}), sh.add(V{1.5, 3.6, -3 * z}), 1.3, 1.4, 1.6, gSkin)

		arm(s, p, i, out)
		leg(s, p, i, out)
	}

	// Shorts.
	w := t.at(.17, 0, 0)
	c := t.m(.04, -.3, 0, 13, 12.3, 17.4, 4)
	s.groups[gSkin] = s.groups[gSkin][:len(s.groups[gSkin])-1]
	c.group = gCloth
	c.cuts = [][2]V{{w, t.u}}
	s.push(c)
	for i, z := range []float64{1, -1} {
		g := s.seg(p.hip[i], p.knee[i], V{0, 1, 0}, V{0, 0, z}, gCloth)
		q := s.cone(g.at(-.1, -.4, .6), g.at(.66, -.3, .6), 11.2, 10.4, 4, gCloth)
		q.cuts = [][2]V{{g.at(.49, 0, 0), g.u.add(g.f.mul(.10)).norm()}}
	}
}

func arm(s *Scene, p Pose, i int, out V) {
	sh, e, w := p.shoulder[i], p.elbow[i], p.wrist[i]
	x := p.flex
	a := s.seg(sh, e, p.flexU[i], out, gSkin)
	s.cone(a.at(.05, 0, 0), a.at(1, 0, 0), 4.2, 3.4, 1.5, gSkin)
	a.mt(.12, -2.4, -1.2, .88, -2.2, -.8, 3.7, 3.4, 1.0)                              // triceps, long head
	a.mt(.16, -2.0, 2.4, .74, -2.0, 2.2, 3.3, 2.9, 1.0)                               // triceps, lateral head
	a.mt(.52, 0.6, 2.6, 1.0, 1.2, 2.0, 2.5, 2.1, 1.0)                                 // brachialis
	b := a.mt(.14+.03*x, 2.4, -.2, .96-.10*x, 2.0+.5*x, .1, 3.5+1.3*x, 3.7+.2*x, .35) // biceps
	_ = b
	// Deltoid: three heads.
	a.mt(-.16, 2.6, .2, .44, 2.3, 1.6, 4.0, 4.0, 1.0)
	a.mt(-.18, -.2, 2.4, .50, -.1, 2.9, 5.0, 3.6, 1.0)
	a.mt(-.16, -3.0, .6, .40, -2.0, 2.2, 3.8, 4.0, 1.0)

	f := s.seg(e, w, p.flexF[i], out, gSkin)
	s.cone(f.at(0, 0, 0), f.at(1, 0, 0), 3.7, 2.6, 2.4, gSkin)
	f.m(-.03, -1.7, 0, 2.4, 2.0, 2.1, 1.6)              // elbow
	f.mt(-.16, 1.2, 2.6, .66, .9, 1.7, 2.5, 2.3, 1.4)   // brachioradialis
	f.mt(-.04, .8, -2.2, .72, 1.1, -1.0, 3.0, 2.6, 1.4) // flexors
	f.mt(.0, -1.6, 1.2, .74, -1.0, .8, 2.5, 2.7, .6)    // extensors
	s.push(&Prim{kind: kEll, c: f.at(.98, 0, 0), u: f.u, f: f.f, s: f.o, r: V{3, 2.0, 2.9}, k: 1.5, group: gSkin})

	// Hand closed around the bar.
	if p.thumbsIn {
		f.o = f.o.mul(-1)
	}
	bar := p.bar[i]
	palm := f.at(1, 0, 0).add(f.u.mul(5.4)).sub(f.f.mul(.7))
	s.push(&Prim{kind: kEll, c: palm, u: f.u, f: f.f, s: f.o, r: V{5.4, 2.1, 4.4}, k: 1.6, group: gSkin})
	s.push(&Prim{kind: kEll, c: f.at(1, 1.3, 2.6).add(f.u.mul(3.4)), u: f.u, f: f.f, s: f.o, r: V{3.6, 1.9, 1.9}, k: 1.0, group: gSkin})
	ring := func(deg, r float64, o float64) V {
		q := deg * math.Pi / 180
		return bar.add(f.u.mul(r * math.Cos(q))).add(f.f.mul(r * math.Sin(q))).add(f.o.mul(o))
	}
	for j, o := range []float64{-3.5, -1.2, 1.1, 3.4} {
		r := []float64{.92, 1.0, 1.05, 1.0}[j]
		pts := []V{ring(-62, 3.4, o), ring(8, 3.3*r, o), ring(78, 3.0*r, o*.97), ring(142, 2.7*r, o*.94)}
		for n := 0; n < 3; n++ {
			k := .35
			if n == 0 {
				k = .5
			}
			s.cone(pts[n], pts[n+1], 1.18-.06*float64(n), 1.12-.06*float64(n), k, gSkin)
		}
	}
	s.cone(f.at(1, 1.6, 3.6).add(f.u.mul(3.2)), ring(168, 3.1, 4.4), 1.5, 1.3, .8, gSkin)
	s.cone(ring(168, 3.1, 4.4), ring(105, 3.9, 2.6), 1.3, 1.1, .4, gSkin)
}

func leg(s *Scene, p Pose, i int, out V) {
	h, k, a := p.hip[i], p.knee[i], p.ankle[i]
	front := V{.35, 1, 0}
	t := s.seg(h, k, front, out, gSkin)
	s.cone(t.at(0, 0, 0), t.at(1, 0, 0), 8.0, 5.4, 3, gSkin)
	t.mt(.0, 3.6, .3, .94, 2.6, .2, 4.8, 4.8, 1.2)      // rectus femoris
	t.mt(.05, 1.0, 4.2, .93, 1.4, 3.0, 5.2, 3.8, 1.2)   // vastus lateralis
	t.mt(.48, 1.6, -3.2, .99, 1.6, -3.0, 4.0, 3.4, 1.2) // vastus medialis
	t.mt(.02, -3.6, 1.6, .98, -2.4, 2.4, 4.4, 3.8, 1.6) // hamstrings
	t.mt(.02, -3.6, -2.4, .98, -2.4, -2.4, 4.4, 3.8, 1.6)
	c := s.seg(k, a, V{1, .1, 0}, out, gSkin)
	s.push(&Prim{kind: kEll, c: k.add(t.u.mul(2.6)).add(V{0, 1.4, 0}), u: V{0, 1, 0}, f: V{1, 0, 0}, s: V{0, 0, 1}, r: V{3.6, 3.0, 3.1}, k: 2.6, group: gSkin})
	s.cone(c.at(0, 0, 0), c.at(1, 0, 0), 5.4, 3.4, 2.5, gSkin)
	c.mt(.02, -2.8, -2.0, .62, -2.7, -1.6, 4.1, 4.0, 1.3) // calf
	c.mt(.02, -2.6, 2.2, .56, -2.5, 1.8, 4.0, 3.8, 1.3)
	c.mt(.06, 1.8, 1.7, .74, 1.0, .7, 2.6, 2.5, 1.3) // shin
	c.m(.98, 0, 1.8, 1.7, 1.6, 1.8, 1)
	c.m(.95, 0, -1.8, 1.7, 1.6, 1.8, 1)
	// Shoe: built around the ankle, 8.5 cm above the sole, and turned with the foot.
	fd := V{math.Cos(.12), 0, math.Sin(.12) * out[2]}
	fu := V{0, 1, 0}
	if p.toes != (V{}) {
		fd = p.toes.norm()
		fu = ortho(V{1, 0, 0}, fd)
	}
	fs := fd.cross(fu).mul(out[2])
	g := func(x, y, z float64) V {
		return a.add(fd.mul(x)).add(fu.mul(y - 8.5)).add(fs.mul(z))
	}
	s.cone(g(-3.2, 4.4, 0), g(4, 4.6, 0), 4.0, 4.3, 2, gShoe)
	s.cone(g(4, 4.6, 0), g(15.5, 3.2, .4), 4.3, 3.2, 3, gShoe)
	s.cone(g(-1, 8.2, 0), g(3, 6.5, 0), 4.2, 4.0, 2, gShoe)
	for _, q := range s.groups[gShoe][len(s.groups[gShoe])-3:] {
		q.cuts = [][2]V{{g(0, .6, 0), fu.mul(-1)}, {g(0, 9.6, 0), fu.sub(fd.mul(.25)).norm()}}
	}
	sole := s.push(&Prim{kind: kEll, c: g(5.6, 0, .3), u: fu, f: fd, s: fs, r: V{8, 14.2, 5.2}, group: gShoe})
	sole.cuts = [][2]V{{g(0, 2, 0), fu}, {g(0, -.7, 0), fu.mul(-1)}}
}
