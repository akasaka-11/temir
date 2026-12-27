package main

var side = V{0, 0, 1}

func (s *Scene) box(c, u, f V, a, b, w, r float64, g int) {
	s.push(&Prim{kind: kBox, c: c, u: u, f: f, s: side, r: V{a, b, w}, r1: r, group: g})
}
func (s *Scene) beam(a, b V, r float64) { s.cone(a, b, r, r, 0, gMetal) }
func (s *Scene) disc(c V, radius, half float64, g int) {
	s.push(&Prim{kind: kCyl, c: c, u: side, r: V{radius, half, 0}, r1: .6, group: g})
}

// barbell lies across the body; plate is the radius of the discs, at their distance from the middle.
func (s *Scene) barbell(c V, plate, at float64) {
	c[2] = 0
	s.push(&Prim{kind: kCyl, c: c, u: side, r: V{1.35, at + 9, 0}, r1: .3, group: gMetal})
	for _, q := range []float64{1, -1} {
		s.disc(c.add(V{0, 0, at * q}), plate, 1.7, gPlate)
		s.disc(c.add(V{0, 0, (at + 3.2) * q}), 3, 2.2, gMetal)
	}
}
