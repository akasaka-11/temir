package main

import "math"

func init() {
	add := func(name string, az, el float64, f func(float64) *Scene) {
		exercises[name] = Exercise{scene: f, az: az, el: el}
	}
	add("front_squat", 38, 9, frontSquat)
	add("goblet_squat", 38, 9, gobletSquat)
	add("leg_press", 62, 14, legPress)
	add("hack_squat", 58, 12, hackSquat)
	add("leg_extension", 58, 14, func(x float64) *Scene { return legMachine(x, false) })
	add("seated_leg_curl", 74, 4, func(x float64) *Scene { return legMachine(x, true) })
	add("leg_curl", 62, 18, lyingLegCurl)
	add("lunge", 56, 10, lunge)
	add("bulgarian_split_squat", 60, 12, splitSquat)
	add("good_morning", 122, 10, goodMorning)
	add("hip_thrust", 58, 18, hipThrust)
	add("glute_bridge", 58, 18, gluteBridge)
	add("hip_abduction", 57, 38, hipAbduction)
	add("standing_calf_raise", 128, 10, standingCalf)
	add("seated_calf_raise", 106, 12, seatedCalf)
}

// squatting is the lower body of a squat: x = 0 standing, 1 at the bottom.
func squatting(x, lean float64) Pose {
	p := trunk(V{lerp(1, -19, x), lerp(88.8, 45, x), 0}, lean)
	p.lookAt(lean * .3)
	p.feet(0, ankleUp, 16, .32, V{1, 0, 0})
	return p
}

func frontSquat(x float64) *Scene {
	s := &Scene{}
	p := squatting(x, lerp(2, 23, x))
	sh := mix(p.shoulder[0], p.shoulder[1], .5)
	bar := sh.add(p.chestU.mul(7)).add(p.chestF.mul(7.8))
	for i, z := range []float64{1, -1} {
		// Clean grip: the wrists are bent back, fingers under the bar, elbows point forward.
		d := p.chestF.mul(-.75).sub(p.chestU.mul(.66)).norm()
		palm := ortho(p.chestU, d)
		b := V{bar[0], bar[1], 21 * z}
		w := b.sub(d.mul(8)).sub(palm.mul(2.5))
		p.elbow[i] = bend(p.shoulder[i], w, upperArm, foreArm, p.chestU.mul(-1).add(p.chestF.mul(.4)).add(V{0, 0, .2 * z}))
		p.wrist[i], p.bar[i], p.handU[i] = w, b, d
		p.setArm(i, palm, V{1, 0, .2 * z})
	}
	body(s, p)
	s.barbell(bar, 20, 62)
	return s
}

func gobletSquat(x float64) *Scene {
	s := &Scene{}
	p := squatting(x, lerp(1, 20, x))
	c := mix(p.shoulder[0], p.shoulder[1], .5).add(p.chestU.mul(-9)).add(p.chestF.mul(21))
	for i, z := range []float64{1, -1} {
		p.hold(i, c.add(V{0, 2, 5.5 * z}), V{-.1, .5, -z}, V{.2, -1, .55 * z})
	}
	body(s, p)
	s.dumbbellAt(c.add(V{0, -6, 0}), p.chestU)
	return s
}

func legPress(x float64) *Scene {
	s := &Scene{}
	const tilt = 38.0
	dir := rot(tilt)
	p := trunk(V{0, 40, 0}, -52)
	p.lookAt(-30)
	n := rot(tilt + 90)
	plate := p.pelvis.add(n.mul(4)).add(dir.mul(lerp(56, 88, x)))
	for i, z := range []float64{1, -1} {
		p.foot(i, plate.sub(dir.mul(ankleUp+.2)).add(V{0, 0, 14 * z}).sub(n.mul(4)), n.add(V{0, 0, .28 * z}))
		p.toes[i] = n
		p.hold(i, p.pelvis.add(V{9, -1, 25 * z}), V{0, -1, 0}, V{-.6, -.4, .6 * z})
		s.cyl(p.bar[i], xFwd, 1.8, 7, gPad)
		s.profile(p.bar[i].sub(V{7, 0, 0}), V{p.bar[i][0] - 7, 12, 25 * z}, 1.6)
	}
	body(s, p)
	s.cushion(p.pelvis.sub(p.front.mul(13.8)).add(p.up.mul(26)), p.up, p.front, 34, 16)
	s.cushion(V{10, 26, 0}, rot(10), rot(100), 15, 16)
	// Sled on two rails.
	s.box(plate.add(dir.mul(1.6)).add(n.mul(3)), n, dir, 25, 1.6, 27, .8, gPlate)
	base := p.pelvis.add(n.mul(-15))
	for _, z := range []float64{31, -31} {
		o := V{0, 0, z}
		s.profile(base.add(dir.mul(24)).add(o), base.add(dir.mul(142)).add(o), 2.4)
		s.profile(plate.add(dir.mul(5)).sub(n.mul(16)).add(o), plate.add(dir.mul(5)).add(n.mul(24)).add(o), 2)
		s.profile(base.add(dir.mul(136)).add(o), V{base.add(dir.mul(136))[0], 3, z}, 2.4)
		low := base.add(dir.mul(28)).add(o)
		s.profile(low, V{low[0], 3, z}, 2.4)
		c := plate.add(dir.mul(12)).add(n.mul(20))
		q := z / math.Abs(z)
		s.cyl(V{c[0], c[1], 38 * q}, side, 2.3, 10, gMetal)
		s.disc(V{c[0], c[1], 37 * q}, 18, 1.9)
		s.disc(V{c[0], c[1], 41 * q}, 18, 1.9)
	}
	c := plate.add(dir.mul(12)).add(n.mul(20))
	s.profile(V{c[0], c[1], -31}, V{c[0], c[1], 31}, 2.2)
	end := base.add(dir.mul(136))
	s.profile(V{-46, 2.8, -20}, V{-46, 2.8, 20}, 2.6)
	s.profile(V{-46, 2.8, 0}, V{end[0], 2.8, 0}, 2.6)
	s.foot(V{end[0], 2.8, -38}, V{end[0], 2.8, 38})
	hi := p.pelvis.sub(p.front.mul(18)).add(p.up.mul(36))
	s.profile(hi, V{hi[0] - 4, 3, 0}, 2.4)
	return s
}

func hackSquat(x float64) *Scene {
	s := &Scene{}
	const lean = -27.0
	up := rot(90 - lean)
	fwd := rot(-lean)
	ankle := V{16, 24, 0}
	pelvis := ankle.add(up.mul(lerp(77, 33, x))).add(fwd.mul(-15))
	p := trunk(pelvis, lean)
	p.lookAt(-10)
	for i, z := range []float64{1, -1} {
		p.foot(i, ankle.add(V{0, 0, 15 * z}), fwd.add(V{0, 0, .3 * z}))
		p.toes[i] = rot(14)
		sh := p.shoulder[i]
		p.hold(i, sh.add(up.mul(6)).add(fwd.mul(17)).add(V{0, 0, 2 * z}), V{0, .2, -z}, V{.3, -1, .5 * z})
		// Shoulder pad and its handle.
		s.box(sh.add(up.mul(9.6)).add(V{0, 0, -3 * z}).add(fwd.mul(1)), fwd, up, 11, 3, 5.5, 2.6, gPad)
		s.beam(sh.add(up.mul(10)).add(fwd.mul(10)), p.bar[i].add(up.mul(7)), 1.4)
		s.cone(p.bar[i].add(up.mul(7)), p.bar[i].sub(up.mul(7)), 1.7, 1.7, 0, gPad)
	}
	body(s, p)
	s.cushion(p.pelvis.sub(p.front.mul(13.8)).add(p.up.mul(25)), p.up, p.front, 36, 16)
	origin := ankle.add(fwd.mul(-35))
	for _, z := range []float64{24, -24} {
		o := V{0, 0, z}
		a, b := origin.sub(up.mul(12)).add(o), origin.add(up.mul(150)).add(o)
		s.profile(a, b, 2.4)
		s.profile(b.sub(up.mul(8)), V{b[0], 3, z}, 2.4)
		s.foot(V{b[0] - 12, 2.8, z}, V{ankle[0] + 26, 2.8, z})
		c := p.pelvis.add(p.up.mul(2)).sub(p.front.mul(19))
		q := z / 24
		s.cyl(V{c[0], c[1], 36 * q}, side, 2.3, 11, gMetal)
		s.disc(V{c[0], c[1], 35 * q}, 18, 1.9)
	}
	c := p.pelvis.add(p.up.mul(2)).sub(p.front.mul(19))
	s.profile(V{c[0], c[1], -26}, V{c[0], c[1], 26}, 2.2)
	d := rot(14)
	s.box(ankle.sub(rot(104).mul(ankleUp+1.6)).add(d.mul(5)), d, rot(104), 21, 1.6, 27, .8, gPlate)
	s.profile(V{ankle[0] + 18, 14, 0}, V{ankle[0] + 18, 3, 0}, 2.2)
	s.profile(V{ankle[0] + 22, 2.8, -24}, V{ankle[0] + 22, 2.8, 24}, 2.2)
	s.profile(origin.add(up.mul(146)).add(V{0, 0, -24}), origin.add(up.mul(146)).add(V{0, 0, 24}), 2.2)
	return s
}

// legMachine is the seated leg extension, or the seated leg curl when curl is set.
func legMachine(x float64, curl bool) *Scene {
	s := &Scene{}
	p := trunk(V{0, 68, 0}, -14)
	p.lookAt(-2)
	shin := lerp(-104, -4, x)
	if curl {
		shin = lerp(-6, -112, x)
	}
	for i, z := range []float64{1, -1} {
		p.legDeg(i, 1, shin, V{1, 1, 0})
		p.toes[i] = rot(shin + 82)
		p.hold(i, V{8, 60, 24 * z}, V{0, -1, 0}, V{-1, 0, .4 * z})
		s.cyl(p.bar[i], xFwd, 1.8, 7, gPad)
		s.profile(p.bar[i].sub(V{0, 1, 0}), V{8, 46, 20 * z}, 1.4)
	}
	body(s, p)
	knee := p.knee[0]
	s.cushion(p.pelvis.sub(p.front.mul(13.6)).add(p.up.mul(27)), p.up, p.front, 31, 15)
	s.cushion(V{12, 54, 0}, xFwd, yUp, 25, 17)
	// Lever arm turns about the knee; its roller lies on the shin (or behind it).
	d := rot(shin)
	face := rot(shin + 90)
	q := 1.0
	if curl {
		q = -1
	}
	pivot := V{knee[0], knee[1], 23}
	c := knee.add(d.mul(shank * .86)).add(face.mul(9 * q))
	s.cyl(pivot, side, 7, 2.4, gPlate)
	s.profile(pivot, V{c[0], c[1], 23}, 2)
	s.cyl(V{c[0], c[1], 3}, side, 1.4, 21, gMetal)
	s.cyl(V{c[0], c[1], 0}, side, 4.6, 18, gPad)
	if curl {
		t := mix(p.hip[0], knee, .84)
		s.roller(V{t[0], t[1] + 13.4, 0}, 18, 4.6)
		s.profile(V{t[0], t[1] + 13.4, 21}, V{pivot[0] - 4, pivot[1], 25}, 1.8)
	}
	s.profile(V{knee[0], knee[1], 25}, V{knee[0] - 6, 3, 25}, 2.4)
	s.profile(V{knee[0] - 6, 46, 25}, V{4, 46, 0}, 2.2)
	s.profile(V{4, 50, 0}, V{4, 3, 0}, 2.8)
	s.profile(V{-48, 2.8, 0}, V{knee[0] + 4, 2.8, 0}, 2.8)
	s.foot(V{knee[0] - 6, 2.8, -26}, V{knee[0] - 6, 2.8, 32})
	s.stack(V{-46, 0, 0}, 16*x)
	for _, z := range []float64{18, -18} {
		s.profile(V{-46, 3, z}, V{-46, 152, z}, 2.2)
	}
	s.profile(V{-46, 152, -18}, V{-46, 152, 18}, 2.4)
	s.foot(V{-46, 2.8, -26}, V{-46, 2.8, 26})
	s.profile(V{-25, 78, 0}, V{-46, 78, 0}, 2)
	return s
}

func lyingLegCurl(x float64) *Scene {
	s := &Scene{}
	p := trunk(V{0, 66, 0}, 88)
	p.lookAt(74)
	shin := lerp(184, 78, x)
	for i, z := range []float64{1, -1} {
		p.legDeg(i, 182, shin, V{-1, -1, 0})
		p.toes[i] = rot(shin + 62)
		p.hold(i, V{50, 40, 17 * z}, V{0, -.1, -z}, V{.3, 0, z})
	}
	body(s, p)
	s.cushion(V{34, 51.8, 0}, rot(0), yUp, 34, 15)
	s.cushion(V{-18, 51.6, 0}, rot(2), rot(92), 19, 16)
	knee := p.knee[0]
	d, behind := rot(shin), rot(shin-90)
	pivot := V{knee[0], knee[1], 22}
	c := knee.add(d.mul(shank * .88)).add(behind.mul(8.6))
	s.cyl(pivot, side, 6.6, 2.4, gPlate)
	s.profile(pivot, V{c[0], c[1], 22}, 2)
	s.cyl(V{c[0], c[1], 2}, side, 1.4, 21, gMetal)
	s.cyl(V{c[0], c[1], 0}, side, 4.8, 17, gPad)
	s.beam(V{50, 47, -18}, V{50, 47, 18}, 1.5)
	for _, z := range []float64{17, -17} {
		s.cone(V{50, 47, z}, V{50, 33, z}, 1.6, 1.6, 0, gPad)
	}
	for _, q := range []float64{-20, 40} {
		s.profile(V{q, 47, 0}, V{q, 3, 0}, 2.6)
		s.foot(V{q, 2.8, -24}, V{q, 2.8, 24})
	}
	s.profile(V{pivot[0], pivot[1], 24}, V{pivot[0] + 6, 3, 24}, 2.2)
	s.profile(V{pivot[0] + 6, 3, 24}, V{-20, 3, 20}, 2)
	s.profile(V{-20, 2.8, 0}, V{92, 2.8, 0}, 2.6)
	s.stack(V{92, 0, 0}, 16*x)
	for _, z := range []float64{18, -18} {
		s.profile(V{92, 3, z}, V{92, 152, z}, 2.2)
	}
	s.profile(V{92, 152, -18}, V{92, 152, 18}, 2.4)
	s.foot(V{92, 2.8, -26}, V{92, 2.8, 26})
	return s
}

// carry lets both arms hang with a dumbbell in each hand.
func carry(s *Scene, p *Pose) {
	for i, z := range []float64{1, -1} {
		p.hold(i, p.shoulder[i].add(V{2, -61, 5 * z}), V{0, 0, -z}, V{-1, 0, .2 * z})
	}
	body(s, *p)
	s.dumbbell(p, 0)
	s.dumbbell(p, 1)
}

func lunge(x float64) *Scene {
	s := &Scene{}
	p := trunk(V{lerp(2, -1, x), lerp(80, 51, x), 0}, lerp(3, 7, x))
	p.foot(0, V{40, ankleUp, 9}, V{1, .25, .05})
	p.onBall(1, V{-40, 0, -9}, lerp(48, 62, x), V{1, -.25, 0})
	carry(s, &p)
	return s
}

func splitSquat(x float64) *Scene {
	s := &Scene{}
	p := trunk(V{lerp(6, -7, x), lerp(85, 51, x), 0}, lerp(6, 17, x))
	p.lookAt(lerp(2, 8, x))
	p.foot(0, V{28, ankleUp, 9}, V{1, .2, .05})
	// The instep lies on the bench and stays there: only the knee and the hip travel.
	p.foot(1, V{-41, 47.5, -9}, V{.6, -1, 0})
	p.toes[1] = rot(180 + 14)
	carry(s, &p)
	s.bench(V{-57, 43.5, 0}, V{0, 0, 1}, 42)
	return s
}

func goodMorning(x float64) *Scene {
	s := &Scene{}
	lean := lerp(6, 72, x)
	p := trunk(V{lerp(0, -26, x), lerp(88.6, 84, x), 0}, lean)
	p.lookAt(lean * .75)
	p.feet(0, ankleUp, 14, .12, V{1, 0, 0})
	bar := p.pelvis.add(p.up.mul(47)).sub(p.front.mul(10.5))
	palm := p.front.add(p.up.mul(.2))
	p.grip(bar, 36, palm, p.up.mul(-1).add(p.front.mul(-.3)).add(V{0, 0, .1}))
	body(s, p)
	s.barbell(bar, 17, 62)
	return s
}

func hipThrust(x float64) *Scene {
	s := &Scene{}
	lean := lerp(-52, -90, x)
	turn := V{0, 53, 0} // where the shoulder blades rest on the bench
	p := trunk(turn, lean)
	p.shift(turn.sub(p.pelvis.add(p.up.mul(37))))
	p.lookAt(lerp(-48, -62, x))
	p.feet(80, ankleUp, 15, .22, V{.2, 1, 0})
	bar := p.pelvis.add(p.front.mul(16)).add(p.up.mul(4))
	p.grip(bar, 31, p.front.mul(-1).add(V{.4, 0, 0}), V{-.6, -.7, 1})
	body(s, p)
	s.barbell(bar, 20, 62)
	s.push(&Prim{kind: kCyl, c: V{bar[0], bar[1], 0}, u: side, r: V{4, 19, 0}, r1: 1, group: gPad})
	s.bench(V{-6, 42, 0}, side, 48)
	return s
}

func gluteBridge(x float64) *Scene {
	s := &Scene{}
	s.mat(-84, 74)
	lean := lerp(-90, -119, x)
	turn := V{-40, 12, 0}
	p := trunk(turn, lean)
	p.shift(turn.sub(p.pelvis.add(p.up.mul(40))))
	p.lookAt(-91)
	p.headF = rot(88)
	head := p.neck.add(p.headU.mul(15))
	p.neck = p.neck.add(V{0, math.Max(0, 11.5-head[1]) * .6, 0})
	p.feet(41, ankleUp, 13, .16, V{.25, 1, 0})
	for i, z := range []float64{1, -1} {
		p.place(i, V{12, 0, 28 * z}, xFwd, V{0, -1, 0}, V{-.2, .4, .9 * z})
	}
	body(s, p)
	return s
}

func hipAbduction(x float64) *Scene {
	s := &Scene{}
	p := trunk(V{0, 56, 0}, -12)
	p.lookAt(-2)
	a := lerp(5, 40, x) * math.Pi / 180
	for i, z := range []float64{1, -1} {
		d := V{math.Cos(a), .03, math.Sin(a) * z}.norm()
		p.knee[i] = p.hip[i].add(d.mul(thigh))
		out := V{-math.Sin(a), 0, math.Cos(a) * z}
		p.ankle[i] = p.knee[i].add(V{.12 * d[0], -1, .12 * d[2]}.norm().mul(shank))
		p.kneeF[i] = d.add(yUp)
		p.toes[i] = V{d[0], 0, d[2]}
		p.hold(i, V{4, 47, 26 * z}, V{0, -1, 0}, V{-1, 0, .5 * z})
		s.cyl(p.bar[i], xFwd, 1.8, 7, gPad)
		s.profile(p.bar[i].sub(V{0, 1, 0}), V{4, 34, 14 * z}, 1.4)
		// Pads push from the outer side of the knees.
		c := p.knee[i].sub(d.mul(3)).add(out.mul(10.5))
		s.box(c, d, out, 11, 3, 8, 2.6, gPad)
		s.profile(c.add(out.mul(4)), V{10, 30, 8 * z}, 2)
		step := p.ankle[i].sub(V{0, ankleUp + 1.4, 0}).add(d.mul(5))
		s.box(step, d, yUp, 13, 1.4, 6.5, .6, gPlate)
		s.profile(step, V{12, 12, 6 * z}, 1.8)
	}
	body(s, p)
	s.cushion(p.pelvis.sub(p.front.mul(13.6)).add(p.up.mul(27)), p.up, p.front, 31, 16)
	s.cushion(V{8, 42.4, 0}, xFwd, yUp, 17, 17)
	s.profile(V{8, 38, 0}, V{8, 3, 0}, 3.2)
	s.profile(V{-46, 2.8, 0}, V{40, 2.8, 0}, 2.8)
	s.foot(V{40, 2.8, -22}, V{40, 2.8, 22})
	s.stack(V{-44, 0, 0}, 16*x)
	for _, z := range []float64{18, -18} {
		s.profile(V{-44, 3, z}, V{-44, 152, z}, 2.2)
	}
	s.profile(V{-44, 152, -18}, V{-44, 152, 18}, 2.4)
	s.foot(V{-44, 2.8, -26}, V{-44, 2.8, 26})
	s.profile(V{-22, 78, 0}, V{-44, 78, 0}, 2)
	return s
}

func standingCalf(x float64) *Scene {
	s := &Scene{}
	const step = 17.0
	deg := lerp(-14, 34, x)
	ball := V{8, step, 0}
	ankle := ball.sub(rot(-deg).mul(11)).add(rot(90 - deg).mul(ankleUp))
	p := trunk(ankle.add(V{3, 81.2, 0}), 2)
	for i, z := range []float64{1, -1} {
		p.onBall(i, V{ball[0], step, 9 * z}, deg, V{1, 0, 0})
		sh := p.shoulder[i]
		p.hold(i, sh.add(V{19, -4, 3 * z}), V{0, 0, -z}, V{-.1, -1, .5 * z})
		s.box(sh.add(V{0, 9.4, -3.5 * z}), xFwd, yUp, 12, 3, 5.5, 2.6, gPad)
		s.profile(sh.add(V{12, 11, -3.5 * z}), V{40, sh[1] + 11, 15 * z}, 2)
		s.cone(p.bar[i].add(V{0, 7, 0}), p.bar[i].sub(V{0, 7, 0}), 1.7, 1.7, 0, gPad)
		s.beam(p.bar[i].add(V{0, 7, 0}), sh.add(V{19, 11, 0}), 1.4)
	}
	body(s, p)
	lift := p.shoulder[0][1]
	s.profile(V{40, lift + 11, -17}, V{40, lift + 11, 17}, 2.4)
	s.box(V{16, step - 2, 0}, xFwd, yUp, 9, 2, 24, 1, gPlate)
	for _, z := range []float64{20, -20} {
		s.profile(V{18, step - 3, z}, V{18, 3, z}, 2)
		s.profile(V{52, 3, z}, V{52, 176, z}, 2.4)
		s.foot(V{-14, 2.8, z}, V{66, 2.8, z})
	}
	s.profile(V{52, 176, -20}, V{52, 176, 20}, 2.4)
	s.profile(V{40, lift + 11, 0}, V{52, lift + 11, 0}, 2.2)
	s.stack(V{52, 0, 0}, 15*x)
	return s
}

func seatedCalf(x float64) *Scene {
	s := &Scene{}
	const step = 14.0
	deg := lerp(-14, 30, x)
	p := trunk(V{0, 58, 0}, 4)
	p.lookAt(4)
	for i, z := range []float64{1, -1} {
		p.onBall(i, V{51, step, 10 * z}, deg, V{.3, 1, 0})
	}
	t := mix(p.hip[0], p.knee[0], .84)
	pad := V{t[0], t[1] + 12.4, 0}
	for i, z := range []float64{1, -1} {
		p.hold(i, V{pad[0] + 13, pad[1] + 13, 11 * z}, V{0, -.3, -z}, V{-.2, -1, .3 * z})
	}
	body(s, p)
	s.box(pad, xFwd, yUp, 7, 3.4, 21, 3, gPad)
	pivot := V{88, 52, 0}
	s.profile(pad.add(V{2, 5, 0}), pivot.add(V{0, 4, 0}), 2.4)
	s.profile(pad.add(V{0, 3, 0}), pad.add(V{3, 6, 0}), 2)
	for i := range p.bar {
		s.cone(p.bar[i].add(V{0, 7, 0}), p.bar[i].sub(V{0, 7, 0}), 1.7, 1.7, 0, gPad)
		s.beam(p.bar[i].sub(V{0, 7, 0}), pad.add(V{13, 4.5, 0}), 1.4)
	}
	s.cyl(pivot.add(V{0, 4, 0}), side, 4, 5, gPlate)
	s.profile(pivot.add(V{0, 4, 0}), V{88, 3, 0}, 2.8)
	c := mix(pad, pivot, .55).add(V{0, 12, 0})
	s.profile(c.add(V{0, -9, 0}), c, 1.8)
	s.cyl(c, side, 2.2, 16, gMetal)
	for _, q := range []float64{9, -9} {
		s.disc(V{c[0], c[1], q}, 15, 1.9)
	}
	s.cushion(V{4, 44.4, 0}, xFwd, yUp, 17, 15)
	s.profile(V{2, 41, 0}, V{2, 3, 0}, 2.8)
	s.profile(V{-12, 2.8, 0}, V{94, 2.8, 0}, 2.8)
	s.foot(V{-12, 2.8, -22}, V{-12, 2.8, 22})
	s.foot(V{94, 2.8, -24}, V{94, 2.8, 24})
	s.box(V{59, step - 2, 0}, xFwd, yUp, 9, 2, 22, 1, gPlate)
	s.profile(V{60, step - 3, 0}, V{60, 3, 0}, 2.4)
	return s
}
