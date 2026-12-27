package main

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
