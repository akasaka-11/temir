package main

// Exercise describes one movement. scene gets x from 0 (start) to 1 (end of the effort).
type Exercise struct {
	scene  func(x float64) *Scene
	az, el float64 // camera: 0 = from the front, 90 = from the left side, 180 = from behind
	loop   bool    // a cycle such as running: x runs from 0 to 1 and starts again
}

var exercises = map[string]Exercise{
	"preacher_curl": {scene: preacherCurl, az: 30, el: 19},
	"squat":         {scene: squat, az: 38, el: 9},
	"pec_deck":      {scene: pecDeck, az: 34, el: 13},
	// Not exercises: the body itself, to check the muscles.
	"body_front": {scene: standing, az: 20, el: 4},
	"body_side":  {scene: standing, az: 80, el: 4},
	"body_back":  {scene: standing, az: 200, el: 4},
	"pull_up":    {scene: pullUp, az: 212, el: 6},
}

func preacherCurl(x float64) *Scene {
	s := &Scene{}
	const lean, upper = 17.0, -43.0
	fore := lerp(-30, 96, x)
	p := trunk(V{0, 51, 0}, lean)
	p.flex = [2]float64{x, x}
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
	pad := mix(p.shoulder[0], p.elbow[0], .62).add(under.mul(8.2))
	pad[2] = 0
	s.cushion(pad, along, under.mul(-1), 17, 25)
	s.cushion(V{-3, 38, 0}, xFwd, yUp, 17, 15)
	// Seat post in its sleeve, and the post of the arm pad.
	s.profile(V{-3, 34, 0}, V{-3, 5, 0}, 2.2)
	s.profile(V{-3, 22, 0}, V{-3, 5, 0}, 3)
	s.knob(V{-3, 18, 3}, side)
	foot := V{pad[0] + 1, 5, 0}
	s.profile(pad.add(under.mul(4)), foot, 2.2)
	s.profile(V{foot[0], 34, 0}, foot, 3)
	s.knob(V{foot[0], 29, 3}, side)
	s.profile(V{-20, 2.8, 0}, V{foot[0] + 12, 2.8, 0}, 2.6)
	s.foot(V{-20, 2.8, -20}, V{-20, 2.8, 20})
	s.foot(V{foot[0] + 12, 2.8, -26}, V{foot[0] + 12, 2.8, 26})
	s.barbell(p.bar[0], 11, 46)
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
	p.grip(bar, 36, V{1, .2, 0}, V{-.5, -1, .1})
	body(s, p)
	s.barbell(bar, 20, 66)
	return s
}

// pullUp: x = 0 hanging, 1 with the chin over the bar.
func pullUp(x float64) *Scene {
	s := &Scene{}
	const top = barTop
	lean := lerp(2, -12, x)
	shoulder := lerp(148.5, 193, x)
	p := trunk(V{lerp(-1, 1, x), shoulder - 44.5, 0}, lean)
	for i := range p.shoulder {
		p.shoulder[i] = p.shoulder[i].add(V{0, lerp(4, 0, x), 0})
	}
	p.feet(p.pelvis[0]-24, p.pelvis[1]-62, 7, .05, V{1, 0, 0})
	p.toes = [2]V{{-.45, -1, 0}, {-.45, -1, 0}}
	bar := V{0, top, 0}
	p.grip(bar, 34, V{1, 0, 0}, V{lerp(.25, -.1, x), lerp(-.3, -1.2, x), 1})
	body(s, p)
	powerTower(s, 1)
	return s
}

func standing(x float64) *Scene {
	s := &Scene{}
	p := trunk(V{0, 89.5, 0}, 2)
	p.feet(0, 8.5, 13, .1, V{1, 0, 0})
	p.grip(V{lerp(8, 24, x), lerp(82, 118, x), 0}, 38, V{-.2, 0, 1}, V{-1, 0, .6})
	body(s, p)
	return s
}

// pecDeck: x = 0 arms open, 1 handles together in front of the chest.
func pecDeck(x float64) *Scene {
	s := &Scene{}
	const lean, reach, top = -5.0, 55.0, 142.0
	p := trunk(V{0, 52, 0}, lean)
	p.headU, p.headF = rot(90), rot(0)
	p.feet(43, 8.5, 19, .12, V{.2, 1, 0})
	level := p.shoulder[0][1] - 5
	turn := lerp(88, -11.5, x)
	for i, z := range []float64{1, -1} {
		p.shoulder[i] = p.shoulder[i].add(V{lerp(-1.5, 2.5, x), 0, 0})
		d, ahead := rot(turn), V{}
		out := V{d[0], 0, d[1] * z}
		ahead = V{d[1], 0, -d[0] * z} // where the handle moves to
		pivot := V{0, top, 17 * z}
		bar := V{pivot[0] + out[0]*reach, level, pivot[2] + out[2]*reach}
		p.hold(i, bar, ahead, ahead.mul(-1).add(V{0, -.45, 0}))

		// Swing arm: from the pivot above the shoulder out and down to the handle.
		knee := V{bar[0], top - 1, bar[2]}
		s.cyl(pivot, yUp, 4.6, 4.2, gMetal)
		s.cyl(pivot.add(V{0, 4.4, 0}), yUp, 3, .9, gPlate)
		s.profile(pivot, knee, 2.4)
		s.beam(knee, V{bar[0], level - 12, bar[2]}, 1.5)
		s.cyl(bar, yUp, 1.9, 8.5, gPad)
		s.cyl(V{bar[0], level - 12, bar[2]}, yUp, 2.4, 1.2, gPad)
	}
	body(s, p)

	up, front := rot(90-lean), rot(-lean)
	s.cushion(p.pelvis.add(up.mul(27)).sub(front.mul(15.5)), up, front, 27, 14)
	s.cushion(V{6, 38.5, 0}, xFwd, yUp, 19, 17)
	s.profile(V{4, 34, 0}, V{4, 5, 0}, 2.4)
	s.profile(V{4, 20, 0}, V{4, 5, 0}, 3.2)
	s.knob(V{4, 16, 3.2}, side)
	// Frame.
	s.profile(V{-29, 3, 0}, V{-29, top + 2, 0}, 3.4)
	s.profile(V{-20, 62, 0}, V{-29, 62, 0}, 2)
	s.profile(V{-20, 92, 0}, V{-29, 92, 0}, 2)
	s.profile(V{-29, top, 0}, V{-4, top, 0}, 3)
	s.profile(V{0, top, -17}, V{0, top, 17}, 2.6)
	s.profile(V{-62, 2.8, 0}, V{30, 2.8, 0}, 2.8)
	s.foot(V{30, 2.8, -24}, V{30, 2.8, 24})
	s.foot(V{-62, 2.8, -28}, V{-62, 2.8, 28})
	// Weight stack behind the back, in its own frame.
	s.stack(V{-47, 0, 0}, 16*x)
	s.profile(V{-62, top + 2, 0}, V{-29, top + 2, 0}, 3)
	for _, z := range []float64{18, -18} {
		s.profile(V{-47, 3, z}, V{-47, top + 2, z}, 2)
	}
	s.profile(V{-47, top + 2, -18}, V{-47, top + 2, 18}, 2.4)
	s.profile(V{-47, 3, -18}, V{-47, 3, 18}, 2.4)
	return s
}

const barTop = 214.0 // height of the pull-up bar

// powerTower holds the pull-up bar in front of its posts; the ends of the bar are bent down.
// With d = 1 the posts stand before the figure, with -1 behind it.
func powerTower(s *Scene, d float64) {
	const top = barTop
	s.beam(V{0, top, -50}, V{0, top, 50}, 1.5)
	for _, q := range []float64{1, -1} {
		at := func(x, y, z float64) V { return V{x * d, y, z * q} }
		s.beam(at(0, top, 50), at(-4, top-7, 64), 1.5)
		s.cone(at(-1.6, top-3, 56), at(-4, top-7, 64), 2.1, 2.1, 0, gPad)
		s.profile(at(0, top+.6, 47), at(44, top+.6, 47), 2.2)
		s.profile(at(44, top+3, 47), at(44, 3, 47), 2.8)
		s.profile(at(16, top, 47), at(44, top-28, 47), 1.8)
		s.foot(at(-38, 2.8, 47), at(58, 2.8, 47))
		s.profile(at(12, 5, 47), at(43, 40, 47), 1.8)
	}
	s.profile(V{44 * d, top - 10, -47}, V{44 * d, top - 10, 47}, 2.2)
	s.profile(V{44 * d, 48, -47}, V{44 * d, 48, 47}, 2.2)
	s.profile(V{56 * d, 2.8, -47}, V{56 * d, 2.8, 47}, 2.2)
}
