package main

import "math"

func init() {
	add := func(name string, az, el float64, f func(float64) *Scene) {
		exercises[name] = Exercise{scene: f, az: az, el: el}
	}
	add("overhead_press", 34, 8, func(x float64) *Scene { return overheadPress(x, 17) })
	add("dumbbell_shoulder_press", 34, 12, func(x float64) *Scene { return seatedPress(x, false) })
	add("arnold_press", 34, 12, func(x float64) *Scene { return seatedPress(x, true) })
	add("lateral_raise", 18, 8, lateralRaise)
	add("front_raise", 56, 8, frontRaise)
	add("rear_delt_fly", 146, 22, rearDeltFly)
	add("face_pull", 140, 14, facePull)
	add("upright_row", 28, 8, uprightRow)
	add("cable_lateral_raise", 16, 8, cableLateralRaise)
	add("reverse_pec_deck", 148, 20, reversePecDeck)
	add("barbell_curl", 34, 8, func(x float64) *Scene { return standingCurl(x, "barbell") })
	add("ez_bar_curl", 34, 8, func(x float64) *Scene { return standingCurl(x, "ez") })
	add("dumbbell_curl", 34, 8, func(x float64) *Scene { return standingCurl(x, "dumbbell") })
	add("hammer_curl", 48, 8, func(x float64) *Scene { return standingCurl(x, "hammer") })
	add("cable_curl", 52, 10, func(x float64) *Scene { return standingCurl(x, "cable") })
	add("concentration_curl", 42, 16, concentrationCurl)
	add("incline_dumbbell_curl", 50, 14, inclineCurl)
	add("triceps_pushdown", 122, 10, tricepsPushdown)
	add("skull_crusher", 58, 20, skullCrusher)
	add("overhead_triceps_extension", 128, 10, overheadExtension)
	add("bench_dip", 58, 14, benchDip)
}

// stand is an upright figure with soft knees.
func stand(lean, width float64) Pose {
	p := trunk(V{0, 88.8, 0}, lean)
	p.feet(0, ankleUp, width, .12, V{1, 0, 0})
	return p
}

// sweep turns from a to b around the shoulder; both are directions.
func sweep(a, b V, t float64) V {
	a, b = a.norm(), b.norm()
	w := math.Acos(math.Max(-1, math.Min(1, a.dot(b))))
	if w < 1e-4 {
		return a
	}
	return a.mul(math.Sin((1 - t) * w)).add(b.mul(math.Sin(t * w))).mul(1 / math.Sin(w))
}

func overheadPress(x, plate float64) *Scene {
	s := &Scene{}
	p := stand(lerp(-5, 2, x), 13)
	p.lookAt(lerp(-8, 0, x))
	for i, z := range []float64{1, -1} {
		p.shoulder[i] = p.shoulder[i].add(V{0, 5 * x, -1.5 * x * z})
	}
	sh := p.shoulder[0]
	low := V{sh[0] + 14.5, sh[1] + 5, 0}
	high := V{p.neck[0] + 1, sh[1] + 57, 0}
	bar := mix(low, high, x)
	bar[0] += 7 * x * (1 - x) // around the face
	p.grip(bar, 27, V{1, .15, 0}, V{lerp(.1, .35, x), -1, .75})
	body(s, p)
	s.barbell(bar, plate, 60)
	return s
}

func seatedPress(x float64, arnold bool) *Scene {
	s := &Scene{}
	p := trunk(V{0, 56, 0}, -7)
	p.lookAt(0)
	p.feet(41, ankleUp, 20, .25, V{.2, 1, 0})
	for i, z := range []float64{1, -1} {
		p.shoulder[i] = p.shoulder[i].add(V{0, 4.5 * x, -1.5 * x * z})
		sh := p.shoulder[i]
		low, high := sh.add(V{4, 9, 21 * z}), sh.add(V{2, 57, 1 * z})
		palm, pole := V{1, 0, 0}, V{.25, -1, .9 * z}
		if arnold {
			// Palms start facing the chest and turn outwards on the way up.
			a := math.Min(1, x*1.35) * math.Pi
			low = sh.add(V{23, 1, -4 * z})
			palm = V{-math.Cos(a), 0, math.Sin(a) * z}
			pole = V{lerp(.9, .25, math.Min(1, 2*x)), -1, lerp(.05, .9, math.Min(1, 2*x)) * z}
			mid := sh.add(V{9, 24, 17 * z})
			if x < .5 {
				p.hold(i, mix(low, mid, 2*x), palm, pole)
			} else {
				p.hold(i, mix(mid, high, 2*x-1), palm, pole)
			}
			continue
		}
		p.hold(i, mix(low, high, x), palm, pole)
	}
	body(s, p)
	s.dumbbell(&p, 0)
	s.dumbbell(&p, 1)
	s.seat(&p, 31)
	return s
}

func lateralRaise(x float64) *Scene {
	s := &Scene{}
	p := stand(5, 11)
	for i, z := range []float64{1, -1} {
		d := sweep(V{.14, -1, .16 * z}, V{.2, .04, z}, x)
		p.shoulder[i] = p.shoulder[i].add(V{0, 2 * x, 0})
		palm := sweep(V{0, .1, -z}, V{.15, -1, 0}, x)
		pole := sweep(V{-1, 0, .3 * z}, V{-1, .45, .1 * z}, x)
		p.hold(i, p.shoulder[i].add(d.mul(60)), palm, pole)
	}
	body(s, p)
	s.dumbbell(&p, 0)
	s.dumbbell(&p, 1)
	return s
}

func frontRaise(x float64) *Scene {
	s := &Scene{}
	p := stand(lerp(3, -2, x), 12)
	for i, z := range []float64{1, -1} {
		d := sweep(V{.22, -1, 0}, V{1, .1, -.04 * z}, x)
		p.shoulder[i] = p.shoulder[i].add(V{0, 2 * x, 0})
		palm := sweep(V{-1, -.2, 0}, V{-.1, -1, 0}, x)
		p.hold(i, p.shoulder[i].add(d.mul(60)), palm, V{-.5, -.5, z})
	}
	body(s, p)
	s.dumbbell(&p, 0)
	s.dumbbell(&p, 1)
	return s
}

func rearDeltFly(x float64) *Scene {
	s := &Scene{}
	const lean = 66.0
	p := trunk(V{-24, 80, 0}, lean)
	p.lookAt(lean * .85)
	p.feet(-2, ankleUp, 12, .12, V{1, 0, 0})
	for i, z := range []float64{1, -1} {
		d := sweep(V{.12, -1, -.1 * z}, V{.12, .12, z}, x)
		palm := sweep(V{0, -.1, -z}, V{0, -1, 0}, x)
		pole := sweep(V{-.4, 0, z}, V{-.35, 1, 0}, x)
		p.hold(i, p.shoulder[i].add(d.mul(57)), palm, pole)
	}
	body(s, p)
	s.dumbbell(&p, 0)
	s.dumbbell(&p, 1)
	return s
}

// rope hangs from tip to both hands, with a knob under each of them.
func (s *Scene) rope(p *Pose, tip V) {
	for i := range p.bar {
		ax := p.handAxis(i)
		if ax.dot(tip.sub(p.bar[i])) < 0 {
			ax = ax.mul(-1)
		}
		up := p.bar[i].add(ax.mul(6))
		s.cone(tip, up, 1.1, 1.1, 0, gPad)
		s.cone(up, p.bar[i].sub(ax.mul(6)), 1.4, 1.4, 0, gPad)
		s.cone(p.bar[i].sub(ax.mul(7)), p.bar[i].sub(ax.mul(8)), 2.3, 2.3, 0, gPad)
	}
}

func facePull(x float64) *Scene {
	s := &Scene{}
	p := trunk(V{-4, 88, 0}, -5)
	p.lookAt(0)
	p.foot(0, V{14, ankleUp, 11}, V{1, 0, .1})
	p.foot(1, V{-14, ankleUp, -11}, V{1, 0, -.1})
	head := p.neck.add(p.headU.mul(14))
	for i, z := range []float64{1, -1} {
		sh := p.shoulder[i]
		far := sh.add(V{58, 7, -11 * z})
		near := V{head[0] + 13, head[1] + 1, 25 * z}
		palm := sweep(V{0, -.2, -z}, V{.35, 0, -.9 * z}, x)
		pole := sweep(V{0, -1, .4 * z}, V{-.55, .05, z}, x)
		p.hold(i, mix(far, near, x), palm, pole)
	}
	body(s, p)
	exit := s.column(V{132, 0, 0}, V{-1, 0, 0}, head[1]+6, 26*x)
	tip := mix(p.bar[0], p.bar[1], .5).add(V{13, 1, 0})
	tip[2] = 0
	s.cable(exit, tip)
	s.rope(&p, tip)
	return s
}

func uprightRow(x float64) *Scene {
	s := &Scene{}
	p := stand(3, 12)
	for i := range p.shoulder {
		p.shoulder[i] = p.shoulder[i].add(V{0, 4 * x, 0})
	}
	low := V{14.5, hanging(&p, 14.5, 14) - 4*x, 0}
	high := V{17, p.shoulder[0][1] - 6, 0}
	bar := mix(low, high, x)
	bar[2] = 0
	p.grip(bar, 14, V{-1, 0, 0}, V{lerp(-.4, .1, x), lerp(0, .45, x), 1})
	body(s, p)
	s.barbell(bar, 14, 50)
	return s
}

func cableLateralRaise(x float64) *Scene {
	s := &Scene{}
	p := stand(4, 11)
	p.shoulder[0] = p.shoulder[0].add(V{0, 2 * x, 0})
	d := sweep(V{.34, -1, -.3}, V{.22, .02, 1}, x)
	palm := sweep(V{-.2, .1, -1}, V{.1, -1, 0}, x)
	p.hold(0, p.shoulder[0].add(d.mul(60)), palm, sweep(V{-1, 0, .3}, V{-1, .45, .1}, x))
	// The other hand rests on the hip.
	p.place(1, p.pelvis.add(V{3, 10, -16.5}), V{.8, -.5, 0}.norm(), V{0, 0, 1}, V{-.5, 0, -1})
	body(s, p)
	exit := s.column(V{8, 0, -92}, V{0, 0, 1}, 14, 22*x)
	bar := p.bar[0]
	grip := bar.add(exit.sub(bar).norm().mul(9))
	s.cable(exit, grip)
	ax := p.handAxis(0)
	s.cyl(bar, ax, 1.6, 6, gPad)
	s.cone(grip, bar.add(ax.mul(6)), .7, .7, 0, gMetal)
	s.cone(grip, bar.sub(ax.mul(6)), .7, .7, 0, gMetal)
	return s
}

func reversePecDeck(x float64) *Scene {
	s := &Scene{}
	const top, reach = 144.0, 56.0
	p := trunk(V{0, 53, 0}, 6)
	p.lookAt(2)
	p.feet(24, ankleUp, 24, .7, V{.6, 1, 0})
	level := p.shoulder[0][1] - 3
	turn := lerp(4, 92, x)
	for i, z := range []float64{1, -1} {
		p.shoulder[i] = p.shoulder[i].add(V{lerp(2.5, -2, x), 0, 0})
		d := rot(turn)
		out := V{d[0], 0, d[1] * z}
		ahead := V{-d[1], 0, d[0] * z} // where the handle moves to
		pivot := V{6, top, 14 * z}
		bar := V{pivot[0] + out[0]*reach, level, pivot[2] + out[2]*reach}
		p.hold(i, bar, ahead.mul(-1), ahead.add(V{0, .1, 0}))
		knee := V{bar[0], top - 1, bar[2]}
		s.cyl(pivot, yUp, 4.6, 4.2, gMetal)
		s.profile(pivot, knee, 2.4)
		s.beam(knee, V{bar[0], level - 12, bar[2]}, 1.5)
		s.cyl(bar, yUp, 1.9, 8.5, gPad)
		s.cyl(V{bar[0], level - 12, bar[2]}, yUp, 2.4, 1.2, gPad)
	}
	body(s, p)
	// The chest leans on the pad, the machine stands in front.
	s.cushion(p.pelvis.add(p.up.mul(31)).add(p.front.mul(16)), p.up, p.front.mul(-1), 19, 12)
	s.cushion(V{-2, 39.5, 0}, xFwd, yUp, 15, 13)
	s.profile(V{-2, 36, 0}, V{-2, 5, 0}, 2.6)
	s.profile(V{34, 3, 0}, V{34, top + 2, 0}, 3.2)
	s.profile(V{24, 84, 0}, V{34, 84, 0}, 2)
	s.profile(V{34, top, 0}, V{6, top, 0}, 2.8)
	s.profile(V{6, top, -14}, V{6, top, 14}, 2.6)
	s.profile(V{-22, 2.8, 0}, V{66, 2.8, 0}, 2.8)
	s.foot(V{-22, 2.8, -22}, V{-22, 2.8, 22})
	s.foot(V{66, 2.8, -26}, V{66, 2.8, 26})
	s.stack(V{52, 0, 0}, 16*x)
	for _, z := range []float64{18, -18} {
		s.profile(V{52, 3, z}, V{52, top + 2, z}, 2)
	}
	s.profile(V{52, top + 2, -18}, V{52, top + 2, 18}, 2.4)
	s.profile(V{34, top + 2, 0}, V{52, top + 2, 0}, 2.6)
	return s
}

func standingCurl(x float64, gear string) *Scene {
	s := &Scene{}
	p := stand(lerp(3, -1, x), 13)
	fore := lerp(-80, 62, x)
	upper := lerp(-88, -74, x)
	palm := rot(fore + 90)
	if gear == "hammer" {
		palm = V{0, 0, 0}
	}
	for i, z := range []float64{1, -1} {
		pl := palm
		if gear == "hammer" {
			pl = V{0, 0, -z}
		}
		p.armDeg(i, upper, fore, 1.6, pl)
	}
	bar := mix(p.bar[0], p.bar[1], .5)
	body(s, p)
	switch gear {
	case "barbell":
		s.barbell(bar, 14, 50)
	case "ez":
		s.ezBar(bar, 13)
	case "cable":
		exit := s.column(V{98, 0, 0}, V{-1, 0, 0}, 14, 24*x)
		tip := bar.add(exit.sub(bar).norm().mul(8))
		s.cable(exit, tip)
		s.cone(tip, bar, .9, .9, 0, gMetal)
		s.beam(V{bar[0], bar[1], -28}, V{bar[0], bar[1], 28}, 1.4)
	default:
		s.dumbbell(&p, 0)
		s.dumbbell(&p, 1)
	}
	return s
}

func concentrationCurl(x float64) *Scene {
	s := &Scene{}
	const lean = 40.0
	p := curled(V{-6, 53, 0}, 26, lean-26)
	p.lookAt(42)
	p.foot(0, V{32, ankleUp, 30}, V{.2, 1, .75})
	p.foot(1, V{32, ankleUp, -30}, V{.2, 1, -.75})
	// The left elbow is braced against the inner side of the left thigh.
	p.shoulder[0] = p.shoulder[0].add(V{4, -4, -2})
	brace := mix(p.hip[0], p.knee[0], .8).add(V{3, 1, -11})
	p.elbow[0] = p.shoulder[0].add(brace.sub(p.shoulder[0]).norm().mul(upperArm))
	d := sweep(V{.18, -1, -.1}, V{.1, 1, -.42}, x*.78)
	d = V{math.Max(d[0], .18) + .75*math.Sin(x*.78*math.Pi), d[1], d[2]}.norm()
	p.wrist[0] = p.elbow[0].add(d.mul(foreArm))
	u := p.elbow[0].sub(p.shoulder[0]).norm()
	palm := ortho(u.mul(-1).add(V{.5, 0, -.2}), d)
	p.bar[0] = p.wrist[0].add(d.mul(8)).add(palm.mul(2.5))
	p.setArm(0, palm, V{-1, -.2, .2})
	p.place(1, mix(p.hip[1], p.knee[1], .86).add(V{-6, 7.6, -1}), V{.75, -.3, .5}.norm(), V{0, -1, 0}, V{-.4, .2, -1})
	body(s, p)
	s.dumbbell(&p, 0)
	s.bench(V{-16, 42.5, 0}, V{0, 0, 1}, 40)
	return s
}

func inclineCurl(x float64) *Scene {
	s := &Scene{}
	p := onBench(s, -42)
	fore := lerp(-86, 58, x)
	for i, z := range []float64{1, -1} {
		p.armDeg(i, lerp(-96, -88, x), fore, 4, rot(fore+90).add(V{0, 0, .1 * z}))
	}
	body(s, p)
	s.dumbbell(&p, 0)
	s.dumbbell(&p, 1)
	return s
}

func tricepsPushdown(x float64) *Scene {
	s := &Scene{}
	p := trunk(V{-6, 88, 0}, 12)
	p.lookAt(8)
	p.feet(0, ankleUp, 12, .12, V{1, 0, 0})
	fore := lerp(38, -80, x)
	for i, z := range []float64{1, -1} {
		p.armDeg(i, -86, fore, .5, V{0, 0, -z})
		in := V{0, 0, lerp(-9, -3, x) * z}
		p.wrist[i], p.bar[i] = p.wrist[i].add(in), p.bar[i].add(in.mul(1.25))
	}
	body(s, p)
	exit := s.column(V{84, 0, 0}, V{-1, 0, 0}, 190, 24*x)
	m := mix(p.bar[0], p.bar[1], .5)
	tip := m.add(exit.sub(m).norm().mul(19))
	s.cable(exit, tip)
	s.rope(&p, tip)
	return s
}

func skullCrusher(x float64) *Scene {
	s := &Scene{}
	p := onBench(s, -90)
	fore := lerp(212, 97, x) // forearms from beside the forehead to straight up
	for i := range p.shoulder {
		p.armDeg(i, lerp(104, 97, x), fore, -1.5, rot(fore-90))
	}
	body(s, p)
	s.ezBar(mix(p.bar[0], p.bar[1], .5), 13)
	return s
}

func overheadExtension(x float64) *Scene {
	s := &Scene{}
	p := stand(-2, 13)
	p.lookAt(8)
	fore := lerp(-62, 92, x)
	if x < 1 {
		fore = lerp(236, 92, x)
	}
	for i, z := range []float64{1, -1} {
		p.shoulder[i] = p.shoulder[i].add(V{0, 6, -2.5 * z})
		u := V{lerp(.16, .06, x), 1, .1 * z}.norm()
		p.elbow[i] = p.shoulder[i].add(u.mul(upperArm))
		f := rot(fore)
		f[2] = -.42 * z
		f = f.norm()
		p.wrist[i] = p.elbow[i].add(f.mul(foreArm))
		palm := ortho(rot(fore-90).mul(.2).add(V{0, 0, -z}), f)
		p.bar[i] = p.wrist[i].add(f.mul(8)).add(palm.mul(2.5))
		p.setArm(i, palm, V{1, 0, .3 * z})
	}
	body(s, p)
	// One dumbbell held by both hands under its upper plate.
	d := rot(fore)
	c := mix(p.bar[0], p.bar[1], .5)
	s.dumbbellAt(c.sub(d.mul(3)), d)
	return s
}

func benchDip(x float64) *Scene {
	s := &Scene{}
	const seat = 45.0
	drop := lerp(0, 25, x)
	p := trunk(V{6, 50 - drop, 0}, lerp(-6, -2, x))
	p.shift(V{0, 6, 0})
	p.lookAt(0)
	p.feet(72, ankleUp+2, 9, .05, V{.1, 1, 0})
	p.toes = [2]V{rot(62), rot(62)}
	for i, z := range []float64{1, -1} {
		p.place(i, V{-9, seat, 25 * z}, V{1, 0, 0}, V{0, -1, 0}, V{-1, .1, .25 * z})
	}
	body(s, p)
	s.bench(V{-20, seat, 0}, V{0, 0, 1}, 46)
	return s
}
