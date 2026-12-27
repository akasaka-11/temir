package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// Regions of the muscle map in the app. The names are used in the app's code and translations.
var regions = []struct {
	name    string
	muscles []Muscle
}{
	{"upperChest", []Muscle{mPecUp}},
	{"lowerChest", []Muscle{mPecLow}},
	{"frontDelts", []Muscle{mDeltF}},
	{"sideDelts", []Muscle{mDeltS}},
	{"rearDelts", []Muscle{mDeltR}},
	{"biceps", []Muscle{mBiceps}},
	{"triceps", []Muscle{mTriceps}},
	{"forearms", []Muscle{mForearm}},
	{"abs", []Muscle{mAbs}},
	{"obliques", []Muscle{mOblique}},
	{"upperTraps", []Muscle{mTrapUp}},
	{"midBack", []Muscle{mTrapMid, mBlade}},
	{"lats", []Muscle{mLat}},
	{"lowerBack", []Muscle{mErector}},
	{"glutes", []Muscle{mGlute, mHipSide}},
	{"quads", []Muscle{mQuads}},
	{"adductors", []Muscle{mAdductor}},
	{"hamstrings", []Muscle{mHam}},
	{"calves", []Muscle{mCalf, mSoleus}},
}

// muscleMap draws the figure from the front and from the back (out/map-<view>.png) and every
// region as a separate red layer (out/map-<view>-<region>.png), and lists the regions each
// exercise works (out/muscles.json).
func muscleMap() {
	const n, k = 1920, 2
	for view, az := range map[string]float64{"front": 0, "back": 180} {
		e := Exercise{scene: mapPose, az: az, el: 3}
		current = "map-" + view
		center, size := fit(e, func(int) float64 { return 0 })
		s := e.scene(0)
		b := render(s, n, e.az, e.el, size, center, Work{}, nil)
		line, fill := ink(b, size)
		save("out/map-"+view+".png", n, k, 3.4, line, fill, b.heat)
		for _, r := range regions {
			heat := map[Muscle]float64{}
			for _, m := range r.muscles {
				heat[m] = 1
			}
			saveLayer("out/map-"+view+"-"+r.name+".png", n, k, line, fill, heatMap(s, b, e, size, center, heat))
		}
	}

	type entry struct {
		Main []string `json:"main"`
		Help []string `json:"help"`
	}
	list := map[string]entry{}
	for name := range work {
		heat, e := heatOf(name), entry{[]string{}, []string{}}
		for _, r := range regions {
			best := 0.0
			for _, m := range r.muscles {
				best = math.Max(best, heat[m])
			}
			if best == 1 {
				e.Main = append(e.Main, r.name)
			} else if best > 0 {
				e.Help = append(e.Help, r.name)
			}
		}
		list[name] = e
	}
	names := []string{}
	for _, r := range regions {
		names = append(names, r.name)
	}
	data, err := json.MarshalIndent(map[string]any{"regions": names, "exercises": list}, "", " ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile("out/muscles.json", data, 0o644); err != nil {
		panic(err)
	}
	fmt.Println("muscle map:", len(regions), "regions,", len(list), "exercises")
}

// heatMap marks muscles on a figure that is already rendered.
func heatMap(s *Scene, b *Buf, e Exercise, size float64, center V, heat map[Muscle]float64) []float64 {
	dir, right, up := camera(e.az, e.el)
	out := make([]float64, len(b.z))
	for i, id := range b.id {
		if id < 0 {
			continue
		}
		x, y := float64(i%b.n)/float64(b.n)-.5, .5-float64(i/b.n)/float64(b.n)
		q := center.add(right.mul(x * size)).add(up.mul(y * size)).add(dir.mul(b.z[i] - 260))
		out[i] = s.heatAt(b.lb[i], q, heat, 0)
	}
	return out
}

// mapPose stands upright with the arms a little away from the body and the palms forward.
func mapPose(float64) *Scene {
	s := &Scene{}
	p := trunk(V{0, 89.5, 0}, 1)
	p.feet(0, 8.5, 15, .1, V{1, 0, 0})
	for i, z := range []float64{1, -1} {
		p.hold(i, p.shoulder[i].add(V{5, -57, 17 * z}), V{1, 0, 0}, V{-1, 0, .5 * z})
	}
	body(s, p)
	return s
}

// saveLayer writes only the red of one region; the app puts it over the grey figure.
func saveLayer(path string, n, k int, line, fill, heat []float64) {
	m := n / k
	img := image.NewNRGBA(image.Rect(0, 0, m, m))
	seen := false
	for y := 0; y < m; y++ {
		for x := 0; x < m; x++ {
			f, h, l := 0.0, 0.0, 0.0
			for j := 0; j < k; j++ {
				for i := 0; i < k; i++ {
					q := (y*k+j)*n + x*k + i
					f, h, l = f+fill[q], h+heat[q], math.Max(l, line[q])
				}
			}
			f, h = f/float64(k*k), h/float64(k*k)
			if h < .02 {
				continue
			}
			seen = true
			red := func(gain, base float64) uint8 { return uint8(math.Min(255, 21+base+f*gain)) }
			img.SetNRGBA(x, y, color.NRGBA{red(1.25, 62), red(.22, 0), red(.20, 2), uint8(255 * h * (1 - l))})
		}
	}
	_ = os.Remove(path)
	if !seen {
		return
	}
	w, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer w.Close()
	if err := png.Encode(w, img); err != nil {
		panic(err)
	}
}
