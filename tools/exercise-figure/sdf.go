package main

import "math"

type V [3]float64

func (a V) add(b V) V       { return V{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a V) sub(b V) V       { return V{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func (a V) mul(s float64) V { return V{a[0] * s, a[1] * s, a[2] * s} }
func (a V) dot(b V) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func (a V) len() float64    { return math.Sqrt(a.dot(a)) }
func (a V) norm() V         { return a.mul(1 / a.len()) }
func (a V) cross(b V) V {
	return V{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
func mix(a, b V, t float64) V { return a.add(b.sub(a).mul(t)) }
func ortho(h, u V) V          { return h.sub(u.mul(h.dot(u))).norm() }

const (
	kEll = iota
	kCone
	kBox
	kCyl
)

type Prim struct {
	kind       int
	c, u, f, s V
	r          V
	b          V
	r1, r2     float64
	k          float64
	group      int
	bc         V
	br         float64
	cuts       [][2]V
}

func (p *Prim) dist(q V) float64 {
	var d float64
	switch p.kind {
	case kEll:
		o := q.sub(p.c)
		x, y, z := o.dot(p.u), o.dot(p.f), o.dot(p.s)
		a, b, c := x/p.r[0], y/p.r[1], z/p.r[2]
		k0 := math.Sqrt(a*a + b*b + c*c)
		a, b, c = a/p.r[0], b/p.r[1], c/p.r[2]
		k1 := math.Sqrt(a*a + b*b + c*c)
		if k1 < 1e-9 {
			d = -math.Min(p.r[0], math.Min(p.r[1], p.r[2]))
		} else {
			d = k0 * (k0 - 1) / k1
		}
	case kCone:
		pa, ba := q.sub(p.c), p.b.sub(p.c)
		t := math.Max(0, math.Min(1, pa.dot(ba)/ba.dot(ba)))
		d = pa.sub(ba.mul(t)).len() - (p.r1 + (p.r2-p.r1)*t)
	case kBox:
		o := q.sub(p.c)
		x, y, z := math.Abs(o.dot(p.u))-p.r[0]+p.r1, math.Abs(o.dot(p.f))-p.r[1]+p.r1, math.Abs(o.dot(p.s))-p.r[2]+p.r1
		m := math.Min(math.Max(x, math.Max(y, z)), 0)
		x, y, z = math.Max(x, 0), math.Max(y, 0), math.Max(z, 0)
		d = m + math.Sqrt(x*x+y*y+z*z) - p.r1
	case kCyl:
		o := q.sub(p.c)
		h := o.dot(p.u)
		rad := math.Sqrt(math.Max(0, o.dot(o)-h*h))
		x, y := rad-p.r[0]+p.r1, math.Abs(h)-p.r[1]+p.r1
		d = math.Min(math.Max(x, y), 0) + math.Hypot(math.Max(x, 0), math.Max(y, 0)) - p.r1
	}
	for _, c := range p.cuts {
		d = math.Max(d, q.sub(c[0]).dot(c[1]))
	}
	return d
}

type Scene struct {
	groups [][]*Prim
}

func (s *Scene) push(p *Prim) *Prim {
	for len(s.groups) <= p.group {
		s.groups = append(s.groups, nil)
	}
	switch p.kind {
	case kEll:
		p.bc, p.br = p.c, math.Max(p.r[0], math.Max(p.r[1], p.r[2]))
	case kCone:
		p.bc = mix(p.c, p.b, .5)
		p.br = p.b.sub(p.c).len()/2 + math.Max(p.r1, p.r2)
	case kBox:
		p.bc, p.br = p.c, p.r.len()
	case kCyl:
		p.bc, p.br = p.c, math.Hypot(p.r[0], p.r[1])
	}
	s.groups[p.group] = append(s.groups[p.group], p)
	return p
}

// eval returns the distance and the closest group.
func (s *Scene) eval(q V) (float64, int) {
	best, id := 1e9, -1
	for g, ps := range s.groups {
		d := 1e9
		for _, p := range ps {
			lim := d
			if best < lim {
				lim = best
			}
			if q.sub(p.bc).len()-p.br > lim+p.k+1 {
				continue
			}
			e := p.dist(q)
			if p.k > 0 && d < 1e8 {
				h := math.Max(p.k-math.Abs(d-e), 0) / p.k
				d = math.Min(d, e) - h*h*p.k/4
			} else {
				d = math.Min(d, e)
			}
		}
		if d < best {
			best, id = d, g
		}
	}
	return best, id
}
