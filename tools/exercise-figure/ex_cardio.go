package main

import "math"

// Cardio movements are cycles: x runs from 0 to 1 and joins up with 0 again.
func init() {
	add := func(name string, az, el float64, loop bool, f func(float64) *Scene) {
		exercises[name] = Exercise{scene: f, az: az, el: el, loop: loop}
	}
	add("outdoor_run", 66, 8, true, outdoorRun)
	add("treadmill_run", 62, 12, true, func(x float64) *Scene { return treadmill(x, 0) })
	add("incline_walk", 62, 12, true, func(x float64) *Scene { return treadmill(x, 9) })
	add("farmers_walk", 48, 8, true, farmersWalk)
	add("stationary_bike", 66, 12, true, bike)
	add("rowing_machine", 66, 14, false, rower)
	add("elliptical", 60, 12, true, elliptical)
	add("stair_climber", 62, 12, true, stairs)
	add("jump_rope", 152, 8, true, jumpRope)
	add("swimming", 58, 28, true, swimming)
}

// key is a moment of a cycle: ankle position relative to the point under the hip and foot pitch.
type key struct{ t, x, y, pitch float64 }

var runKeys = []key{{0, 17, 9.5, 8}, {.14, 2, 8.5, 0}, {.34, -31, 20, -42}, {.5, -45, 44, -88}, {.66, -16, 48, -62}, {.82, 22, 32, -8}, {1, 17, 9.5, 8}}
var walkKeys = []key{{0, 27, 10, 18}, {.12, 19, 8.5, 0}, {.4, -10, 8.5, 0}, {.6, -31, 17, -36}, {.72, -20, 20, -40}, {.86, 14, 14, 0}, {1, 27, 10, 18}}

func at(keys []key, t float64) key {
	t -= math.Floor(t)
	for i := 1; i < len(keys); i++ {
		if a, b := keys[i-1], keys[i]; t <= b.t {
			q := (t - a.t) / (b.t - a.t)
			return key{t, lerp(a.x, b.x, q), lerp(a.y, b.y, q), lerp(a.pitch, b.pitch, q)}
		}
	}
	return keys[0]
}

// stride moves both legs through the cycle on ground that rises by slope degrees.
func (p *Pose) stride(keys []key, x, slope float64) {
	for i, z := range []float64{1, -1} {
		k := at(keys, x+.5*float64(i))
		g := math.Tan(slope * math.Pi / 180)
		p.foot(i, V{k.x, k.y + k.x*g, 8 * z}, V{1, .15, 0})
		p.toes[i] = rot(k.pitch + slope)
	}
}

// swingArms moves bent arms against the legs; bent is the angle of the elbow.
func (p *Pose) swingArms(x, size, bent float64) {
	for i, z := range []float64{1, -1} {
		// The arm is forward when the leg of the same side is behind.
		w := -math.Cos(2 * math.Pi * (x + .5*float64(i)))
		u := -96 + size*w
		p.armDeg(i, u, u+bent+12*w, 5, V{0, 0, -z})
		in := V{0, 0, -4 * z * math.Max(0, w)}
		p.wrist[i], p.bar[i] = p.wrist[i].add(in), p.bar[i].add(in.mul(1.3))
	}
}

func runner(s *Scene, x float64) Pose {
	p := trunk(V{0, 87 + 2.5*math.Cos(4*math.Pi*(x-.42)), 0}, 9)
	p.lookAt(3)
	p.stride(runKeys, x, 0)
	p.swingArms(x, 42, 92)
	body(s, p)
	return p
}

func outdoorRun(x float64) *Scene {
	s := &Scene{}
	runner(s, x)
	// A strip of road with a dashed line that moves back under the runner.
	s.box(V{0, -1.2, 0}, xFwd, yUp, 92, 1.2, 36, .6, gPlate)
	for i := -2; i < 3; i++ {
		c := 46*float64(i) + 23 - 46*x
		a, b := math.Max(c-11, -90), math.Min(c+11, 90)
		if b-a > 3 {
			s.box(V{(a + b) / 2, .1, 26}, xFwd, yUp, (b-a)/2, .35, 1.6, .2, gMetal)
		}
	}
	return s
}

func treadmill(x, slope float64) *Scene {
	s := &Scene{}
	const deck = 18.0
	var p Pose
	if slope == 0 {
		p = runner(s, x)
	} else {
		p = trunk(V{0, 86.5, 0}, 13)
		p.lookAt(5)
		p.stride(walkKeys, x, slope)
		p.swingArms(x, 24, 62)
		body(s, p)
	}
	// The body was posed with the belt at height 0, so the machine goes below it.
	u, n := rot(slope), rot(slope+90)
	at := func(a, h, z float64) V { return u.mul(a).add(n.mul(h)).add(V{0, 0, z}) }
	s.box(at(0, -2, 0), u, n, 74, 2, 21, 1.6, gPad)
	for _, z := range []float64{26, -26} {
		s.box(at(0, -3, z), u, n, 77, 4, 4.4, 1.4, gMetal)
		foot := at(62, -4, z)
		top := foot.add(V{8, 118, 0})
		s.profile(foot, top, 2.6)
		s.beam(top.add(V{-2, -14, 0}), top.add(V{-36, -18, 0}), 1.8)
		s.cone(top.add(V{-14, -15.4, 0}), top.add(V{-36, -18, 0}), 2.3, 2.3, 0, gPad)
	}
	s.cyl(at(-74, -2, 0), side, 3.4, 22, gMetal)
	hood := at(68, 3, 0)
	s.box(hood, u, n, 11, 6, 24, 3, gPlate)
	top := at(62, -4, 0).add(V{6, 118, 0})
	s.box(top, rot(118), rot(208), 11, 2.4, 29, 2, gPlate)
	s.box(top.add(rot(208).mul(2.4)), rot(118), rot(208), 7, .8, 15, .8, gPad)
	floor := -deck
	if slope > 0 {
		floor = at(-74, -8, 0)[1] - 4
		s.profile(at(56, -6, 22), V{at(56, 0, 0)[0], floor + 3, 22}, 2.4)
		s.profile(at(56, -6, -22), V{at(56, 0, 0)[0], floor + 3, -22}, 2.4)
	} else {
		floor = -11
	}
	s.foot(V{62, floor + 2.8, -28}, V{62, floor + 2.8, 28})
	s.foot(V{-60, floor + 2.8, -28}, V{-60, floor + 2.8, 28})
	return s
}

func farmersWalk(x float64) *Scene {
	s := &Scene{}
	p := trunk(V{0, 86.5, 0}, 4)
	p.stride(walkKeys, x, 0)
	for i, z := range []float64{1, -1} {
		w := -math.Cos(2 * math.Pi * (x + .5*float64(i)))
		p.hold(i, p.shoulder[i].add(V{5 * w, -61, 6 * z}), V{0, 0, -z}, V{-1, 0, .2 * z})
	}
	body(s, p)
	s.dumbbell(&p, 0)
	s.dumbbell(&p, 1)
	return s
}

func bike(x float64) *Scene {
	s := &Scene{}
	p := curled(V{-8, 98, 0}, 26, 14)
	p.lookAt(20)
	crank := V{10, 32, 0}
	const arm = 17.0
	for i, z := range []float64{1, -1} {
		a := -360*x + 180*float64(i) + 60
		pedal := crank.add(rot(a).mul(arm))
		pitch := -12 - 10*math.Cos((a-200)*math.Pi/180)
		ankle := pedal.sub(rot(pitch).mul(9)).add(rot(pitch + 90).mul(ankleUp + 1.4))
		p.foot(i, ankle.add(V{0, 0, 11 * z}), V{1, .3, 0})
		p.toes[i] = rot(pitch)
		p.hold(i, V{58, 108, 17 * z}, V{.2, -1, 0}, V{-.3, -1, .4 * z})
		s.cone(crank.add(V{0, 0, 6 * z}), pedal.add(V{0, 0, 6 * z}), 1.9, 1.5, 0, gMetal)
		s.box(pedal.add(V{0, 0, 11 * z}), rot(pitch), rot(pitch+90), 5, 1.2, 4.5, .6, gPlate)
		s.cone(V{58, 108, 23 * z}, V{58, 108, 9 * z}, 1.9, 1.9, 0, gPad)
		s.beam(V{58, 108, 9 * z}, V{52, 104, 0}, 1.7)
	}
	body(s, p)
	// Saddle, frame, flywheel, display.
	s.box(V{-12, 84.6, 0}, rot(2), rot(92), 9, 2.6, 9, 2.4, gPad)
	s.box(V{1, 84.8, 0}, rot(-2), rot(88), 9, 2.2, 3, 2, gPad)
	s.profile(V{-11, 82, 0}, V{2, 34, 0}, 2.6)
	s.cyl(crank, side, 9, 3.4, gPlate)
	s.profile(V{4, 34, 0}, V{46, 40, 0}, 3)
	s.profile(V{40, 38, 0}, V{52, 105, 0}, 2.6)
	s.cyl(V{52, 32, 0}, side, 23, 3, gPlate)
	s.ring(V{52, 32, 0}, side, 23, 19, 3.8, gMetal)
	s.cyl(V{52, 32, 0}, side, 4, 5, gMetal)
	s.box(V{60, 119, 0}, rot(112), rot(202), 8, 1.8, 11, 1.4, gPlate)
	s.profile(V{52, 104, 0}, V{61, 116, 0}, 1.6)
	s.profile(V{4, 32, 0}, V{-18, 4, 0}, 2.6)
	s.profile(V{-24, 2.8, 0}, V{76, 2.8, 0}, 2.6)
	s.foot(V{-24, 2.8, -24}, V{-24, 2.8, 24})
	s.foot(V{76, 2.8, -24}, V{76, 2.8, 24})
	return s
}

func rower(x float64) *Scene {
	s := &Scene{}
	// Legs push first, then the trunk leans back, the arms pull last.
	legs := math.Min(1, x/.6)
	lean := lerp(26, -22, math.Max(0, math.Min(1, (x-.2)/.7)))
	arms := math.Max(0, (x-.5)/.5)
	p := curled(V{lerp(18, -20, legs), 44, 0}, lean*.65, lean*.35+6)
	p.lookAt(lean * .25)
	for i, z := range []float64{1, -1} {
		p.foot(i, V{58, 27, 10 * z}, V{.1, 1, .12 * z})
		p.toes[i] = rot(48)
	}
	sh := p.shoulder[0]
	far := V{sh[0] + math.Sqrt(60*60-math.Pow(sh[1]-72, 2)), 72, 0}
	near := p.pelvis.add(p.up.mul(25)).add(p.front.mul(15))
	near[2] = 0
	bar := mix(far, near, arms)
	p.grip(bar, 13, V{-.1, -1, 0}, V{-1, -.5, .4})
	body(s, p)
	s.cone(bar.add(V{0, 0, 21}), bar.add(V{0, 0, -21}), 1.6, 1.6, 0, gPad)
	exit := V{84, 50, 0}
	s.cable(exit, bar)
	// Seat on a rail.
	s.box(V{p.pelvis[0] - 1, 30.6, 0}, xFwd, yUp, 12, 2.4, 15, 2, gPad)
	s.box(V{p.pelvis[0] - 1, 26, 0}, xFwd, yUp, 8, 2, 5, 1, gMetal)
	s.profile(V{-66, 20, 0}, V{84, 22, 0}, 3)
	s.profile(V{-62, 19, 0}, V{-62, 3, 0}, 2.4)
	s.foot(V{-62, 2.8, -20}, V{-62, 2.8, 20})
	for _, z := range []float64{10, -10} {
		s.box(V{58, 27, z}.sub(rot(138).mul(ankleUp+1.5)).add(rot(48).mul(4)), rot(48), rot(138), 15, 1.3, 6.5, .8, gPlate)
	}
	s.profile(V{62, 22, -14}, V{62, 22, 14}, 2)
	// Fan housing and display.
	s.cyl(V{98, 32, 0}, side, 26, 6, gPlate)
	s.ring(V{98, 32, 0}, side, 26, 22, 7.4, gMetal)
	for i := 0; i < 6; i++ {
		d := rot(60 * float64(i))
		s.cone(V{98, 32, 6.4}.add(d.mul(6)), V{98, 32, 6.4}.add(d.mul(21)), .8, .8, 0, gMetal)
	}
	s.cyl(V{98, 32, 0}, side, 5, 8, gMetal)
	s.foot(V{100, 2.8, -24}, V{100, 2.8, 24})
	s.profile(V{94, 56, 0}, V{80, 92, 0}, 1.8)
	s.box(V{78, 96, 0}, rot(108), rot(198), 8, 1.6, 10, 1.2, gPlate)
	return s
}

func elliptical(x float64) *Scene {
	s := &Scene{}
	p := trunk(V{0, 104, 0}, 6)
	p.lookAt(2)
	hub := V{-66, 40, 0}
	for i, z := range []float64{1, -1} {
		a := -360*x + 180*float64(i)
		d := rot(a)
		pedal := V{2 + 24*d[0], 20 + 9*d[1], 11 * z}
		pitch := -14 * d[1]
		if d[0] < 0 {
			pitch += 16 * d[0]
		}
		p.foot(i, pedal.add(V{0, ankleUp + 2, 0}), V{1, .15, 0})
		p.toes[i] = rot(pitch * .5)
		s.box(pedal.add(V{4, .6, 0}), rot(pitch*.5), rot(pitch*.5+90), 18, 1.6, 6.5, 1.2, gPlate)
		// The hand lever goes back when the pedal on its side goes forward.
		pivot := V{62, 82, 25 * z}
		q := rot(98 + 17*d[0])
		grip := pivot.add(q.mul(58)).add(V{-8, 0, -3 * z})
		p.hold(i, grip, V{0, -.1, -z}, V{-.4, -1, .5 * z})
		ax := p.handAxis(i)
		s.cone(grip.add(ax.mul(9)), grip.sub(ax.mul(9)), 1.8, 1.8, 0, gPad)
		s.beam(grip.sub(ax.mul(9*sign(ax[1]))), pivot, 1.7)
		low := pivot.add(q.mul(-46))
		s.beam(pivot, low, 1.7)
		s.cyl(pivot, side, 3.6, 3.4, gPlate)
		rear := hub.add(d.mul(17)).add(V{0, 0, 14 * z})
		s.beam(V{pedal[0] + 20, pedal[1], 14 * z}, V{low[0], low[1], 22 * z}, 1.6)
		s.profile(V{pedal[0] + 20, pedal[1], 14 * z}, rear, 1.9)
		s.beam(V{hub[0], hub[1], 14 * z}, rear, 1.8)
	}
	body(s, p)
	s.cyl(hub, side, 25, 7, gPlate)
	s.ring(hub, side, 25, 21, 8, gMetal)
	s.cyl(hub, side, 4, 15, gMetal)
	s.profile(V{66, 3, 0}, V{62, 134, 0}, 3)
	s.profile(V{62, 82, -25}, V{62, 82, 25}, 2)
	s.box(V{58, 140, 0}, rot(112), rot(202), 10, 1.8, 13, 1.4, gPlate)
	s.profile(V{-84, 2.8, 0}, V{72, 2.8, 0}, 2.8)
	s.foot(V{-84, 2.8, -26}, V{-84, 2.8, 26})
	s.foot(V{72, 2.8, -26}, V{72, 2.8, 26})
	return s
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

func stairs(x float64) *Scene {
	s := &Scene{}
	const run, rise = 24.0, 19.0
	// Step n has its middle at (n·run, 52 + n·rise); in one cycle the stairs move down two steps.
	step := func(n float64) V { return V{n * run, 52 + n*rise, 0} }
	p := trunk(V{0, 0, 0}, 12)
	p.shift(V{-3, 128, 0})
	p.lookAt(5)
	for i, z := range []float64{1, -1} {
		t := x + .5*float64(i)
		t -= math.Floor(t)
		var c V
		lift := 0.0
		if t < .6 { // on the step, going down with it
			c = step(1 - 2*t)
		} else {
			q := (t - .6) / .4
			c = mix(step(-.2), step(1), q)
			lift = 13 * math.Sin(math.Pi*q)
			c[0] -= 7 * math.Sin(math.Pi*q)
		}
		p.foot(i, c.add(V{-3, ankleUp + lift, 8.5 * z}), V{1, .2, 0})
		p.toes[i] = rot(-1.6 * lift)
		p.hold(i, V{32, 136, 29 * z}, V{0, -1, -.1 * z}, V{-.8, -.6, .4 * z})
	}
	body(s, p)
	for n := -2; n < 5; n++ {
		c := step(float64(n) - 2*x + 1)
		if c[0] < -40 || c[0] > 52 {
			continue
		}
		s.box(c.add(V{0, -2, 0}), xFwd, yUp, run/2, 2, 23, .8, gPlate)
		s.box(c.add(V{run / 2, rise/2 - 2, 0}), yUp, xFwd, rise/2-1, 1, 22, .5, gMetal)
	}
	for _, z := range []float64{29, -29} {
		// Side panel under the stairs, posts and handrail.
		a, b := V{-42, 5, z}, V{56, 82, z}
		s.profile(a, b, 5)
		s.profile(V{56, 82, z}, V{56, 3, z}, 3)
		s.profile(V{-46, 2.8, z}, V{62, 2.8, z}, 2.8)
		s.beam(V{56, 82, z}, V{58, 150, z}, 1.9)
		s.beam(V{58, 144, z}, V{32, 136, z}, 1.9)
		s.beam(V{32, 136, z}, V{-34, 108, z}, 1.9)
		s.beam(V{-34, 108, z}, V{-38, 8, z}, 1.9)
		s.cone(V{44, 139.7, z}, V{18, 130.1, z}, 2.3, 2.3, 0, gPad)
	}
	s.profile(V{-46, 2.8, -29}, V{-46, 2.8, 29}, 2.8)
	s.profile(V{62, 2.8, -29}, V{62, 2.8, 29}, 2.8)
	s.box(V{58, 158, 0}, rot(112), rot(202), 12, 2, 30, 1.6, gPlate)
	s.box(V{56, 159, 0}, rot(112), rot(202), 8, 1.6, 14, .8, gPad)
	return s
}

func jumpRope(x float64) *Scene {
	s := &Scene{}
	air := math.Max(0, math.Cos(2*math.Pi*x)) // the rope passes under the feet at x = 0
	p := trunk(V{0, lerp(84, 98, air), 0}, 4)
	p.lookAt(2)
	for i, z := range []float64{1, -1} {
		p.onBall(i, V{10, 11 * air, 7.5 * z}, lerp(8, 34, air), V{1, .1, 0})
		p.hold(i, p.shoulder[i].add(V{17, -41, 19 * z}), V{0, .3, -z}, V{-1, -.4, .2 * z})
	}
	body(s, p)
	c := mix(p.bar[0], p.bar[1], .5)
	half := p.bar[0][2]
	down := rot(-90 - 360*x)
	reach := c[1] - 2
	var pts []V
	const n = 28
	for i := 0; i <= n; i++ {
		a := math.Pi * float64(i) / n
		w := math.Copysign(math.Pow(math.Abs(math.Cos(a)), .8), math.Cos(a))
		pts = append(pts, c.add(V{0, 0, (half + 8) * w}).add(down.mul(reach*math.Pow(math.Sin(a), .62))))
	}
	for i := 0; i < n; i++ {
		s.cone(pts[i], pts[i+1], .75, .75, 0, gPad)
	}
	for i, z := range []float64{1, -1} {
		s.cone(p.bar[i].sub(V{0, 0, 6 * z}), p.bar[i].add(V{0, 0, 8 * z}), 1.7, 1.5, 0, gPlate)
	}
	return s
}

func swimming(x float64) *Scene {
	s := &Scene{}
	const water = 62.0
	p := trunk(V{0, 58, 0}, 84)
	p.lookAt(74)
	for i, z := range []float64{1, -1} {
		kick := 9 * math.Sin(2*math.Pi*(2*x+.5*float64(i)))
		p.legDeg(i, 184+kick*.6, 188+kick*1.4, V{0, -1, 0})
		p.toes[i] = rot(184 + kick*2 + 14)
		// Front crawl: under the water the hand pulls back, over it the bent arm swings forward.
		t := x + .5*float64(i)
		t -= math.Floor(t)
		sh := p.shoulder[i]
		if t < .6 {
			q := t / .6
			a := lerp(4, -168, q)
			r := lerp(57, 60, math.Abs(2*q-1)) - 14*math.Sin(math.Pi*q)
			d := rot(a)
			p.hold(i, sh.add(d.mul(r)).add(V{0, 0, (3 - 6*math.Sin(math.Pi*q)) * z}), rot(a-90), V{.3, .4, z})
		} else {
			q := (t - .6) / .4
			h := math.Sin(math.Pi * q)
			hand := V{lerp(-54, 57, q), lerp(-10, 5, q) + 15*h, (6 + 20*h) * z}
			p.hold(i, sh.add(hand), V{-.2, -1, 0}, V{-.1, 1, .6 * z})
		}
		p.flat[i] = p.wrist[i].sub(p.elbow[i]).norm()
		p.palm[i] = p.flexF[i]
	}
	body(s, p)
	// Water lines around the swimmer drift back.
	for j, z := range []float64{-66, -46, 62, 84} {
		wave := func(u float64) V {
			return V{u, water + 2.6*math.Sin(2*math.Pi*(u/46+x)+1.7*float64(j)), z + 2*math.Sin(u/30)}
		}
		from, to := -104+10*float64(j%3), 112-12*float64((j+1)%3)
		for u := from; u < to; u += 5 {
			s.cone(wave(u), wave(u+5), .6, .6, 0, gMetal)
		}
	}
	return s
}
