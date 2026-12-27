package main

import "math"

var (
	side = V{0, 0, 1}
	yUp  = V{0, 1, 0}
	xFwd = V{1, 0, 0}
)

func (s *Scene) box(c, u, f V, a, b, w, r float64, g int) {
	s.push(&Prim{kind: kBox, c: c, u: u, f: f, s: u.cross(f).norm(), r: V{a, b, w}, r1: r, group: g})
}
func (s *Scene) beam(a, b V, r float64) { s.cone(a, b, r, r, 0, gMetal) }

// profile is a square steel tube from a to b; w is half its width.
func (s *Scene) profile(a, b V, w float64) {
	u := b.sub(a).norm()
	hint := xFwd
	if u[0]*u[0] > .8 {
		hint = yUp
	}
	s.box(mix(a, b, .5), u, ortho(hint, u), b.sub(a).len()/2, w, w, .5, gMetal)
}

// foot is a floor rail with rubber caps on both ends.
func (s *Scene) foot(a, b V) {
	s.profile(a, b, 2.6)
	u := b.sub(a).norm()
	for _, p := range []V{a, b} {
		s.box(p, u, ortho(yUp, u), 2.4, 3.1, 3.1, .8, gPad)
	}
}

// cushion is an upholstered pad on a thin board.
func (s *Scene) cushion(c, u, f V, a, w float64) {
	s.box(c, u, f, a, 3, w, 2.6, gPad)
	s.box(c.sub(f.mul(3.4)), u, f, a-1.6, .8, w-1.6, .3, gMetal)
}

func (s *Scene) cyl(c, u V, radius, half float64, g int) {
	s.push(&Prim{kind: kCyl, c: c, u: u, r: V{radius, half, 0}, r1: .35, group: g})
}
func (s *Scene) ring(c, u V, radius, inner, half float64, g int) {
	s.push(&Prim{kind: kCyl, c: c, u: u, r: V{radius, half, inner}, r1: .35, group: g})
}
func (s *Scene) knob(c, u V) {
	s.cyl(c, u, .9, 3.4, gMetal)
	s.cyl(c.add(u.mul(3.6)), u, 2.1, 1.3, gPad)
}

// disc is a weight plate with a rim, a recessed web and a hub.
func (s *Scene) disc(c V, radius, half float64) {
	s.cyl(c, side, radius-.4, half*.55, gPlate)
	s.ring(c, side, radius, radius*.84, half, gPlate)
	s.ring(c, side, radius*.36, 1, half, gPlate)
}

// barbell lies across the body; plate is the radius of the discs, at their distance from the middle.
func (s *Scene) barbell(c V, plate, at float64) {
	c[2] = 0
	s.cyl(c, side, 1.35, at, gMetal)
	for _, q := range []float64{1, -1} {
		z := func(d float64) V { return c.add(V{0, 0, (at + d) * q}) }
		s.cyl(z(-3), side, 2.9, .9, gMetal) // collar
		s.cyl(z(6), side, 2.2, 9, gMetal)   // sleeve
		s.disc(z(0), plate, 1.9)
		s.disc(z(4), plate*.72, 1.6)
		s.ring(z(7.4), side, 3.4, 1.5, 1.2, gMetal) // clamp
	}
}

// stack is a weight stack with guide rods; the top part is lifted by up cm.
func (s *Scene) stack(c V, up float64) {
	for i := 0; i < 13; i++ {
		y := 8 + 4.1*float64(i)
		if i > 7 {
			y += up
		}
		s.box(c.add(V{0, y, 0}), yUp, xFwd, 1.85, 5.5, 13, .4, gPlate)
	}
	for _, z := range []float64{9, -9} {
		s.cyl(c.add(V{0, 74, z}), yUp, 1.0, 72, gMetal)
	}
	s.cyl(c.add(V{0, 100 + up/2, 0}), yUp, .7, 42-up/2, gMetal) // cable
}

// dumbbell is held in the closed hand i.
func (s *Scene) dumbbell(p *Pose, i int) { s.dumbbellAt(p.bar[i], p.handAxis(i)) }

func (s *Scene) dumbbellAt(c, axis V) {
	s.cyl(c, axis, 1.5, 8, gMetal)
	for _, q := range []float64{1, -1} {
		s.cyl(c.add(axis.mul(9.2*q)), axis, 6.4, 2.6, gPlate)
		s.cyl(c.add(axis.mul(13.2*q)), axis, 5.0, 1.6, gPlate)
	}
}

// ezBar is the cambered curl bar through both hands.
func (s *Scene) ezBar(c V, plate float64) {
	at := func(z, d float64) V { return V{c[0], c[1] - d, z} }
	for _, q := range []float64{1, -1} {
		pts := []V{at(0, 2.5), at(5*q, 2.5), at(11*q, -1.5), at(19*q, 1.5), at(24*q, 0), at(38*q, 0)}
		for i := 0; i < len(pts)-1; i++ {
			s.beam(pts[i], pts[i+1], 1.35)
		}
		s.cyl(at(37*q, 0), side, 2.6, .9, gMetal)
		s.cyl(at(46*q, 0), side, 2.1, 8, gMetal)
		s.disc(at(41*q, 0), plate, 1.9)
		s.ring(at(45*q, 0), side, 3.3, 1.5, 1.2, gMetal)
	}
}

func (s *Scene) cable(a, b V) { s.cone(a, b, .5, .5, 0, gMetal) }

// pulley is a wheel in a small bracket; axis is its axle.
func (s *Scene) pulley(c, axis V) {
	s.ring(c, axis, 4.6, 3.2, 1.5, gPlate)
	s.cyl(c, axis, 3.4, .8, gMetal)
	s.cyl(c, axis, 1.1, 2.6, gMetal)
}

// column is a cable tower at c with a weight stack; d is the horizontal direction to the user.
// It returns the point where the cable leaves the pulley at the given height.
func (s *Scene) column(c, d V, height, lift float64) V {
	c[1] = 0
	w := d.cross(yUp)
	at := func(f, y, o float64) V { return c.add(d.mul(f)).add(yUp.mul(y)).add(w.mul(o)) }
	for i := 0; i < 13; i++ {
		y := 9 + 4.1*float64(i)
		if i > 7 {
			y += lift
		}
		s.box(at(0, y, 0), yUp, d, 1.85, 5.5, 12, .4, gPlate)
	}
	top := s.towerTop
	if top == 0 {
		top = 208
	}
	for _, o := range []float64{17, -17} {
		s.profile(at(0, 3, o), at(0, top, o), 2.4)
		s.cyl(at(0, top/2, o*.5), yUp, 1, top/2-3, gMetal)
	}
	low := 62 + lift
	s.cyl(at(0, (low+top)/2, 0), yUp, .7, (top-low)/2, gMetal)
	s.profile(at(0, top, -19), at(0, top, 19), 2.6)
	s.foot(at(0, 2.8, -22), at(0, 2.8, 22))
	s.profile(at(0, 2.8, 0), at(16, 2.8, 0), 2.4)
	s.profile(at(12, 3, 0), at(12, top, 0), 2.2)
	s.profile(at(0, top, 0), at(14, top, 0), 2.4)
	s.box(at(12, height, 0), yUp, d, 6, 3.4, 3.4, .8, gPlate)
	s.pulley(at(19, height, 0), w)
	return at(23.2, height, 0)
}

// bench stands on two feet; the pad's upper surface passes through c, u is its long direction.
func (s *Scene) bench(c, u V, half float64) {
	n := ortho(yUp, u)
	s.cushion(c.sub(n.mul(3)), u, n, half, 14)
	for _, q := range []float64{-.72, .72} {
		top := c.add(u.mul(half * q)).sub(n.mul(7))
		foot := V{top[0], 2.8, top[2]}
		s.profile(top, foot, 2.4)
		across := yUp.cross(u).norm().mul(20)
		s.foot(foot.sub(across), foot.add(across))
	}
	a, b := c.add(u.mul(-half*.72)), c.add(u.mul(half*.72))
	s.profile(V{a[0], 12, a[2]}, V{b[0], 12, b[2]}, 2)
}

// seat is an adjustable bench: a seat pad and a back pad leaning along the trunk p.
func (s *Scene) seat(p *Pose, backHalf float64) {
	back := p.pelvis.sub(p.front.mul(13.6)).add(p.up.mul(backHalf - 6))
	s.cushion(back, p.up, p.front, backHalf, 14)
	y := p.pelvis[1] - 13.5
	x := p.pelvis[0] + 9
	s.cushion(V{x, y, 0}, xFwd, yUp, 17, 15)
	s.profile(V{x, y - 4, 0}, V{x, 5, 0}, 2.6)
	low := p.pelvis.sub(p.front.mul(18.5)).add(p.up.mul(8))
	high := back.sub(p.front.mul(5)).add(p.up.mul(backHalf * .35))
	s.profile(high, V{math.Min(high[0], low[0]) - 6, 5, 0}, 2.2)
	rear := math.Min(high[0], low[0]) - 12
	s.profile(V{rear, 2.8, 0}, V{x + 12, 2.8, 0}, 2.6)
	s.foot(V{rear, 2.8, -22}, V{rear, 2.8, 22})
	s.foot(V{x + 12, 2.8, -22}, V{x + 12, 2.8, 22})
}

// roller is a foam pad on an axle across the body.
func (s *Scene) roller(c V, half, r float64) {
	s.cyl(c, side, 1.2, half+2, gMetal)
	s.cyl(c, side, r, half, gPad)
}

// mat lies on the floor under the figure.
func (s *Scene) mat(x0, x1 float64) {
	s.box(V{(x0 + x1) / 2, -1.2, 0}, xFwd, yUp, (x1-x0)/2, 1.2, 34, .8, gPad)
}
