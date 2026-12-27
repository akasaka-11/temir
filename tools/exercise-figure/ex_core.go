package main

import "math"

func init() {
	add := func(name string, az, el float64, f func(float64) *Scene) {
		exercises[name] = Exercise{scene: f, az: az, el: el}
	}
	add("plank", 64, 14, plank)
	add("crunch", 60, 18, crunch)
	add("hanging_leg_raise", 52, 6, hangingLegRaise)
	add("cable_crunch", 62, 12, cableCrunch)
	add("russian_twist", 14, 22, russianTwist)
	add("ab_wheel_rollout", 64, 14, abWheel)
	add("wrist_curl", 18, 20, wristCurl)
	add("kettlebell_swing", 52, 10, kettlebellSwing)
	add("clean_and_press", 40, 8, cleanAndPress)
}

func plank(x float64) *Scene {
	s := &Scene{}
	s.mat(-104, 76)
	const ax, ay = -84.0, 14.0
	lean := lerp(73, 81.3, x)
	sh := V{ax + lerp(121, 124.5, x), 34.5, 0}
	p := trunk(V{}, lean)
	at := mix(p.shoulder[0], p.shoulder[1], .5)
	p.shift(sh.sub(at))
	p.lookAt(lean - 4)
	for i, z := range []float64{1, -1} {
		p.foot(i, V{ax, ay, 9 * z}, V{0, -1, 0})
		p.toes[i] = V{.18, -1, 0}
		p.armDeg(i, -89, -1, 1, V{0, 0, -z})
	}
	body(s, p)
	return s
}

func crunch(x float64) *Scene {
	s := &Scene{}
	s.mat(-88, 72)
	p := curled(V{0, 12, 0}, lerp(-90, -86, x), lerp(2, 44, x))
	top := lerp(-88, -42, x)
	p.lookAt(top + 12)
	p.feet(38, ankleUp, 12, .14, V{.25, 1, 0})
	head := p.neck.add(p.headU.mul(14))
	if low := 11.5 - head[1]; low > 0 {
		head[1] += low
		p.neck[1] += low * .6
	}
	for i, z := range []float64{1, -1} {
		// Fingertips at the temples, elbows wide.
		p.place(i, head.add(V{0, 0, 10.5 * z}).sub(p.headF.mul(1)), p.headU.mul(.8).sub(p.headF.mul(.6)).norm(), V{0, 0, -z}, V{0, .15, z})
	}
	body(s, p)
	return s
}

func hangingLegRaise(x float64) *Scene {
	s := &Scene{}
	p := curled(V{0, 100, 0}, lerp(3, -20, x), lerp(0, 24, x))
	at := mix(p.shoulder[0], p.shoulder[1], .5)
	p.shift(V{lerp(0, -4, x), 151.5, 0}.sub(at))
	p.lookAt(lerp(0, 8, x))
	thighDeg := lerp(-88, 6, x)
	for i := range p.hip {
		p.legDeg(i, thighDeg, thighDeg-lerp(4, 14, x), rot(thighDeg+90))
		p.toes[i] = rot(thighDeg + 40)
	}
	p.grip(V{0, barTop, 0}, 26, xFwd, V{.2, -.4, 1})
	body(s, p)
	powerTower(s, -1)
	return s
}

// kneel puts knee i on the floor under the hip; the shin lies behind it.
func (p *Pose) kneel(i int, knee V) {
	p.knee[i] = p.hip[i].add(knee.sub(p.hip[i]).norm().mul(thigh))
	p.ankle[i] = p.knee[i].add(V{-1, .06, 0}.norm().mul(shank))
	p.kneeF[i] = V{1, -1, 0}
	p.toes[i] = V{-.75, -.65, 0}
}

func cableCrunch(x float64) *Scene {
	s := &Scene{}
	const kx = 6.0
	hip := V{lerp(-3, -13, x), 0, 0}
	hip[1] = 6 + math.Sqrt(thigh*thigh-(kx-hip[0])*(kx-hip[0]))
	p := curled(hip, lerp(6, 28, x), lerp(6, 68, x))
	top := lerp(12, 96, x)
	p.lookAt(top * .95)
	head := p.neck.add(p.headU.mul(13))
	for i, z := range []float64{1, -1} {
		p.kneel(i, V{kx, 6, 10 * z})
		p.hold(i, head.add(p.headF.mul(13)).add(V{0, 0, 9 * z}), V{0, 0, -z}.sub(p.headF.mul(.3)), p.headU.mul(-1).add(p.headF.mul(.7)).add(V{0, 0, .5 * z}))
	}
	body(s, p)
	exit := s.column(V{86, 0, 0}, V{-1, 0, 0}, 190, 26*x)
	m := mix(p.bar[0], p.bar[1], .5)
	tip := m.add(exit.sub(m).norm().mul(20))
	s.cable(exit, tip)
	s.rope(&p, tip)
	s.mat(-52, 34)
	return s
}

func russianTwist(x float64) *Scene {
	s := &Scene{}
	s.mat(-58, 84)
	t := 2*x - 1 // -1 = turned to the right side, 1 = to the left
	p := curled(V{0, 12.5, 0}, -42, 16)
	p.lookAt(-6)
	c := mix(p.shoulder[0], p.shoulder[1], .5)
	for i, z := range []float64{1, -1} {
		p.foot(i, V{63, 15, 7 * z}, V{.25, 1, 0})
		p.toes[i] = rot(28)
		// The shoulder on the side of the turn moves back, the other one forward.
		a := 26 * t * math.Pi / 180
		p.shoulder[i] = c.add(V{-18.6 * math.Sin(a) * z, 0, 18.6 * math.Cos(a) * z})
	}
	b := t * 58 * math.Pi / 180
	hands := c.add(V{37 * math.Cos(b), lerp(-13, -25, t*t), 37 * math.Sin(b)})
	across := V{-math.Sin(b), 0, math.Cos(b)}
	for i, z := range []float64{1, -1} {
		p.hold(i, hands.add(across.mul(8.5*z)), across.mul(-z), V{-.2, -1, .5 * z})
	}
	body(s, p)
	s.dumbbellAt(hands, across)
	return s
}

func abWheel(x float64) *Scene {
	s := &Scene{}
	a := lerp(98, 47, x)
	knee := V{0, 6, 0}
	p := curled(knee.add(rot(a).mul(thigh)), lerp(52, 82, x), lerp(18, 3, x))
	p.lookAt(lerp(72, 80, x))
	for i, z := range []float64{1, -1} {
		p.kneel(i, V{0, 6, 9.5 * z})
	}
	const wheel = 10.0
	sh := p.shoulder[0]
	dy := sh[1] - wheel
	c := V{sh[0] + math.Sqrt(math.Max(0, 59.5*59.5-dy*dy)), wheel, 0}
	p.grip(c, 12, V{-.4, -1, 0}, V{-.3, -.2, 1})
	body(s, p)
	s.cyl(c, side, 1.6, 19, gPad)
	s.cyl(c, side, wheel, 2.6, gPlate)
	s.ring(c, side, wheel, wheel-2, 3.2, gPad)
	s.mat(-56, 26)
	return s
}

func wristCurl(x float64) *Scene {
	s := &Scene{}
	p := curled(V{0, 56, 0}, 26, 16)
	p.lookAt(48)
	p.feet(40, ankleUp, 13, .1, V{.1, 1, 0})
	var bar V
	for i, z := range []float64{1, -1} {
		// Forearms rest on the thighs, only the wrists move.
		knee := p.knee[i].add(V{0, 0, 0})
		p.shoulder[i] = p.shoulder[i].add(V{2, -3, 0})
		w := V{knee[0] + 7, knee[1] + 9.6, 12 * z}
		p.wrist[i] = w
		p.elbow[i] = bend(p.shoulder[i], w, upperArm, foreArm, V{-1, -.3, .35 * z})
		u := w.sub(p.elbow[i]).norm()
		palm := ortho(yUp, u)
		p.setArm(i, palm, V{-1, -.4, .2 * z})
		turn := lerp(-48, 48, x) * math.Pi / 180
		d := u.mul(math.Cos(turn)).add(palm.mul(math.Sin(turn)))
		p.handU[i] = d
		p.bar[i] = w.add(d.mul(8)).add(ortho(palm, d).mul(2.5))
		bar = bar.add(p.bar[i].mul(.5))
	}
	body(s, p)
	s.barbell(bar, 12, 44)
	s.bench(V{-14, 42.8, 0}, xFwd, 34)
	return s
}

func kettlebellSwing(x float64) *Scene {
	s := &Scene{}
	lean := lerp(60, -3, x)
	p := trunk(V{lerp(-25, 1, x), lerp(74, 88.6, x), 0}, lean)
	p.lookAt(lean * .7)
	p.feet(0, ankleUp, 18, .2, V{1, 0, 0})
	sh := mix(p.shoulder[0], p.shoulder[1], .5)
	d := rot(lerp(-122, -2, x))
	bar := sh.add(d.mul(58))
	palm := rot(lerp(-122, -2, x) - 90)
	for i, z := range []float64{1, -1} {
		p.hold(i, bar.add(V{0, 0, 4.4 * z}), palm, d.mul(-.2).add(V{0, -.3, z}))
	}
	body(s, p)
	// Handle, horns and the ball, in line with the arms.
	s.cone(bar.add(V{0, 0, 8}), bar.add(V{0, 0, -8}), 1.6, 1.6, 0, gMetal)
	for _, z := range []float64{1, -1} {
		s.cone(bar.add(V{0, 0, 8 * z}), bar.add(d.mul(9)).add(V{0, 0, 7 * z}), 1.6, 1.9, 0, gMetal)
	}
	s.ell(bar.add(d.mul(17)), d, d.cross(side), 10.5, 10.5, 10.5, 0, gPlate)
	return s
}

// cleanAndPress: floor, past the knees, bar on the shoulders, press, overhead.
func cleanAndPress(x float64) *Scene {
	if x < .4 {
		return pullFromFloor(x*2.6, 27)
	}
	return overheadPress(math.Max(0, 2*x-1), 21.5)
}
