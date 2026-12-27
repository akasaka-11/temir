package main

import "math"

// Bone lengths in cm.
const (
	upperArm = 30.0
	foreArm  = 25.5
	thigh    = 41.5
	shank    = 40.5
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

// trunk places the pelvis, spine, head and shoulders. lean is the forward tilt in degrees.
func trunk(pelvis V, lean float64) Pose {
	up, front := rot(90-lean), rot(-lean)
	p := Pose{pelvis: pelvis, neck: pelvis.add(up.mul(50))}
	p.headU, p.headF = rot(90-lean*.5), rot(-lean*.5)
	for i, z := range []float64{1, -1} {
		p.hip[i] = pelvis.add(V{0, 0, 9.5 * z})
		p.shoulder[i] = pelvis.add(up.mul(44.5)).add(front.mul(1.5)).add(V{0, 0, 18.6 * z})
	}
	return p
}

// feet puts both ankles at (x, y) and lets the knees bend forward and slightly out.
func (p *Pose) feet(x, y, width, kneesOut float64, pole V) {
	for i, z := range []float64{1, -1} {
		p.ankle[i] = V{x, y, width * z}
		p.knee[i] = bend(p.hip[i], p.ankle[i], thigh, shank, pole.add(V{0, 0, kneesOut * z}))
	}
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
	w := bar
	for n := 0; n < 12; n++ {
		p.elbow[i] = bend(p.shoulder[i], w, upperArm, foreArm, pole)
		f := w.sub(p.elbow[i]).norm()
		w = bar.sub(f.mul(8)).sub(ortho(palm, f).mul(2.5))
	}
	p.wrist[i], p.bar[i] = w, bar
	f := w.sub(p.elbow[i]).norm()
	p.flexU[i] = ortho(f, p.elbow[i].sub(p.shoulder[i]).norm())
	p.flexF[i] = ortho(palm, f)
	// The biceps thickens with the bend of the elbow.
	p.flex = math.Max(0, math.Min(1, (1+f.dot(p.shoulder[i].sub(p.elbow[i]).norm()))/1.7))
}
