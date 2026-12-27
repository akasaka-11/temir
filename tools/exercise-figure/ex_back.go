package main

import "math"

func init() {
	add := func(name string, az, el float64, f func(float64) *Scene) {
		exercises[name] = Exercise{scene: f, az: az, el: el}
	}
	add("deadlift", 48, 12, func(x float64) *Scene { return pullFromFloor(x, 25) })
	add("romanian_deadlift", 56, 12, romanianDeadlift)
	add("chin_up", 212, 6, chinUp)
	add("lat_pulldown", 214, 12, latPulldown)
	add("barbell_row", 52, 12, barbellRow)
	add("dumbbell_row", 58, 16, dumbbellRow)
	add("seated_cable_row", 128, 16, cableRow)
	add("t_bar_row", 46, 16, tBarRow)
	add("back_extension", 62, 12, backExtension)
	add("shrug", 205, 8, shrug)
	add("chest_supported_row", 130, 22, chestSupportedRow)
	add("straight_arm_pulldown", 128, 10, straightArmPulldown)
}

// hanging returns the height of a bar held at depth x and half width w on straight arms.
func hanging(p *Pose, x, w float64) float64 {
	dx, dz := x-p.shoulder[0][0], w-p.shoulder[0][2]
	return p.shoulder[0][1] - math.Sqrt(math.Max(0, 61.5*61.5-dx*dx-dz*dz))
}

// pullFromFloor is a deadlift: x = 0 bar on the floor, 1 standing upright.
// The legs straighten first, the back rises once the bar has passed the knees.
func pullFromFloor(x, width float64) *Scene {
	const low = 21.5
	lean, hipX := 52-51*math.Pow(x, 2.2), -31*(1-x*x)
	s := &Scene{}
	p := trunk(V{hipX, 89, 0}, lean)
	barX := lerp(5, 13.5, x*x)
	if x < 1 {
		// The bar height gives the height of the hips.
		want := lerp(low, hanging(&p, barX, width), x)
		p.shift(V{0, math.Min(0, want-hanging(&p, barX, width)), 0})
	}
	p.lookAt(lean * .55)
	p.feet(0, ankleUp, 13, .15, V{1, 0, 0})
	bar := V{barX, hanging(&p, barX, width), 0}
	p.grip(bar, width, V{-1, 0, 0}, V{-1, 0, .3})
	body(s, p)
	s.barbell(bar, 21.5, 62)
	return s
}

// romanianDeadlift: the hips travel back over nearly straight legs, the bar slides down along them.
func romanianDeadlift(x float64) *Scene {
	s := &Scene{}
	hipX, leg, lean := lerp(0, -21, x), lerp(81.6, 78.5, x), lerp(1, 66, x)
	p := trunk(V{hipX, ankleUp + math.Sqrt(leg*leg-hipX*hipX), 0}, lean)
	p.lookAt(lean * .6)
	p.feet(0, ankleUp, 13, .12, V{1, 0, 0})
	barX := lerp(13.5, 9, x)
	bar := V{barX, hanging(&p, barX, 24), 0}
	p.grip(bar, 24, V{-1, 0, 0}, V{-1, 0, .3})
	body(s, p)
	s.barbell(bar, 21.5, 62)
	return s
}

func chinUp(x float64) *Scene {
	s := &Scene{}
	lean := lerp(2, -14, x)
	p := trunk(V{0, lerp(147, 192, x) - 44.5, 0}, lean)
	p.shift(V{lerp(0, -9, x), 0, 0})
	for i := range p.shoulder {
		p.shoulder[i] = p.shoulder[i].add(V{0, lerp(5, 0, x), 0})
	}
	p.feet(p.pelvis[0]-24, p.pelvis[1]-62, 7, .05, V{1, 0, 0})
	p.toes = [2]V{{-.45, -1, 0}, {-.45, -1, 0}}
	p.grip(V{0, barTop, 0}, 15, V{-1, 0, 0}, V{1, -.4, .25})
	body(s, p)
	powerTower(s, 1)
	return s
}

func latPulldown(x float64) *Scene {
	s := &Scene{}
	lean := lerp(-2, -16, x)
	p := trunk(V{0, 56, 0}, lean)
	p.lookAt(lerp(-8, -4, x))
	p.feet(40, ankleUp, 14, .15, V{.2, 1, 0})
	for i := range p.shoulder {
		p.shoulder[i] = p.shoulder[i].add(V{0, lerp(4, -1, x), 0})
	}
	sh := p.shoulder[0]
	bar := mix(V{sh[0] + 14, sh[1] + 51, 0}, V{sh[0] + 21, sh[1] - 1, 0}, x)
	bar[2] = 0
	p.grip(bar, 38, V{1, .1, 0}, V{lerp(.2, -.35, x), -1, .8})
	body(s, p)
	s.cushion(V{6, 42.5, 0}, xFwd, yUp, 17, 16)
	s.profile(V{6, 39, 0}, V{6, 3, 0}, 2.6)
	thighTop := mix(p.hip[0], p.knee[0], .72)
	s.roller(V{thighTop[0], thighTop[1] + 13, 0}, 25, 5.5)
	s.profile(V{thighTop[0], thighTop[1] + 13, 0}, V{62, thighTop[1] + 13, 0}, 2)
	// Tower in front, its pulley above the bar.
	s.stack(V{78, 0, 0}, 26*x)
	for _, z := range []float64{18, -18} {
		s.profile(V{78, 3, z}, V{78, 208, z}, 2.4)
	}
	s.profile(V{62, 3, 0}, V{62, 208, 0}, 2.6)
	s.profile(V{78, 208, -18}, V{78, 208, 18}, 2.4)
	s.profile(V{82, 208, 0}, V{14, 208, 0}, 2.8)
	s.pulley(V{18, 201, 0}, side)
	s.profile(V{-12, 2.8, 0}, V{80, 2.8, 0}, 2.6)
	s.foot(V{-12, 2.8, -24}, V{-12, 2.8, 24})
	s.foot(V{84, 2.8, -26}, V{84, 2.8, 26})
	top := V{bar[0], bar[1] + 9, 0}
	s.cable(V{15, 197, 0}, top)
	s.cone(top, bar, .8, .8, 0, gMetal)
	s.beam(V{bar[0], bar[1], -46}, V{bar[0], bar[1], 46}, 1.4)
	for _, q := range []float64{1, -1} {
		s.beam(V{bar[0], bar[1], 46 * q}, V{bar[0] - 1, bar[1] - 8, 58 * q}, 1.4)
		s.cone(V{bar[0] - .4, bar[1] - 3, 50 * q}, V{bar[0] - 1, bar[1] - 8, 58 * q}, 2, 2, 0, gPad)
	}
	return s
}

func barbellRow(x float64) *Scene {
	s := &Scene{}
	const lean = 58.0
	p := trunk(V{-24, 74, 0}, lean)
	p.lookAt(lean * .7)
	p.feet(-2, ankleUp, 14, .15, V{1, 0, 0})
	low := V{9, hanging(&p, 9, 27), 0}
	high := p.pelvis.add(p.up.mul(17)).sub(p.front.mul(-13.2))
	bar := mix(low, high, x)
	bar[2] = 0
	p.grip(bar, 27, V{-1, 0, 0}, V{-1, lerp(-.2, .9, x), .45})
	body(s, p)
	s.barbell(bar, 18, 58)
	return s
}

func dumbbellRow(x float64) *Scene {
	s := &Scene{}
	const lean = 76.0
	p := trunk(V{-16, 82, 0}, lean)
	p.lookAt(lean * .85)
	// Right knee and hand rest on the bench, left foot stands on the floor.
	p.hip[0], p.hip[1] = p.hip[0].add(V{0, 0, 2}), p.hip[1].add(V{0, 0, 2})
	p.foot(0, V{-12, ankleUp, 27}, V{1, 0, .15})
	knee := V{-13, 48, -9}
	p.knee[1] = p.hip[1].add(knee.sub(p.hip[1]).norm().mul(thigh))
	p.ankle[1] = p.knee[1].add(V{-shank, 3, 0}.norm().mul(shank))
	p.kneeF[1] = V{1, -1, 0}
	p.toes[1] = V{-.8, -.6, 0}
	kneeY := p.knee[1][1]
	pad := kneeY - 5.5
	p.place(1, V{32, pad, -17}, xFwd, V{0, -1, 0}, V{-.5, 0, -1})
	sh := p.shoulder[0]
	low := sh.add(V{3, -61, 2})
	high := p.pelvis.add(V{9, -3, 24})
	p.hold(0, mix(low, high, x), V{0, 0, -1}, V{-1, lerp(0, 1.2, x), .25})
	body(s, p)
	s.dumbbell(&p, 0)
	s.bench(V{0, pad, -11}, xFwd, 49)
	return s
}

// rowSeat is a long low bench; the legs are pushed against a foot plate.
func cableRow(x float64) *Scene {
	s := &Scene{}
	lean := lerp(24, -5, x)
	p := curled(V{0, 50, 0}, lean*.6, lean*.4+4)
	p.lookAt(lean * .3)
	for i, z := range []float64{1, -1} {
		p.foot(i, V{66, 41, 12 * z}, V{.1, 1, .1 * z})
		p.toes[i] = rot(64)
	}
	far := V{58, 80, 0}
	near := V{p.pelvis[0] + 18, 68, 0}
	bar := mix(far, near, x)
	for i, z := range []float64{1, -1} {
		p.hold(i, V{bar[0], bar[1], 6 * z}, V{0, 0, -z}, V{-1, -.35, .35 * z})
	}
	body(s, p)
	s.cushion(V{4, 36.5, 0}, xFwd, yUp, 28, 15)
	for _, q := range []float64{-12, 22} {
		s.profile(V{q, 33, 0}, V{q, 3, 0}, 2.4)
	}
	s.profile(V{-14, 2.8, 0}, V{104, 2.8, 0}, 2.6)
	s.foot(V{-14, 2.8, -22}, V{-14, 2.8, 22})
	for _, z := range []float64{12, -12} { // foot plates
		n := rot(154)
		s.box(V{66, 41, z}.sub(n.mul(ankleUp+1.6)).add(rot(64).mul(4)), rot(64), n, 16, 1.4, 8, .8, gPlate)
	}
	s.profile(V{78, 34, 0}, V{78, 3, 0}, 2.4)
	s.beam(V{76, 36, -14}, V{76, 36, 14}, 1.8)
	s.towerTop = 122
	exit := s.column(V{118, 0, 0}, V{-1, 0, 0}, 72, 26*x)
	// Narrow handle with two parallel grips.
	tip := V{bar[0] + 13, bar[1], 0}
	s.cable(exit, tip)
	for _, z := range []float64{6, -6} {
		s.beam(tip, V{bar[0], bar[1] + 7, z}, .9)
		s.beam(tip, V{bar[0], bar[1] - 7, z}, .9)
		s.cone(V{bar[0], bar[1] + 7, z}, V{bar[0], bar[1] - 7, z}, 1.6, 1.6, 0, gPad)
	}
	return s
}

func tBarRow(x float64) *Scene {
	s := &Scene{}
	const lean = 52.0
	p := trunk(V{-24, 75, 0}, lean)
	p.lookAt(lean * .65)
	p.feet(-2, ankleUp, 21, .2, V{1, 0, 0})
	pivot := V{-92, 6, 0}
	low := V{14, hanging(&p, 14, 9), 0}
	r := low.sub(pivot).len()
	a0 := math.Atan2(low[1]-pivot[1], low[0]-pivot[0])
	a := a0 + lerp(0, .23, x)
	bar := pivot.add(V{math.Cos(a) * r, math.Sin(a) * r, 0})
	for i, z := range []float64{1, -1} {
		p.hold(i, bar.add(V{0, 0, 9 * z}), V{0, 0, -z}, V{-1, lerp(-.2, .8, x), .4 * z})
	}
	body(s, p)
	u := bar.sub(pivot).norm()
	n := ortho(yUp, u)
	under := n.mul(-6)
	s.cone(pivot, bar.add(under).add(u.mul(24)), 1.4, 1.4, 0, gMetal)
	s.cyl(bar.add(under).add(u.mul(22)), u, 2.3, 12, gMetal)
	for _, d := range []float64{18, 22, 26} {
		c := bar.add(under).add(u.mul(d))
		s.push(&Prim{kind: kCyl, c: c, u: u, r: V{17, 1.7, 0}, r1: .5, group: gPlate})
		s.push(&Prim{kind: kCyl, c: c, u: u, r: V{17.4, 1.9, 14.6}, r1: .4, group: gPlate})
	}
	for _, z := range []float64{9, -9} {
		ax := p.handAxis(0)
		h := bar.add(V{0, 0, z})
		s.cone(h.sub(ax.mul(7)), h.add(ax.mul(7)), 1.6, 1.6, 0, gPad)
		s.beam(h.sub(ax.mul(7)), bar.add(under).sub(u.mul(6)), 1.1)
	}
	s.box(pivot.add(V{0, -3, 0}), xFwd, yUp, 12, 2.6, 12, .8, gPlate)
	s.cyl(pivot, side, 3.4, 5, gMetal)
	return s
}

func backExtension(x float64) *Scene {
	s := &Scene{}
	const leg = 42.0 // tilt of the legs on the 45 degree bench
	legU := rot(leg)
	ankle := V{-62, 22, 0}
	pelvis := ankle.add(legU.mul(81))
	lean := lerp(118, 90-leg, x)
	p := curled(pelvis, lean*.86+.14*(90-leg)-lerp(12, 0, x), lerp(12, 0, x)*1.6)
	p.lookAt(lean - 6)
	for i, z := range []float64{1, -1} {
		p.foot(i, V{ankle[0], ankle[1], 9.5 * z}, rot(leg-90))
		p.toes[i] = rot(leg - 90)
		// Arms are crossed over the chest.
		sh := p.shoulder[i]
		at := sh.sub(p.chestU.mul(9)).add(p.chestF.mul(14)).add(V{0, 0, -27 * z})
		p.place(i, at.add(p.chestF.mul(2.5*float64(i))), V{0, 0, -z}.add(p.chestU.mul(.5)).norm(), p.chestF.mul(-1), p.chestU.mul(-1).add(p.chestF.mul(.3)).add(V{0, 0, .3 * z}))
	}
	body(s, p)
	n := rot(leg - 90) // away from the legs, to the front of the thighs
	pad := pelvis.sub(legU.mul(17)).add(n.mul(12))
	s.cushion(pad, legU, n.mul(-1), 13, 17)
	post := pad.add(n.mul(4)).sub(legU.mul(4))
	s.profile(post, V{post[0] - 2, 3, 0}, 2.6)
	shin := ankle.add(legU.mul(9))
	s.roller(shin.sub(n.mul(8.2)), 19, 4)
	s.profile(shin.sub(n.mul(8.2)), V{shin[0] - 14, 3, 0}, 2)
	s.box(ankle.sub(legU.mul(ankleUp+1.4)).add(n.mul(4)), n, legU, 11, 1.4, 17, .6, gPlate)
	base := post[0] + 12
	s.profile(V{ankle[0] - 16, 2.8, 0}, V{base, 2.8, 0}, 2.6)
	s.foot(V{ankle[0] - 16, 2.8, -24}, V{ankle[0] - 16, 2.8, 24})
	s.foot(V{base, 2.8, -24}, V{base, 2.8, 24})
	return s
}

func shrug(x float64) *Scene {
	s := &Scene{}
	p := trunk(V{0, 88.8, 0}, 3)
	p.feet(0, ankleUp, 13, .1, V{1, 0, 0})
	for i, z := range []float64{1, -1} {
		p.shoulder[i] = p.shoulder[i].add(V{0, 8.5 * x, -2.2 * x * z})
	}
	bar := V{14, 0, 0}
	q := p
	q.shoulder[0][2] = 18.6
	bar[1] = hanging(&q, 14, 25)
	p.grip(bar, 25, V{-1, 0, 0}, V{-1, 0, .3})
	body(s, p)
	s.barbell(bar, 21.5, 62)
	return s
}

func chestSupportedRow(x float64) *Scene {
	s := &Scene{}
	const lean = 52.0
	p := trunk(V{-22, 72, 0}, lean)
	p.lookAt(lean * .8)
	for i, z := range []float64{1, -1} {
		p.onBall(i, V{-58, 0, 15 * z}, 32, V{1, 0, 0})
		sh := p.shoulder[i]
		low := sh.add(V{1, -60.5, 3 * z})
		high := p.pelvis.add(p.up.mul(20)).add(V{0, 0, 29 * z}).sub(p.front.mul(1))
		p.hold(i, mix(low, high, x), V{0, 0, -z}, V{-1, lerp(-.1, .55, x), .55 * z})
	}
	body(s, p)
	s.dumbbell(&p, 0)
	s.dumbbell(&p, 1)
	c := p.pelvis.add(p.up.mul(23)).add(p.front.mul(15.4))
	s.cushion(c, p.up, p.front.mul(-1), 31, 13)
	seat := c.sub(p.up.mul(38)).add(p.front.mul(5))
	s.cushion(seat.add(V{-9, -2, 0}), xFwd, yUp, 13, 13)
	s.profile(seat.add(V{-6, -5, 0}), V{seat[0] - 6, 3, 0}, 2.6)
	hi := c.add(p.up.mul(8)).add(p.front.mul(4))
	s.profile(hi, V{hi[0] + 8, 5, 0}, 2.2)
	s.profile(V{seat[0] - 14, 2.8, 0}, V{hi[0] + 16, 2.8, 0}, 2.6)
	s.foot(V{seat[0] - 14, 2.8, -20}, V{seat[0] - 14, 2.8, 20})
	s.foot(V{hi[0] + 16, 2.8, -24}, V{hi[0] + 16, 2.8, 24})
	return s
}

func straightArmPulldown(x float64) *Scene {
	s := &Scene{}
	lean := lerp(30, 14, x)
	p := trunk(V{-12, 86, 0}, lean)
	p.lookAt(lean * .5)
	p.feet(0, ankleUp, 12, .12, V{1, 0, 0})
	sh := p.shoulder[0]
	a := lerp(28, -72, x)
	bar := V{sh[0], sh[1], 0}.add(rot(a).mul(59))
	p.grip(bar, 21, rot(a-90), rot(a+90).add(V{0, 0, .5}))
	body(s, p)
	exit := s.column(V{122, 0, 0}, V{-1, 0, 0}, 190, 28*x)
	top := bar.add(exit.sub(bar).norm().mul(8))
	s.cable(exit, top)
	s.cone(top, bar, .9, .9, 0, gMetal)
	s.beam(V{bar[0], bar[1], -28}, V{bar[0], bar[1], 28}, 1.4)
	return s
}
