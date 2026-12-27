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
	kTri  // triangle c, b, u with half thickness r at its corners
	kMany // several parts drawn as one shape
	kLoft // stack of ellipses along u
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
	parts      []*Prim
	label      int
	grow       float64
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
		if in := p.r[2]; in > 0 { // ring
			rad = math.Abs(rad-(p.r[0]+in)/2) + (p.r[0]+in)/2
		}
		x, y := rad-p.r[0]+p.r1, math.Abs(h)-p.r[1]+p.r1
		d = math.Min(math.Max(x, y), 0) + math.Hypot(math.Max(x, 0), math.Max(y, 0)) - p.r1
	case kTri:
		d = triDist(q, p)
	case kMany:
		d = 1e9
		for _, e := range p.parts {
			if q.sub(e.bc).len()-e.br > d {
				continue
			}
			d = math.Min(d, e.dist(q))
		}
	case kLoft:
		o := q.sub(p.c)
		h, fw := straight(o.dot(p.u), o.dot(p.f), p.r1)
		c := math.Max(trunkU[0], math.Min(trunkU[len(trunkU)-1], h))
		rf, ro, fc := trunkAt(c)
		rf, ro = rf+p.grow, ro+p.grow
		x, y := (fw-fc)/rf, o.dot(p.s)/ro
		w := (h - c) / 6.5 // rounded ends instead of flat ones
		k0 := math.Sqrt(x*x + y*y + w*w)
		k1 := math.Sqrt(x*x/rf/rf + y*y/ro/ro + w*w/6.5/6.5)
		if k1 < 1e-9 {
			d = -math.Min(rf, ro)
		} else {
			d = k0 * (k0 - 1) / k1
		}
		if p.r1 != 0 {
			d *= .72 // the curl squeezes space on its inner side
		}
	}
	for _, c := range p.cuts {
		d = math.Max(d, q.sub(c[0]).dot(c[1]))
	}
	return d
}

type Scene struct {
	groups [][]*Prim
	labels int
	now    tag   // muscle of the shapes added next
	tags   []tag // by label
	// towerTop is the height of the next cable tower; 0 = the usual 208 cm.
	towerTop float64
	pose     *Pose // the figure, for the export of poses
}

func (p *Prim) bound() {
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
	case kTri:
		p.bc = p.c.add(p.b).add(p.u).mul(1. / 3)
		p.br = math.Max(p.c.sub(p.bc).len(), math.Max(p.b.sub(p.bc).len(), p.u.sub(p.bc).len())) + math.Max(p.r[0], math.Max(p.r[1], p.r[2]))
	case kMany:
		lo, hi := V{1e9, 1e9, 1e9}, V{-1e9, -1e9, -1e9}
		for _, e := range p.parts {
			e.bound()
			for k := range lo {
				lo[k], hi[k] = math.Min(lo[k], e.bc[k]), math.Max(hi[k], e.bc[k])
			}
		}
		p.bc = mix(lo, hi, .5)
		for _, e := range p.parts {
			p.br = math.Max(p.br, e.bc.sub(p.bc).len()+e.br)
		}
	case kLoft:
		p.bc, p.br = p.c.add(p.u.mul(21)), 46+p.grow
	}
}

func (s *Scene) push(p *Prim) *Prim {
	s.labels++
	p.label = s.labels
	for len(s.tags) <= p.label {
		s.tags = append(s.tags, tag{})
	}
	s.tags[p.label] = s.now
	for len(s.groups) <= p.group {
		s.groups = append(s.groups, nil)
	}
	p.bound()
	s.groups[p.group] = append(s.groups[p.group], p)
	return p
}

// along keeps only the parts that a ray of radius r can touch.
func (s *Scene) along(o, dir V, r float64) *Scene {
	off := func(c V) float64 {
		d := c.sub(o)
		return d.sub(dir.mul(d.dot(dir))).len()
	}
	out := &Scene{groups: make([][]*Prim, len(s.groups))}
	for g, ps := range s.groups {
		for _, p := range ps {
			if off(p.bc) > p.br+p.k+r {
				continue
			}
			if p.kind == kMany {
				q := *p
				q.parts = nil
				for _, e := range p.parts {
					if off(e.bc) < e.br+p.k+r+1 {
						q.parts = append(q.parts, e)
					}
				}
				if len(q.parts) == 0 {
					continue
				}
				p = &q
			}
			out.groups[g] = append(out.groups[g], p)
		}
	}
	return out
}

// eval returns the distance, the closest group and the closest part in it.
func (s *Scene) eval(q V) (float64, int, int) {
	best, id, label := 1e9, -1, 0
	for g, ps := range s.groups {
		d, raw, lab := 1e9, 1e9, 0
		for _, p := range ps {
			lim := d
			if best < lim {
				lim = best
			}
			if q.sub(p.bc).len()-p.br > lim+p.k+1 {
				continue
			}
			e := p.dist(q)
			if e < raw {
				raw, lab = e, p.label
			}
			if p.k > 0 && d < 1e8 {
				h := math.Max(p.k-math.Abs(d-e), 0) / p.k
				d = math.Min(d, e) - h*h*p.k/4
			} else {
				d = math.Min(d, e)
			}
		}
		if d < best {
			best, id, label = d, g, lab
		}
	}
	return best, id, label
}

// triDist is the distance to a triangle whose thickness changes between its corners.
func triDist(q V, p *Prim) float64 {
	a, b, c := p.c, p.b, p.u
	ab, ac, ap := b.sub(a), c.sub(a), q.sub(a)
	d1, d2 := ab.dot(ap), ac.dot(ap)
	at := func(v, w float64) float64 {
		cp := a.add(ab.mul(v)).add(ac.mul(w))
		return q.sub(cp).len() - (p.r[0]*(1-v-w) + p.r[1]*v + p.r[2]*w)
	}
	if d1 <= 0 && d2 <= 0 {
		return at(0, 0)
	}
	bp := q.sub(b)
	d3, d4 := ab.dot(bp), ac.dot(bp)
	if d3 >= 0 && d4 <= d3 {
		return at(1, 0)
	}
	vc := d1*d4 - d3*d2
	if vc <= 0 && d1 >= 0 && d3 <= 0 {
		return at(d1/(d1-d3), 0)
	}
	cp := q.sub(c)
	d5, d6 := ab.dot(cp), ac.dot(cp)
	if d6 >= 0 && d5 <= d6 {
		return at(0, 1)
	}
	vb := d5*d2 - d1*d6
	if vb <= 0 && d2 >= 0 && d6 <= 0 {
		return at(0, d2/(d2-d6))
	}
	va := d3*d6 - d5*d4
	if va <= 0 && d4-d3 >= 0 && d5-d6 >= 0 {
		w := (d4 - d3) / ((d4 - d3) + (d5 - d6))
		return at(1-w, w)
	}
	n := 1 / (va + vb + vc)
	return at(vb*n, vc*n)
}
