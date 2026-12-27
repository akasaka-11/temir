package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Shape is a piece of equipment as Blender needs it.
type Shape struct {
	Kind       string
	Group      string
	C, U, F, B V
	R          V
	R1, R2     float64
	Cuts       [][2]V
}

// Frame is one posed figure with its equipment.
type Frame struct {
	X                                    float64
	Pelvis, Up, Front, ChestU, ChestF    V
	Curl                                 float64
	Neck, HeadU, HeadF                   V
	Hip, Knee, Ankle, KneeF, ShinF, Toes [2]V
	Shoulder, Elbow, Wrist, Bar          [2]V
	FlexU, FlexF, Flat, Palm, HandU      [2]V
	Flex                                 [2]float64
	SpineTop                             [2]V
	Shapes                               []Shape
}

type Movement struct {
	Az, El      float64
	Loop        bool
	Side, Thumb int
	Frames      []Frame // 1..5 of the animation
}

var (
	kindNames  = map[int]string{kEll: "ellipsoid", kCone: "cone", kBox: "box", kCyl: "cylinder"}
	groupNames = map[int]string{gPad: "pad", gMetal: "metal", gPlate: "plate"}
)

func frameOf(s *Scene, x float64) Frame {
	p := *s.pose
	t := p.spine()
	f := Frame{X: x, Pelvis: p.pelvis, Up: p.up, Front: p.front, ChestU: p.chestU, ChestF: p.chestF, Curl: p.curl,
		Neck: p.neck, HeadU: p.headU, HeadF: p.headF, Hip: p.hip, Knee: p.knee, Ankle: p.ankle, Toes: p.toes,
		Shoulder: p.shoulder, Elbow: p.elbow, Wrist: p.wrist, Bar: p.bar, FlexU: p.flexU, FlexF: p.flexF,
		Flat: p.flat, Palm: p.palm, HandU: p.handU, Flex: p.flex}
	for i, z := range []float64{1, -1} {
		f.KneeF[i], f.ShinF[i] = thighFront(p, i), shinFront(p, i)
		f.SpineTop[i] = t.at(44.5, 1.5, 0).add(V{0, 0, 18.6 * z})
	}
	for g, ps := range s.groups {
		if groupNames[g] == "" {
			continue
		}
		for _, q := range ps {
			if kindNames[q.kind] == "" {
				panic("unknown shape of the equipment")
			}
			f.Shapes = append(f.Shapes, Shape{kindNames[q.kind], groupNames[g], q.c, q.u, q.f, q.b, q.r, q.r1, q.r2, q.cuts})
		}
	}
	return f
}

// poses writes every exercise as numbers for the Blender figure (out/poses.json).
func poses() {
	all := map[string]Movement{}
	for name, e := range exercises {
		if strings.HasPrefix(name, "body_") {
			continue
		}
		m := Movement{Az: e.az, El: e.el, Loop: e.loop, Side: work[name].side, Thumb: 5}
		if e.loop {
			m.Thumb = 1
		}
		if v := thumbFrame[name]; v > 0 {
			m.Thumb = v
		}
		last := 4.0
		if e.loop {
			last = 5
		}
		for i := 0; i < 5; i++ {
			current = fmt.Sprintf("%s-%d", name, i+1)
			x := float64(i) / last
			m.Frames = append(m.Frames, frameOf(e.scene(x), x))
		}
		all[name] = m
	}
	data, err := json.Marshal(all)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile("out/poses.json", data, 0o644); err != nil {
		panic(err)
	}
	fmt.Println("poses:", len(all), "exercises")
}
