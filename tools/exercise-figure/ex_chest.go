package main

import "math"

func init() {
	flat := func(f func(float64) *Scene) Exercise {
		return Exercise{scene: f, az: 52, el: 24}
	}
	exercises["bench_press"] = flat(func(x float64) *Scene { return barPress(x, -90, 36) })
	exercises["incline_bench_press"] = Exercise{scene: func(x float64) *Scene { return barPress(x, -48, 36) }, az: 52, el: 18}
	exercises["decline_bench_press"] = Exercise{scene: func(x float64) *Scene { return barPress(x, -112, 36) }, az: 58, el: 24}
	exercises["close_grip_bench_press"] = flat(func(x float64) *Scene { return barPress(x, -90, 14) })
	exercises["dumbbell_bench_press"] = flat(func(x float64) *Scene { return dumbbellPress(x, -90, false) })
	exercises["incline_dumbbell_press"] = Exercise{scene: func(x float64) *Scene { return dumbbellPress(x, -48, false) }, az: 48, el: 16}
	exercises["dumbbell_fly"] = Exercise{scene: func(x float64) *Scene { return dumbbellPress(x, -90, true) }, az: 40, el: 30}
	exercises["cable_crossover"] = Exercise{scene: cableCrossover, az: 14, el: 8}
	exercises["chest_press_machine"] = Exercise{scene: func(x float64) *Scene { return chestMachine(x, 0) }, az: 48, el: 14}
	exercises["incline_machine_press"] = Exercise{scene: func(x float64) *Scene { return chestMachine(x, 1) }, az: 48, el: 14}
	exercises["push_up"] = Exercise{scene: pushUp, az: 26, el: 7}
	exercises["chest_dip"] = Exercise{scene: chestDip, az: 42, el: 8}
}

// onBench lies or sits on a bench whose back is tilted; -90 is flat.
func onBench(s *Scene, lean float64) Pose {
	y := 54.0
	if lean < -95 {
		y = 66
	}
	p := trunk(V{0, y, 0}, lean)
	switch {
	case lean < -95: // decline: the shins hook behind two rollers
		p.lookAt(lean + 12)
		k := p.hip[0].add(p.up.mul(-41)).add(yUp.mul(3))
		for i, z := range []float64{1, -1} {
			p.foot(i, V{k[0] + 10, k[1] - 38, 11 * z}, V{.3, 1, 0})
			p.toes[i] = rot(-12)
		}
		c := p.pelvis.add(p.up.mul(21)).sub(p.front.mul(10.6))
		s.bench(c, p.up.mul(-1), 46)
		shin := mix(p.knee[0], p.ankle[0], .72)
		s.roller(V{shin[0] + 7.6, shin[1], 0}, 20, 4)
		under := mix(p.hip[0], p.knee[0], .95)
		s.roller(V{under[0] - 2, under[1] - 10, 0}, 20, 4)
		s.profile(V{shin[0] + 7.6, shin[1], 0}, V{under[0] - 2, under[1] - 10, 0}, 1.8)
		s.profile(V{under[0] - 2, under[1] - 10, 0}, c.sub(p.up.mul(32)).sub(p.front.mul(7)), 2)
	case lean > -80:
		p.lookAt(lean + 10)
		p.feet(41, ankleUp, 20, .25, V{.2, 1, 0})
		s.seat(&p, 36)
	default:
		p.lookAt(lean)
		p.feet(36, ankleUp, 21, .25, V{.3, 1, 0})
		s.bench(V{-24, 43.4, 0}, xFwd, 44)
	}
	return p
}

func barPress(x, lean, width float64) *Scene {
	s := &Scene{}
	p := onBench(s, lean)
	sh := mix(p.shoulder[0], p.shoulder[1], .5)
	low := sh.add(p.up.mul(-13)).add(p.front.mul(13.2))
	if lean > -80 {
		low = sh.add(p.up.mul(-6)).add(p.front.mul(13.8))
	}
	high := sh.add(V{1, 58, 0})
	bar := mix(low, high, x)
	bar[2] = 0
	p.press(bar, width, V{1, -.1, 0})
	body(s, p)
	s.barbell(bar, 20, 64)
	// Uprights with hooks behind the head.
	rx := high[0] - 13
	for _, z := range []float64{54, -54} {
		s.profile(V{rx, 3, z}, V{rx, high[1] - 4, z}, 2.6)
		s.foot(V{rx - 20, 2.8, z}, V{rx + 22, 2.8, z})
		s.profile(V{rx, high[1] - 12, z}, V{rx + 9, high[1] - 12, z}, 1.6)
		s.profile(V{rx + 9, high[1] - 12, z}, V{rx + 9, high[1] - 6, z}, 1.6)
	}
	s.profile(V{rx, 20, -54}, V{rx, 20, 54}, 2.2)
	return s
}

func dumbbellPress(x, lean float64, fly bool) *Scene {
	s := &Scene{}
	p := onBench(s, lean)
	for i, z := range []float64{1, -1} {
		sh := p.shoulder[i]
		if fly {
			a := lerp(4, 80, x) * math.Pi / 180
			const r = 58.5
			bar := sh.add(V{2, r*math.Sin(a) + 2, r * math.Cos(a) * z})
			in := V{0, math.Cos(a), -math.Sin(a) * z}
			p.hold(i, bar, in, V{.1, -math.Cos(a) - .1, math.Sin(a) * z})
		} else {
			// The elbows, not the dumbbells, are 45 degrees away from the trunk.
			low := p.up.mul(-.7).sub(p.front.mul(lerp(.3, .55, -(lean+48)/42))).add(V{0, 0, .7 * z})
			p.stack(i, swing(low, V{.1, 1, .08 * z}, x), yUp, V{1, 0, 0})
		}
	}
	body(s, p)
	s.dumbbell(&p, 0)
	s.dumbbell(&p, 1)
	return s
}

func cableCrossover(x float64) *Scene {
	s := &Scene{}
	p := trunk(V{-4, 87, 0}, 16)
	p.foot(0, V{14, ankleUp, 11}, V{1, 0, .1})
	p.foot(1, V{-20, ankleUp + 3, -11}, V{1, 0, -.1})
	p.toes[1] = rot(-22)
	for i, z := range []float64{1, -1} {
		sh := p.shoulder[i]
		// The hands sweep down and in on an arc, elbows slightly bent all the way.
		open := V{-.02, .22, z}.norm()
		closed := V{.72, -.68, -.32 * z}.norm()
		d := mix(open, closed, x)
		if d.len() < .2 {
			d = V{1, 0, 0}
		}
		d = d.add(V{.9 * x * (1 - x), 0, .5 * x * (1 - x) * z}).norm()
		bar := sh.add(d.mul(57.5))
		in := ortho(closed.sub(open), d)
		p.hold(i, bar, in, in.mul(-1).add(V{0, -.2, 0}))
		exit := s.column(V{0, 0, 118 * z}, V{0, 0, -z}, 186, 22*x)
		grip := bar.add(exit.sub(bar).norm().mul(9))
		s.cable(exit, grip)
		ax := p.handAxis(i)
		s.cyl(bar, ax, 1.6, 6, gPad)
		s.cone(grip, bar.add(ax.mul(6)), .7, .7, 0, gMetal)
		s.cone(grip, bar.sub(ax.mul(6)), .7, .7, 0, gMetal)
	}
	body(s, p)
	s.profile(V{0, 208, -118}, V{0, 208, 118}, 2.6)
	return s
}

func chestMachine(x, incline float64) *Scene {
	s := &Scene{}
	p := trunk(V{0, 54 + 4*incline, 0}, lerp(-8, -24, incline))
	p.lookAt(0)
	p.feet(42, ankleUp, 18, .2, V{.2, 1, 0})
	sh := mix(p.shoulder[0], p.shoulder[1], .5)
	dir := rot(lerp(-3, 38, incline))
	bar := sh.add(dir.mul(lerp(20, 58.5, x))).add(yUp.mul(-6))
	p.grip(bar, 27, V{.1, -1, 0}, V{-.3, lerp(-.5, -1, incline), 1})
	body(s, p)
	s.seat(&p, 32)
	// Press arms swing from a pivot high behind the shoulders.
	back := p.pelvis[0] - 34 - 10*incline
	pivot := V{back, sh[1] + 38, 0}
	for _, z := range []float64{1, -1} {
		h := V{bar[0], bar[1], 27 * z}
		o := V{0, 0, 14 * z}
		s.cyl(h, side, 1.9, 8, gPad)
		knee := V{bar[0] - 3, bar[1], 0}.add(V{0, 0, 27 * z}).add(o)
		s.beam(h, knee, 1.6)
		mid := V{knee[0] - 8, pivot[1] - 4, 41 * z}
		s.profile(knee, mid, 2)
		s.profile(mid, V{pivot[0], pivot[1], 41 * z}, 2)
		s.cyl(V{pivot[0], pivot[1], 41 * z}, side, 4.4, 3, gPlate)
	}
	s.profile(V{back, pivot[1], -41}, V{back, pivot[1], 41}, 2.4)
	for _, z := range []float64{18, -18} {
		s.profile(V{back - 6, 3, z}, V{back - 6, pivot[1] + 6, z}, 2.4)
	}
	s.profile(V{back - 6, pivot[1] + 6, -18}, V{back - 6, pivot[1] + 6, 18}, 2.4)
	s.stack(V{back - 6, 0, 0}, 16*x)
	s.profile(V{back - 6, 2.8, 0}, V{back + 24, 2.8, 0}, 2.6)
	return s
}

func pushUp(x float64) *Scene {
	s := &Scene{}
	s.mat(-106, 78)
	const hands = 46.0
	h := lerp(60, 19, x)
	const ax, ay, l = -84.0, 14.0, 126.0
	a := math.Asin((h - ay) / l)
	up := V{math.Cos(a), math.Sin(a), 0}
	lean := 90 - a*180/math.Pi
	p := trunk(V{ax, ay, 0}.add(up.mul(l-44.5)), lean)
	p.lookAt(lean - 22)
	for i, z := range []float64{1, -1} {
		p.foot(i, V{ax, ay, 9.5 * z}, V{0, -1, 0})
		p.toes[i] = V{.18, -1, 0}
		sh := p.shoulder[i]
		_ = sh
		p.place(i, V{hands - 10, 0, 27 * z}, xFwd, V{0, -1, 0}, V{-.75, .1, .75 * z})
	}
	body(s, p)
	return s
}

func chestDip(x float64) *Scene {
	s := &Scene{}
	const bars = 112.0
	lean := lerp(12, 34, x)
	p := trunk(V{0, 100, 0}, lean)
	sh := p.shoulder[0]
	p.shift(V{lerp(3, 14, x) - sh[0], bars + lerp(56, 25, x) - sh[1], 0})
	p.lookAt(lean * .6)
	for i, z := range []float64{1, -1} {
		p.legDeg(i, -96, -196+6*z, V{1, -.4, 0})
		p.toes[i] = V{-.8, -.6, 0}
		p.hold(i, V{0, bars, 27 * z}, V{0, -1, -.1 * z}, V{-1, .1, .35 * z})
	}
	body(s, p)
	for _, z := range []float64{27, -27} {
		s.beam(V{-24, bars, z}, V{24, bars, z}, 1.7)
		s.cyl(V{0, bars, z}, xFwd, 2, 8, gPad)
		s.profile(V{-26, bars + 1, z}, V{-26, 3, z}, 2.6)
		s.foot(V{-46, 2.8, z}, V{34, 2.8, z})
		s.profile(V{-26, bars - 26, z}, V{0, bars - 1, z}, 1.8)
	}
	s.profile(V{-26, 60, -27}, V{-26, 60, 27}, 2.2)
	s.profile(V{-40, 2.8, -27}, V{-40, 2.8, 27}, 2.2)
	return s
}
