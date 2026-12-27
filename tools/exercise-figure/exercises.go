package main

// Exercise describes one movement. scene gets x from 0 (start) to 1 (end of the effort).
type Exercise struct {
	scene  func(x float64) *Scene
	az, el float64 // camera: 0 = from the front, 90 = from the left side, 180 = from behind
	size   float64 // visible height, cm
	center V
}

var exercises = map[string]Exercise{
	"preacher_curl": {preacherCurl, 30, 19, 156, V{15, 60, -5.5}},
	"squat":         {squat, 38, 9, 196, V{0, 86, 0}},
	"pull_up":       {pullUp, 212, 6, 238, V{0, 114, 0}},
}

func preacherCurl(x float64) *Scene {
	s := &Scene{}
	const lean, upper = 17.0, -43.0
	fore := lerp(-30, 96, x)
	p := trunk(V{0, 51, 0}, lean)
	p.flex = x
	for i, z := range []float64{1, -1} {
		p.hip[i][0] += 2
		p.knee[i], p.ankle[i] = V{43, 48.5, 15.5 * z}, V{38, 8.5, 16 * z}
		p.shoulder[i] = p.shoulder[i].add(rot(-lean).mul(2))
		d := rot(upper).mul(upperArm)
		d[2] = -3.2 * z
		p.elbow[i] = p.shoulder[i].add(d)
		p.wrist[i] = p.elbow[i].add(rot(fore).mul(foreArm))
		p.flexU[i], p.flexF[i] = rot(upper+90), rot(fore+90)
		p.bar[i] = p.wrist[i].add(rot(fore).mul(8)).add(p.flexF[i].mul(2.5))
	}
	body(s, p)

	along, under := rot(upper), rot(upper-90)
	pad := mix(p.shoulder[0], p.elbow[0], .62).add(under.mul(8.4))
	pad[2] = 0
	s.box(pad, along, under, 17, 3.2, 25, 2.2, gPad)
	s.box(V{-3, 38, 0}, V{1, 0, 0}, V{0, 1, 0}, 17, 3.2, 15, 2.2, gPad)
	s.beam(V{-3, 35, 0}, V{-3, 3, 0}, 2.4)
	s.beam(pad.add(under.mul(3)), V{pad[0] - 2, 3, 0}, 2.4)
	s.beam(V{-20, 2.6, 0}, V{pad[0] + 14, 2.6, 0}, 2.4)
	s.beam(V{-20, 2.4, -17}, V{-20, 2.4, 17}, 2.4)
	s.beam(V{pad[0] + 14, 2.4, -20}, V{pad[0] + 14, 2.4, 20}, 2.4)
	s.barbell(p.bar[0], 10.5, 52)
	return s
}

// squat: x = 0 standing, 1 at the bottom. The bar stays above the middle of the foot.
func squat(x float64) *Scene {
	s := &Scene{}
	lean := lerp(9, 41, x)
	p := trunk(V{lerp(3, -20, x), lerp(89.5, 47, x), 0}, lean)
	p.headU, p.headF = rot(90-lean*.35), rot(-lean*.35)
	p.feet(0, 8.5, 17, .30, V{1, 0, 0})
	bar := p.pelvis.add(rot(90 - lean).mul(47)).sub(rot(-lean).mul(10.5))
	p.grip(bar, 36, V{1, .2, 0}, V{-.5, -1, .1}, true)
	body(s, p)
	s.barbell(bar, 20, 66)
	return s
}

// pullUp: x = 0 hanging, 1 with the chin over the bar.
func pullUp(x float64) *Scene {
	s := &Scene{}
	const top = 214.0
	lean := lerp(2, -12, x)
	shoulder := lerp(147, 193, x)
	p := trunk(V{lerp(-1, 1, x), shoulder - 44.5, 0}, lean)
	for i := range p.shoulder {
		p.shoulder[i] = p.shoulder[i].add(V{0, lerp(4, 0, x), 0})
	}
	p.feet(p.pelvis[0]-24, p.pelvis[1]-62, 7, .05, V{1, 0, 0})
	p.toes = V{-.45, -1, 0}
	bar := V{0, top, 0}
	p.grip(bar, 34, V{1, 0, 0}, V{lerp(.25, -.1, x), lerp(-.3, -1.2, x), 1}, true)
	body(s, p)
	s.beam(V{bar[0], top, -62}, V{bar[0], top, 62}, 1.5)
	for _, z := range []float64{62, -62} {
		s.beam(V{bar[0], top + 3, z}, V{bar[0], 3, z}, 2.6)
		s.beam(V{bar[0] - 28, 2.6, z}, V{bar[0] + 28, 2.6, z}, 2.6)
	}
	return s
}
