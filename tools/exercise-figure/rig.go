package main

import (
	"fmt"
	"math"
	"os"
)

// Bone lengths in cm.
const (
	upperArm = 30.0
	foreArm  = 25.5
	thigh    = 41.5
	shank    = 40.5
	ankleUp  = 8.5 // ankle above the sole
)

// rot is a unit vector in the side plane; 0 points forward, 90 up.
func rot(deg float64) V { r := deg * math.Pi / 180; return V{math.Cos(r), math.Sin(r), 0} }

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// bend finds the middle joint between a and b for the given bone lengths; it bends towards pole.
func bend(a, b V, la, lb float64, pole V) V {
	d := b.sub(a)
	l := math.Min(d.len(), (la+lb)*.999)
	u := d.norm()
	x := (la*la - lb*lb + l*l) / (2 * l)
	return a.add(u.mul(x)).add(ortho(pole, u).mul(math.Sqrt(math.Max(0, la*la-x*x))))
}

// trunk places the pelvis, spine, head and shoulders. lean is the forward tilt in degrees:
// 0 = upright, 90 = face down, -90 = on the back.
func trunk(pelvis V, lean float64) Pose { return curled(pelvis, lean, 0) }

// curled also rounds the spine forward by curl degrees; the chest then leans by lean+curl.
func curled(pelvis V, lean, curl float64) Pose {
	p := Pose{pelvis: pelvis, up: rot(90 - lean), front: rot(-lean), curl: curl}
	top := lean + curl
	p.chestU, p.chestF = rot(90-top), rot(-top)
	p.headU, p.headF = rot(90-top*.5), rot(-top*.5)
	if math.Abs(top) > 60 {
		p.headU, p.headF = rot(90-top*.9), rot(-top*.9)
	}
	t := p.spine()
	p.neck = t.at(50, 0, 0)
	for i, z := range []float64{1, -1} {
		p.hip[i] = pelvis.add(V{0, 0, 9.5 * z})
		p.shoulder[i] = t.at(44.5, 1.5, 0).add(V{0, 0, 18.6 * z})
	}
	return p
}

// spine is the trunk's own coordinate system, following the curl.
func (p *Pose) spine() Trunk {
	return Trunk{c: p.pelvis, bu: p.up, bf: p.front, u: p.chestU, f: p.chestF, z: 1, curl: p.curl * math.Pi / 180}
}

// lookAt tilts the head: deg is its lean, like the trunk's.
func (p *Pose) lookAt(deg float64) { p.headU, p.headF = rot(90-deg), rot(-deg) }

// shift moves the trunk and the joints placed so far.
func (p *Pose) shift(d V) {
	p.pelvis, p.neck = p.pelvis.add(d), p.neck.add(d)
	for i := range p.hip {
		p.hip[i], p.shoulder[i] = p.hip[i].add(d), p.shoulder[i].add(d)
	}
}

// foot puts one ankle and bends the knee towards pole.
func (p *Pose) foot(i int, ankle, pole V) {
	if d := ankle.sub(p.hip[i]).len(); d > thigh+shank+.5 {
		warn("leg", d-thigh-shank)
	}
	p.ankle[i] = ankle
	p.knee[i] = bend(p.hip[i], ankle, thigh, shank, pole)
	p.kneeF[i] = ortho(pole, ankle.sub(p.hip[i]).norm())
}

// legDeg places a leg by the directions of thigh and shin in the side plane.
func (p *Pose) legDeg(i int, thighDeg, shinDeg float64, kneeF V) {
	p.knee[i] = p.hip[i].add(rot(thighDeg).mul(thigh))
	p.ankle[i] = p.knee[i].add(rot(shinDeg).mul(shank))
	p.kneeF[i] = kneeF
}

// feet puts both ankles at (x, y) and lets the knees bend towards pole and slightly out.
func (p *Pose) feet(x, y, width, kneesOut float64, pole V) {
	for i, z := range []float64{1, -1} {
		p.foot(i, V{x, y, width * z}, pole.add(V{0, 0, kneesOut * z}))
	}
}

// onBall stands on the ball of the foot, with the heel raised by deg.
func (p *Pose) onBall(i int, ball V, deg float64, pole V) {
	p.toes[i] = rot(-deg)
	p.foot(i, ball.sub(rot(-deg).mul(11)).add(rot(90-deg).mul(ankleUp)), pole)
}

// grip closes both hands on a bar at height and depth c, width apart; the elbows follow.
// palm is where the palms face, elbowPole where the elbows point (z = outwards).
func (p *Pose) grip(c V, width float64, palm, elbowPole V) {
	for i, z := range []float64{1, -1} {
		p.hold(i, V{c[0], c[1], width * z}, palm, V{elbowPole[0], elbowPole[1], elbowPole[2] * z})
	}
}

// hold closes one hand on a handle at bar; the wrist and the elbow follow.
func (p *Pose) hold(i int, bar, palm, pole V) {
	if d := bar.sub(p.shoulder[i]).len(); d > upperArm+foreArm+8.6 {
		warn("arm", d-upperArm-foreArm-8.6)
	}
	w := bar
	for n := 0; n < 12; n++ {
		p.elbow[i] = bend(p.shoulder[i], w, upperArm, foreArm, pole)
		f := w.sub(p.elbow[i]).norm()
		w = bar.sub(f.mul(8)).sub(ortho(palm, f).mul(2.5))
	}
	p.wrist[i], p.bar[i] = w, bar
	p.flat[i] = V{}
	f := w.sub(p.elbow[i]).norm()
	p.setArm(i, ortho(palm, f), pole)
}

// stack holds a dumbbell with the forearm kept upright (fore = up or down), so that the dumbbell
// stays level and only the elbow travels. upper is the direction from the shoulder to the elbow.
func (p *Pose) stack(i int, upper, fore, palm V) {
	p.elbow[i] = p.shoulder[i].add(upper.norm().mul(upperArm))
	p.wrist[i] = p.elbow[i].add(fore.mul(foreArm))
	p.flat[i] = V{}
	palm = ortho(palm, fore)
	p.bar[i] = p.wrist[i].add(fore.mul(8)).add(palm.mul(2.5))
	p.setArm(i, palm, upper.sub(fore))
}

// press closes both hands on a barbell and puts the elbows under it, forearms as upright as possible.
func (p *Pose) press(bar V, width float64, palm V) {
	for i, z := range []float64{1, -1} {
		at := V{bar[0], bar[1], width * z}
		u := at.sub(p.shoulder[i]).norm()
		a := ortho(yUp.mul(-1).add(xFwd.mul(.2)), u)
		b := u.cross(a)
		best, pole := -2.0, a
		for deg := -90.0; deg <= 90; deg += 2 {
			r := deg * math.Pi / 180
			q := a.mul(math.Cos(r)).add(b.mul(math.Sin(r)))
			p.hold(i, at, palm, q)
			if v := p.wrist[i].sub(p.elbow[i]).norm()[1]; v > best {
				best, pole = v, q
			}
		}
		p.hold(i, at, palm, pole)
	}
}

// swing turns direction a into b along the shortest arc.
func swing(a, b V, t float64) V {
	a, b = a.norm(), b.norm()
	w := math.Acos(math.Max(-1, math.Min(1, a.dot(b))))
	return a.mul(math.Sin((1 - t) * w)).add(b.mul(math.Sin(t * w))).norm()
}

// place puts an open hand on a surface: at is under the palm, fingers is where they point.
func (p *Pose) place(i int, at, fingers, palm, pole V) {
	w := at.sub(fingers.mul(6)).sub(palm.mul(3.2))
	if d := w.sub(p.shoulder[i]).len(); d > upperArm+foreArm+.5 {
		warn("open hand", d-upperArm-foreArm)
	}
	p.elbow[i] = bend(p.shoulder[i], w, upperArm, foreArm, pole)
	p.wrist[i], p.bar[i], p.flat[i], p.palm[i] = w, at, fingers, palm
	f := w.sub(p.elbow[i]).norm()
	// With the wrist bent back, the inner side of the forearm looks away from the fingers.
	p.setArm(i, ortho(palm.add(fingers.mul(-.8*math.Abs(f.dot(palm)))), f), pole)
}

// armDeg places an arm by directions in the side plane; out moves the elbow outwards (cm).
func (p *Pose) armDeg(i int, upper, fore, out float64, palm V) {
	z := 1 - 2*float64(i)
	d := rot(upper).mul(upperArm)
	d[2] = out * z
	p.elbow[i] = p.shoulder[i].add(d.norm().mul(upperArm))
	p.wrist[i] = p.elbow[i].add(rot(fore).mul(foreArm))
	p.flat[i] = V{}
	p.bar[i] = p.wrist[i].add(rot(fore).mul(8)).add(ortho(palm, rot(fore)).mul(2.5))
	p.setArm(i, ortho(palm, rot(fore)), rot(upper-90))
}

// setArm finds which side of the upper arm is its front. pole points to the elbow's tip.
func (p *Pose) setArm(i int, palm, pole V) {
	u := p.elbow[i].sub(p.shoulder[i]).norm()
	f := p.wrist[i].sub(p.elbow[i]).norm()
	p.flexF[i] = palm
	// A nearly straight arm has no visible bend, so the pole decides there.
	p.flexU[i] = ortho(f.sub(u.mul(f.dot(u))).add(ortho(pole, u).mul(-.12)), u)
	// The biceps thickens with the bend of the elbow.
	p.flex[i] = math.Max(0, math.Min(1, (1-f.dot(u))/1.7))
}

// handAxis is the direction of a handle held in the closed hand.
func (p *Pose) handAxis(i int) V {
	return seg(p.elbow[i], p.wrist[i], p.flexF[i], 1-2*float64(i)).o
}

func warn(what string, cm float64) {
	fmt.Fprintf(os.Stderr, "%s: %s cannot reach, %.1f cm short\n", current, what, cm)
}

var current string // exercise and frame being drawn, for the warnings
