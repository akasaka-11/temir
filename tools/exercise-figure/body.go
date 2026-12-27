package main

import "math"

const (
	gSkin = iota
	gCloth
	gShoe
	gPad
	gMetal
	gPlate
)

// Seg is a limb segment with its own axes: along the bone, front, and outer side.
// Which side is "outer" follows from the front, so a turned arm carries its muscles with it.
type Seg struct {
	a, b    V
	u, f, o V
}

func seg(a, b, front V, z float64) Seg {
	u := b.sub(a).norm()
	f := ortho(front, u)
	return Seg{a, b, u, f, u.cross(f).mul(z)}
}

// at gives a point at the fraction t of the length, moved by f to the front and o outwards (cm).
func (g Seg) at(t, f, o float64) V { return mix(g.a, g.b, t).add(g.f.mul(f)).add(g.o.mul(o)) }

func (s *Scene) cone(a, b V, r1, r2, k float64, g int) *Prim {
	return s.push(&Prim{kind: kCone, c: a, b: b, r1: r1, r2: r2, k: k, group: g})
}
func (s *Scene) ell(c, u, f V, ru, rf, rs, k float64, g int) *Prim {
	return s.push(&Prim{kind: kEll, c: c, u: u, f: f, s: u.cross(f), r: V{ru, rf, rs}, k: k, group: g})
}

// tubes is a spindle muscle: points from origin to insertion and the radius at each of them.
func (s *Scene) tubes(k float64, radii []float64, points ...V) *Prim {
	return s.muscle(k, tube(points, radii))
}

type Pose struct {
	hip, knee, ankle [2]V // index 0: left (+z), 1: right (-z)
	kneeF            [2]V // where the kneecaps look
	pelvis, neck     V
	up, front        V       // axes of the pelvis
	chestU, chestF   V       // axes of the chest; they differ from the pelvis when the spine is curled
	curl             float64 // forward curl of the spine, degrees
	shoulder, elbow  [2]V
	wrist, bar       [2]V
	flexU, flexF     [2]V // front of the upper arm; where the palm faces
	headU, headF     V
	flex             [2]float64 // 0 = straight elbow, 1 = fully bent
	flat, palm       [2]V       // open hand: where the fingers point and the palm faces; zero = closed
	handU            [2]V       // direction of the closed hand when the wrist is bent; zero = in line with the forearm
	toes             [2]V       // where the toes point; zero value = standing on the floor
}

// The trunk under the muscles: half depth, half width and middle of its cross-section by height.
var (
	trunkU  = []float64{-8, 0, 8, 14, 22, 30, 38, 44, 50}
	trunkF  = []float64{9.0, 10.3, 9.2, 8.4, 9.2, 10.4, 9.8, 7.6, 5.4}
	trunkO  = []float64{14.2, 15.6, 14.4, 13.0, 13.8, 15.0, 14.0, 11.0, 6.6}
	trunkC  = []float64{-1.0, -1.0, -.2, .5, .5, 0, -.9, -1.8, -2.2}
	trunkLU [257][3]float64
)

func init() {
	for i := range trunkLU {
		h := trunkU[0] + (trunkU[len(trunkU)-1]-trunkU[0])*float64(i)/256
		j := 0
		for j < len(trunkU)-2 && h > trunkU[j+1] {
			j++
		}
		x := float64(j) + (h-trunkU[j])/(trunkU[j+1]-trunkU[j])
		c := make([]float64, len(trunkC))
		for n := range c {
			c[n] = trunkC[n] + 10
		}
		trunkLU[i] = [3]float64{curveF(trunkF, x), curveF(trunkO, x), curveF(c, x) - 10}
	}
}

func trunkAt(h float64) (rf, ro, fc float64) {
	x := (h - trunkU[0]) / (trunkU[len(trunkU)-1] - trunkU[0]) * 256
	i := max(0, min(255, int(x)))
	x -= float64(i)
	a, b := trunkLU[i], trunkLU[i+1]
	return a[0] + (b[0]-a[0])*x, a[1] + (b[1]-a[1])*x, a[2] + (b[2]-a[2])*x
}

// Trunk addresses points on the trunk of one side of the body.
// bu and bf are its axes at the pelvis, u and f at the chest; between them the spine is an arc.
type Trunk struct {
	c, bu, bf V
	u, f      V
	z         float64
	curl      float64 // radians
}

// The spine bends between these heights.
const curlFrom, curlTo = 6.0, 40.0

func (t Trunk) at(h, f, o float64) V {
	x, y := h, f
	if t.curl != 0 && h > curlFrom {
		r := (curlTo - curlFrom) / t.curl
		a := math.Min(h, curlTo) - curlFrom
		a /= r
		x = curlFrom + (r-f)*math.Sin(a) + math.Max(0, h-curlTo)*math.Cos(a)
		y = r - (r-f)*math.Cos(a) + math.Max(0, h-curlTo)*math.Sin(a)
	}
	return t.c.add(t.bu.mul(x)).add(t.bf.mul(y)).add(side.mul(o * t.z))
}

// straight undoes the curl: it returns height and depth of a point given in the pelvis axes.
func straight(x, y, curl float64) (h, f float64) {
	if curl == 0 || x <= curlFrom {
		return x, y
	}
	r := (curlTo - curlFrom) / curl
	dx, dy := x-curlFrom, y-r
	if curl > 0 {
		dy = -dy
	}
	a := math.Atan2(dx, dy) // angle along the arc
	full := math.Abs(curl)
	if a >= full {
		c, s := math.Cos(curl), math.Sin(curl)
		// Upper straight part, rotated as a whole.
		px, py := x-curlFrom-r*s, y-r+r*c
		return curlTo + px*c + py*s, -px*s + py*c
	}
	f = math.Hypot(dx, dy)
	if curl > 0 {
		return curlFrom + a*r, r - f
	}
	return curlFrom - a*r, r + f
}

// on is a point on the surface: 0 deg = front middle, 90 = side, 180 = spine.
func (t Trunk) on(h, deg, lift float64) V {
	rf, ro, fc := trunkAt(h)
	a := deg * math.Pi / 180
	return t.at(h, fc+(rf+lift)*math.Cos(a), (ro+lift)*math.Sin(a))
}

func body(s *Scene, p Pose) {
	s.pose = &p
	t := p.spine()
	s.push(&Prim{kind: kLoft, c: t.c, u: t.bu, f: t.bf, s: side, r1: t.curl, group: gSkin})
	head(s, p, t)
	for i, z := range []float64{1, -1} {
		t.z = z
		s.now = tag{side: i + 1}
		a := seg(p.shoulder[i], p.elbow[i], p.flexU[i], z)
		front(s, t, p, a)
		back(s, t, p, i, a)
		arm(s, t, p, i, a, z)
		leg(s, p, i, z)
	}
	s.now = tag{zone: seatZone(p)}
	shorts(s, p, t)
	s.now = tag{}
}

func head(s *Scene, p Pose, t Trunk) {
	hc := p.neck.add(p.headU.mul(17)).add(p.headF.mul(4.2))
	at := func(u, f, o float64) V { return hc.add(p.headU.mul(u)).add(p.headF.mul(f)).add(side.mul(o)) }
	el := func(u, f, o, ru, rf, ro, k float64) { s.ell(at(u, f, o), p.headU, p.headF, ru, rf, ro, k, gSkin) }
	s.cone(t.at(46, -1.5, 0), at(-6, -1.8, 0), 6.0, 5.6, 4, gSkin)
	el(2, -1, 0, 9.6, 9.8, 7.5, 3)
	el(-3.2, 2.6, 0, 7.6, 6.6, 5.9, 4)
	el(-8.4, 5.4, 0, 2.6, 2.8, 3.2, 3)
	s.cone(at(-6.6, 0, 5.4), at(-9, 4.6, 2), 1.6, 1.6, 3, gSkin)
	s.cone(at(-6.6, 0, -5.4), at(-9, 4.6, -2), 1.6, 1.6, 3, gSkin)
	el(-1.5, 5.2, 0, 7.6, 4.6, 5.4, 5)
	for _, z := range []float64{1, -1} {
		el(-.6, -.8, 7.3*z, 3.1, 1.9, .9, .4)
		t.z = z
		// Sternocleidomastoid: from behind the ear to the top of the breastbone.
		s.tubes(1.0, []float64{1.2, 1.5, 1.3, .7}, at(-4.5, -1.6, 6.0*z), at(-9.5, .4, 5.0*z), mix(at(-9.5, 1, 4.4*z), t.at(47, 5.4, 1.4), .6), t.at(46.5, 5.6, 1.3))
	}
}

// front: chest, abdomen, side of the ribs and collarbone of one side.
func front(s *Scene, t Trunk, p Pose, a Seg) {
	sh := a.a
	in := func(d float64) V { return a.at(d, 2.2, .6) }
	// Pectoral: a fan from the breastbone and collarbone to the upper arm.
	// The collarbone part ends on a line from the top of the breastbone to the armpit.
	seam := in(.23).sub(t.on(36.5, 7, .5)).norm()
	s.now.zone = above(t.on(36.5, 7, .5), ortho(t.u, seam), mPecUp, mPecLow, s.now.side)
	s.muscle(.9, sheet([][]V{
		{t.on(44, 10, .3), t.on(43.6, 34, .9), mix(t.on(43, 58, 1.4), sh, .35), in(.16)},
		{t.on(39, 7, .5), t.on(39, 28, 1.3), mix(t.on(39, 52, 1.9), in(.2), .25), in(.21)},
		{t.on(33.5, 7, .5), t.on(33.5, 28, 1.3), mix(t.on(35, 51, 1.7), in(.24), .2), in(.26)},
		{t.on(29, 9, .1), t.on(28.6, 27, .3), mix(t.on(31, 48, .8), in(.28), .12), in(.30)},
	}, [][]float64{
		{.5, .9, 1.3, 1.0},
		{.9, 2.0, 2.4, 1.4},
		{1.0, 2.5, 2.7, 1.4},
		{.7, 1.6, 1.7, .9},
	}))
	s.now.zone, s.now.m = nil, mNone
	s.tubes(.8, []float64{1.0, .8, 1.0}, t.at(47, 5.4, 1.8), mix(t.at(47.8, 5.0, 2), sh.add(t.u.mul(3.6)), .5).add(t.f.mul(.8)), sh.add(t.u.mul(3.4)).add(side.mul(-2.5*t.z)))

	// Rectus abdominis: three blocks and a long lower part.
	block := func(h, half, deg, wide float64) {
		c := t.on(h, deg, -.2)
		up := t.on(h+2, deg, 0).sub(t.on(h-2, deg, 0)).norm()
		n := ortho(t.at(h, 1, 0).sub(t.at(h, 0, 0)).mul(math.Cos(deg*math.Pi/180*.7)).add(side.mul(t.z*math.Sin(deg*math.Pi/180*.7))), up)
		s.push(&Prim{kind: kBox, c: c, u: up, f: n, s: up.cross(n), r: V{half, 1.25, wide}, r1: 1.2, k: .7, group: gSkin})
	}
	s.now.m = mAbs
	block(25.6, 2.9, 14, 3.0)
	block(19.6, 2.8, 14, 3.1)
	block(13.8, 2.7, 13.5, 3.0)
	s.tubes(.9, []float64{1.9, 2.0, 1.2, .8}, t.on(9.6, 13, -.9), t.on(6, 12, -1.2), t.on(1, 10, -1.6), t.on(-4, 7, -2))

	s.now.m = mOblique
	// External oblique, with the fingers of serratus above it.
	s.muscle(1.1, sheet([][]V{
		{t.on(22, 40, -.3), t.on(23.5, 62, .1), t.on(23, 88, .2), t.on(22, 108, 0)},
		{t.on(14, 37, -.1), t.on(14, 60, .5), t.on(14, 86, .9), t.on(14, 110, .4)},
		{t.on(8, 38, -.2), t.on(8, 60, .6), t.on(8, 86, 1.1), t.on(8, 110, .6)},
		{t.on(3, 34, -.4), t.on(5, 60, 0), t.on(6, 86, .4), t.on(6, 108, 0)},
	}, [][]float64{{.5, .8, .8, .5}, {.7, 1.3, 1.4, .8}, {.7, 1.4, 1.6, .9}, {.4, .8, .9, .5}}))
	for i := 0; i < 4; i++ {
		h := 32.5 - 3.6*float64(i)
		s.tubes(.6, []float64{1.2, 1.5, .7}, t.on(h+1.6, 88, .2), t.on(h, 70, .3), t.on(h-2.4, 54-2*float64(i), -.1))
	}
}

// back: trapezius, shoulder blade muscles, lat and spinal erectors of one side.
func back(s *Scene, t Trunk, p Pose, i int, a Seg) {
	sh := a.a
	// The shoulder blade glides with the shoulder and turns out when the arm goes up.
	rest := t.at(44.5, 1.5, 18.6)
	move := sh.sub(rest).mul(.7)
	raise := math.Max(0, a.u.dot(t.u)+.2) / 1.2
	acromion := sh.add(t.u.mul(3.6)).add(t.f.mul(-2)).add(side.mul(-1.5 * t.z))
	spineEnd := t.on(39, 158-4*raise, .6).add(move)               // inner end of the blade's ridge
	tip := t.on(28+1.5*raise, 146-22*raise, .8).add(move.mul(.6)) // lower corner of the blade
	backOf := func(d, o float64) V {                              // rear side of the upper arm bone
		return a.at(d, 0, o).sub(ortho(t.f, a.u).mul(2.2))
	}
	in := func(d float64) V { return a.at(d, 1.0, -2.0) }

	s.now.m = mErector
	// Spinal erectors: two columns beside the spine.
	s.tubes(1.2, []float64{.8, 2.2, 2.3, 1.4}, t.on(-1, 171, -2), t.on(9, 166, -.4), t.on(18, 166, -.4), t.on(30, 168, -.8))

	s.now.m = mLat
	// Latissimus: from the lower spine, wrapping the ribs, up to the arm.
	s.muscle(.8, sheet([][]V{
		{t.on(29, 176, .1), t.on(29.5, 158, .6), mix(tip, t.on(32, 125, 1.5), .5), mix(t.on(36, 104, 2.4), in(.12), .55), in(.16)},
		{t.on(22, 176, .1), t.on(24, 152, .8), t.on(27, 124, 2.0), mix(t.on(32, 98, 2.6), in(.16), .40), in(.19)},
		{t.on(14, 175, .1), t.on(19, 149, .6), t.on(24.5, 122, 1.6), mix(t.on(30, 94, 2.0), in(.2), .29), in(.23)},
		{t.on(7, 174, -.2), t.on(14, 148, .1), t.on(21, 121, .7), mix(t.on(28, 95, .9), in(.24), .2), in(.27)},
	}, [][]float64{{.4, .9, 1.5, 1.9, 1.2}, {.4, 1.2, 2.0, 2.2, 1.3}, {.4, 1.1, 1.9, 1.9, 1.2}, {.3, .6, 1.0, 1.1, .8}}))

	s.now.m = mBlade
	// Teres major and infraspinatus fill the blade between lat and rear deltoid.
	s.tubes(.6, []float64{1.3, 1.9, 1.7, 1.0}, tip, mix(tip, backOf(.12, -1), .4).sub(t.f.mul(.7)), mix(tip, backOf(.12, -1), .72).sub(t.f.mul(.3)), backOf(.17, -1.5).add(t.f.mul(1.5)))
	s.muscle(.6, sheet([][]V{
		{spineEnd.sub(t.u.mul(1)), mix(spineEnd, acromion, .5).sub(t.u.mul(1.5)).sub(t.f.mul(.6)), backOf(-.04, .5)},
		{mix(spineEnd, tip, .5), mix(mix(spineEnd, tip, .5), backOf(.02, 0), .5).sub(t.f.mul(.8)), backOf(.0, .3)},
		{mix(spineEnd, tip, .9), mix(mix(spineEnd, tip, .9), backOf(.06, 0), .5).sub(t.f.mul(.5)), backOf(.05, 0)},
	}, [][]float64{{.9, 1.8, 1.1}, {1.3, 2.7, 1.4}, {1.0, 2.0, 1.0}}))

	// Trapezius: a kite from the skull to the middle of the back, reaching to the shoulder.
	skull := p.neck.add(p.headU.mul(11.5)).add(p.headF.mul(-3.6))
	neck := t.at(53, -6.0, 0).add(p.headU.sub(t.u).mul(3))
	s.now.zone = above(t.on(46.5, 178, 1), t.u, mTrapUp, mTrapMid, s.now.side)
	s.muscle(.9, sheet([][]V{
		{skull.add(side.mul(.8 * t.z)), skull.add(side.mul(2.4 * t.z)), skull.add(side.mul(4.0 * t.z)).add(p.headF.mul(1.2))},
		{neck.add(side.mul(.6 * t.z)), neck.add(side.mul(4.2 * t.z)).add(t.f.mul(1.8)), neck.add(side.mul(6.6 * t.z)).add(t.f.mul(5.5)).sub(t.u.mul(1))},
		{t.on(47, 178, 1.0), mix(t.on(46, 150, 1.4), acromion, .42).add(t.u.mul(1.0)), acromion.add(t.f.mul(2.5))},
		{t.on(41, 178, .7), mix(t.on(41, 160, 1.6), acromion, .45).sub(t.f.mul(.8)), acromion.sub(t.f.mul(1.6)).sub(t.u.mul(.8))},
		{t.on(33, 178, .4), t.on(35, 168, 1.0), spineEnd.sub(t.u.mul(1.0))},
		{t.on(20, 178.5, 0), t.on(21, 177, .1), t.on(23, 174, .1)},
	}, [][]float64{{.3, .4, .3}, {.9, 1.7, 1.2}, {1.0, 2.0, 1.3}, {.8, 1.7, 1.1}, {.6, 1.1, .8}, {.3, .4, .3}}))
}

func arm(s *Scene, t Trunk, p Pose, i int, a Seg, z float64) {
	s.now = tag{side: i + 1}
	e, w := p.elbow[i], p.wrist[i]
	x := p.flex[i]
	sh := a.a
	s.cone(a.at(0, 0, 0), a.at(1, 0, 0), 3.6, 2.6, 1.5, gSkin)

	// Deltoid: three heads from collarbone, shoulder tip and blade to one point on the outside.
	end := a.at(.52, .3, 2.6)
	top := sh.add(t.u.mul(3.2)).add(side.mul(-.8 * z))
	head := func(from V, bulge V, r float64) {
		s.tubes(.7, []float64{1.5, r, r * .8, .8}, from, bulge, mix(bulge, end, .5).add(a.o.mul(.5)), end)
	}
	fw := ortho(t.f, a.u)
	lat := a.u.cross(fw).mul(z)
	// Between "outer side of the bone" and "outer side of the body": the shoulder cap follows both.
	cap := ortho(a.o.add(lat.mul(.6)).add(side.mul(.8*z)).add(t.u.mul(.5)), a.u)
	s.now.m = mDeltF
	head(top.add(t.f.mul(3.0)).sub(side.mul(1.8*z)), a.at(.13, 0, 0).add(fw.mul(2.9)).add(cap.mul(1.8)), 3.1)
	s.now.m = mDeltS
	head(top.add(side.mul(.6*z)), a.at(.12, 0, 0).add(cap.mul(3.6)), 3.4)
	s.now.m = mDeltR
	head(top.sub(t.f.mul(3.4)).sub(side.mul(1.8*z)), a.at(.13, 0, 0).sub(fw.mul(2.7)).add(cap.mul(1.9)), 3.1)

	f := seg(e, w, p.flexF[i], z)
	crook := ortho(a.f.sub(a.u), f.u) // inner side of the elbow

	s.now.m = mBiceps
	// Biceps: two heads side by side, shorter and thicker when the elbow bends.
	bulge := 2.55 + .75*x
	for _, q := range []struct{ o, k float64 }{{1.15, .8}, {-1.25, .5}} {
		s.tubes(q.k, []float64{1.2, bulge * .86, bulge, bulge * .72, .8},
			a.at(.10, 1.8, q.o*.6), a.at(.34, 2.5, q.o), a.at(.56-.04*x, 2.9+.6*x, q.o), a.at(.80-.06*x, 2.4+.3*x, q.o*.8), a.at(1, 1.8, 0).add(f.u.mul(1.5)))
	}
	s.tubes(.8, []float64{1.0, 1.9, 1.8, 1.0}, a.at(.48, .4, 2.3), a.at(.68, .7, 2.4), a.at(.86, .9, 2.1), a.at(1.0, .8, 1.0))
	s.now.m = mTriceps
	// Triceps: long and lateral heads make a horseshoe above the flat tendon.
	tr := 1 + .12*(1-x)
	s.tubes(.7, []float64{1.3, 2.7 * tr, 2.8 * tr, 1.4}, a.at(.06, -2.0, -1.8), a.at(.32, -2.7, -1.8), a.at(.55, -2.8, -1.5), a.at(.80, -2.2, -.7))
	s.tubes(.7, []float64{1.2, 2.5 * tr, 2.2 * tr, 1.0}, a.at(.18, -1.6, 2.0), a.at(.38, -2.4, 2.0), a.at(.56, -2.4, 1.8), a.at(.76, -2.0, 1.0))
	s.now.m = mNone
	s.cone(a.at(.55, -2.2, 0), a.at(.98, -1.3, 0), 1.7, 1.5, .9, gSkin)

	// Forearm: the muscles start at the elbow and turn with the hand.
	s.cone(f.at(0, 0, 0), f.at(1, 0, 0), 2.6, 2.2, 1.5, gSkin)
	s.ell(e.sub(crook.mul(1.3)), f.u, crook, 2.4, 1.7, 1.9, 1.2, gSkin)
	s.now.m = mForearm
	out := ortho(a.o, f.u)
	s.tubes(.8, []float64{1.0, 2.1, 1.9, 1.0, .7}, a.at(.74, .4, 2.2), e.add(out.mul(2.4)).add(crook.mul(1.0)).add(f.u.mul(1.5)),
		f.at(.28, 0, 0).add(out.mul(1.3)).add(crook.mul(1.0)).add(f.o.mul(1.1)), f.at(.6, .2, 2.0), f.at(.95, .2, 1.9))
	s.tubes(.8, []float64{1.1, 2.5, 2.3, 1.3, .9}, a.at(.97, 0, -2.2), f.at(.16, 0, 0).sub(out.mul(2.0)).add(crook.mul(.9)),
		f.at(.36, .9, 0).sub(out.mul(1.2)), f.at(.66, 1.0, -.7), f.at(.96, .8, -.5))
	s.tubes(.7, []float64{1.0, 2.2, 2.1, 1.3, .9}, a.at(.95, -.4, 2.2), f.at(.16, -.9, 0).add(out.mul(1.7)).sub(crook.mul(.7)),
		f.at(.36, -1.3, 0).add(out.mul(.8)).sub(crook.mul(.3)), f.at(.66, -1.1, .4), f.at(.96, -.8, .2))
	s.tubes(.8, []float64{1.0, 1.7, 1.4, .9}, e.sub(crook.mul(1.6)).add(f.u.mul(1.5)), f.at(.26, -.8, 0).sub(out.mul(1.6)).sub(crook.mul(.9)), f.at(.55, -.9, -1.3), f.at(.92, -.4, -1.7))
	s.now.m = mNone
	s.ell(f.at(.98, 0, 0), f.u, f.f, 3, 1.8, 2.7, 1.5, gSkin)
	if p.flat[i] != (V{}) {
		openHand(s, w, p.flat[i], p.palm[i], z)
	} else {
		if h := p.handU[i]; h != (V{}) { // bent wrist
			f = seg(w.sub(h.mul(foreArm)), w, p.flexF[i], z)
		}
		hand(s, f, p.bar[i])
	}
}

// openHand is flat: fingers is where they point, palm where the palm faces.
func openHand(s *Scene, w, fingers, palm V, z float64) {
	fingers = fingers.norm()
	palm = ortho(palm, fingers)
	thumb := fingers.cross(palm).mul(z)
	at := func(l, o, up float64) V { return w.add(fingers.mul(l)).add(thumb.mul(o)).add(palm.mul(up)) }
	s.ell(at(5.2, 0, .9), fingers, palm, 5.6, 1.7, 4.3, 1.6, gSkin)
	for j, o := range []float64{-3.4, -1.2, 1.1, 3.3} {
		l := []float64{6.2, 7.8, 8.2, 7.4}[j]
		s.muscle(.35, []*Prim{{kind: kCone, c: at(8.6, o, 1.1), b: at(8.6+l, o*1.15, 1.6), r1: 1.15, r2: .85}})
	}
	s.muscle(.8, []*Prim{{kind: kCone, c: at(2.6, 2.6, 1), b: at(7.4, 6.6, 1.6), r1: 1.7, r2: 1.05}})
}

// hand is closed around a bar that lies along f.o.
func hand(s *Scene, f Seg, bar V) {
	palm := f.at(1, -.7, 0).add(f.u.mul(5.4))
	s.ell(palm, f.u, f.f, 5.4, 2.1, 4.4, 1.6, gSkin)
	s.ell(f.at(1, 1.3, 2.6).add(f.u.mul(3.4)), f.u, f.f, 3.6, 1.9, 1.9, 1.0, gSkin)
	ring := func(deg, r, o float64) V {
		q := deg * math.Pi / 180
		return bar.add(f.u.mul(r * math.Cos(q))).add(f.f.mul(r * math.Sin(q))).add(f.o.mul(o))
	}
	for j, o := range []float64{-3.5, -1.2, 1.1, 3.4} {
		r := []float64{.92, 1.0, 1.05, 1.0}[j]
		pts := []V{ring(-62, 3.4, o), ring(8, 3.3*r, o), ring(78, 3.0*r, o*.97), ring(142, 2.7*r, o*.94)}
		var parts []*Prim
		for n := 0; n < 3; n++ {
			q := 1.18 - .06*float64(n)
			parts = append(parts, &Prim{kind: kCone, c: pts[n], b: pts[n+1], r1: q, r2: q - .06})
		}
		s.muscle(.35, parts)
	}
	s.muscle(.6, []*Prim{
		{kind: kCone, c: f.at(1, 1.6, 3.6).add(f.u.mul(3.2)), b: ring(168, 3.1, 4.4), r1: 1.5, r2: 1.3},
		{kind: kCone, c: ring(168, 3.1, 4.4), b: ring(105, 3.9, 2.6), r1: 1.3, r2: 1.1},
	})
}

func thighFront(p Pose, i int) V {
	if p.kneeF[i] == (V{}) {
		return V{.35, 1, 0}
	}
	return p.kneeF[i]
}

func shinFront(p Pose, i int) V {
	if p.kneeF[i] == (V{}) {
		return V{1, .1, 0}
	}
	return p.kneeF[i]
}

func leg(s *Scene, p Pose, i int, z float64) {
	s.now = tag{side: i + 1}
	h, k, a := p.hip[i], p.knee[i], p.ankle[i]
	t := seg(h, k, thighFront(p, i), z)
	c := seg(k, a, shinFront(p, i), z)
	s.cone(t.at(0, 0, 0), t.at(1, 0, 0), 6.6, 4.2, 3, gSkin)
	s.now.m = mQuads
	// Quadriceps: rectus in the middle, the outer sweep and the teardrop above the knee.
	s.tubes(.9, []float64{2.4, 3.9, 3.4, 1.5}, t.at(.02, 3.4, 1.4), t.at(.36, 4.5, .9), t.at(.68, 3.9, .4), t.at(.93, 3.4, 0))
	s.tubes(.8, []float64{2.6, 4.0, 3.5, 1.4}, t.at(.08, .8, 4.6), t.at(.42, 1.8, 4.6), t.at(.74, 2.0, 3.6), t.at(.94, 2.5, 2.2))
	s.tubes(.8, []float64{1.6, 3.0, 3.2, 1.3}, t.at(.36, 1.8, -3.0), t.at(.64, 2.0, -3.6), t.at(.84, 2.0, -3.4), t.at(.98, 2.3, -2.0))
	s.now.m = mAdductor
	s.tubes(1.2, []float64{3.4, 4.0, 2.8, 1.2}, t.at(-.02, -.5, -3.4), t.at(.25, -.6, -3.8), t.at(.52, -.9, -3.4), t.at(.86, -1.2, -3.2))
	s.now.m = mHam
	// Hamstrings end on both sides of the hollow of the knee.
	s.tubes(.8, []float64{2.8, 3.7, 3.0, 1.2, .8}, t.at(.04, -3.6, 1.2), t.at(.34, -4.0, 2.2), t.at(.62, -3.5, 2.6), t.at(.92, -2.2, 3.4), c.at(.07, -1.2, 3.5))
	s.tubes(.8, []float64{2.8, 3.6, 2.8, 1.1, .8}, t.at(.04, -3.6, -1.2), t.at(.36, -4.2, -1.6), t.at(.64, -3.5, -2.2), t.at(.92, -2.2, -3.2), c.at(.08, -1.0, -3.2))

	s.now.m = mNone
	// Knee: joint, kneecap and its tendon.
	kf := t.f.add(c.f).norm()
	s.ell(k, c.u, c.f, 4.6, 3.9, 4.6, 2.2, gSkin)
	s.ell(k.add(kf.mul(3.5)), ortho(t.u.add(c.u), kf), kf, 2.6, 1.5, 2.3, .9, gSkin)
	s.cone(k.add(kf.mul(3.2)).add(c.u.mul(2)), c.at(.16, 3.0, 0), 1.2, 1.1, 1.0, gSkin)

	s.cone(c.at(0, 0, 0), c.at(1, 0, 0), 3.7, 2.7, 2, gSkin)
	s.cone(c.at(.12, 2.0, -.6), c.at(.9, 1.2, -.6), 1.8, 1.5, 1.4, gSkin)
	s.now.m = mSoleus
	// Calf: two heads over the wide soleus, joined by the Achilles tendon.
	s.tubes(.9, []float64{1.3, 2.1, 1.8, 1.0}, c.at(.24, -1.4, 2.6), c.at(.45, -1.6, 2.4), c.at(.62, -1.7, 1.7), c.at(.84, -2.0, .5))
	s.tubes(.9, []float64{1.3, 2.1, 1.8, 1.0}, c.at(.24, -1.4, -2.6), c.at(.47, -1.6, -2.3), c.at(.64, -1.7, -1.6), c.at(.84, -2.0, -.5))
	s.now.m = mCalf
	s.tubes(.6, []float64{1.5, 3.2, 3.0, .9}, c.at(-.04, -2.4, 1.8), c.at(.16, -3.2, 2.0), c.at(.32, -3.2, 1.9), c.at(.50, -2.4, 1.0))
	s.tubes(.6, []float64{1.5, 3.4, 3.3, .9}, c.at(-.04, -2.4, -1.8), c.at(.17, -3.3, -2.1), c.at(.35, -3.3, -2.0), c.at(.55, -2.4, -1.0))
	s.now.m = mNone
	s.cone(c.at(.52, -2.4, 0), c.at(1.02, -2.6, 0), 1.7, 1.1, 1.4, gSkin)
	s.now.m = mShin
	s.tubes(.9, []float64{1.2, 2.1, 1.7, .8}, c.at(.07, 1.6, 2.2), c.at(.27, 1.8, 2.0), c.at(.55, 1.5, 1.2), c.at(.92, 1.6, -.4))
	s.tubes(.9, []float64{1.1, 1.6, 1.3, .8}, c.at(.08, 0, 3.4), c.at(.34, -.1, 3.2), c.at(.62, -.3, 2.6), c.at(.94, -.9, 2.2))
	s.now.m = mNone
	s.ell(c.at(.98, 0, 1.9), c.u, c.f, 1.7, 1.6, 1.5, 1, gSkin)
	s.ell(c.at(.95, 0, -1.9), c.u, c.f, 1.7, 1.6, 1.5, 1, gSkin)
	shoe(s, a, k.sub(a).norm().add(shinFront(p, i).mul(.6)), p.toes[i], z)
}

// shoe is built around the ankle, 8.5 cm above the sole, and turned with the foot.
func shoe(s *Scene, a, top, toes V, z float64) {
	fd := V{math.Cos(.12), 0, math.Sin(.12) * z}
	fu := V{0, 1, 0}
	if toes != (V{}) {
		fd = toes.norm()
		fu = ortho(top, fd)
	}
	fs := fd.cross(fu).mul(z)
	g := func(x, y, o float64) V {
		return a.add(fd.mul(x)).add(fu.mul(y - 8.5)).add(fs.mul(o))
	}
	for _, q := range []*Prim{
		s.cone(g(-3.2, 4.4, 0), g(4, 4.6, 0), 4.0, 4.3, 2, gShoe),
		s.cone(g(4, 4.6, 0), g(15.5, 3.2, .4), 4.3, 3.2, 3, gShoe),
		s.cone(g(-1, 8.2, 0), g(3, 6.5, 0), 4.2, 4.0, 2, gShoe),
	} {
		q.cuts = [][2]V{{g(0, .6, 0), fu.mul(-1)}, {g(0, 9.6, 0), fu.sub(fd.mul(.25)).norm()}}
	}
	sole := s.push(&Prim{kind: kEll, c: g(5.6, 0, .3), u: fu, f: fd, s: fs, r: V{8, 14.2, 5.2}, group: gShoe})
	sole.cuts = [][2]V{{g(0, 2, 0), fu}, {g(0, -.7, 0), fu.mul(-1)}}
}

func shorts(s *Scene, p Pose, t Trunk) {
	t.u, t.f = t.bu, t.bf
	c := s.push(&Prim{kind: kLoft, c: t.c, u: t.bu, f: t.bf, s: side, r1: t.curl, grow: 2.7, group: gCloth})
	c.cuts = [][2]V{{t.at(6.5, 0, 0), t.u.sub(t.f.mul(.03)).norm()}}
	for i, z := range []float64{1, -1} {
		t.z = z
		g := seg(p.hip[i], p.knee[i], thighFront(p, i), z)
		q := s.ell(mix(t.on(-3, 152, -3.5), g.at(.05, -5, 0), .4), t.u, t.f, 9.5, 7.2, 7.6, 3, gCloth) // seat
		q.cuts = c.cuts
		q = s.cone(g.at(-.08, -.2, .4), g.at(.6, 0, .3), 9.8, 9.3, 4, gCloth)
		q.cuts = [][2]V{{g.at(.40, 0, 0), g.u.add(g.f.mul(.10)).norm()}}
	}
}
