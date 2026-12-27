package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
	"sync"
)

type Buf struct {
	n  int
	z  []float64
	id []int
	lb []int // label of the muscle or part
	// heat is how strongly the working muscle at this pixel is marked, 0..1.
	heat []float64
}

func camera(az, el float64) (dir, right, up V) {
	a, e := az*math.Pi/180, el*math.Pi/180
	dir = V{math.Cos(e) * math.Cos(a), math.Sin(e), math.Cos(e) * math.Sin(a)}.mul(-1)
	right = dir.cross(yUp).norm()
	return dir, right, right.cross(dir)
}

func render(s *Scene, n int, az, el, size float64, center V, wk Work, heat map[Muscle]float64) *Buf {
	dir, right, up := camera(az, el)
	b := &Buf{n, make([]float64, n*n), make([]int, n*n), make([]int, n*n), make([]float64, n*n)}
	var wg sync.WaitGroup
	const tile = 8
	px := size / float64(n)
	ray := func(x, y float64) V {
		return center.add(right.mul((x/float64(n) - .5) * size)).add(up.mul((.5 - y/float64(n)) * size)).sub(dir.mul(260))
	}
	rows := make(chan int, n)
	for y := 0; y < n; y += tile {
		rows <- y
	}
	close(rows)
	for w := 0; w < 10; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ty := range rows {
				for tx := 0; tx < n; tx += tile {
					// March one thick ray for the whole tile first: most tiles are empty.
					mid, r := ray(float64(tx)+tile/2, float64(ty)+tile/2), tile*px*.75
					near := s.along(mid, dir, r+1.5)
					t0 := 0.0
					for i := 0; i < 200 && t0 < 520; i++ {
						d, _, _ := near.eval(mid.add(dir.mul(t0)))
						if d < r+.05 {
							break
						}
						t0 += (d - r) * .8
					}
					for y := ty; y < min(n, ty+tile); y++ {
						for x := tx; x < min(n, tx+tile); x++ {
							o, t, id, lb := ray(float64(x), float64(y)), t0, -1, 0
							for i := 0; i < 160 && t < 520; i++ {
								d, g, l := near.eval(o.add(dir.mul(t)))
								if d < .004 {
									id, lb = g, l
									break
								}
								t += d * .8
							}
							if id < 0 {
								t = 700
							}
							if id >= 0 && len(heat) > 0 {
								b.heat[y*n+x] = s.heatAt(lb, o.add(dir.mul(t)), heat, wk.side)
							}
							b.z[y*n+x], b.id[y*n+x], b.lb[y*n+x] = t, id, lb
						}
					}
				}
			}
		}()
	}
	wg.Wait()
	return b
}

// ink turns the depth map into line strength 0..1.
func ink(b *Buf, size float64) (line, fill []float64) {
	n := b.n
	line, fill = make([]float64, n*n), make([]float64, n*n)
	crease, cdir := make([]float64, n*n), make([]int, n*n)
	px := size / float64(n)
	r := int(math.Round(.55 / px)) // half-width of the curvature probe, cm
	at := func(x, y int) (float64, int) {
		x, y = max(0, min(n-1, x)), max(0, min(n-1, y))
		return b.z[y*n+x], b.id[y*n+x]
	}
	smooth := blur(b, int(math.Round(.75/px)))
	soft := func(x, y int) (float64, int) {
		x, y = max(0, min(n-1, x)), max(0, min(n-1, y))
		return smooth[y*n+x], b.id[y*n+x]
	}
	dirs := [][2]float64{{1, 0}, {.924, .383}, {.707, .707}, {.383, .924}, {0, 1}, {-.383, .924}, {-.707, .707}, {-.924, .383}}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			z, id := at(x, y)
			if id >= 0 {
				fill[y*n+x] = tone[id] * light(soft, x, y, px)
			}
			edge := 0.0
			for _, d := range [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
				z2, id2 := at(x+d[0], y+d[1])
				z3, _ := at(x-d[0], y-d[1])
				if id2 != id {
					edge = 1
				} else if id >= 0 && z2+z3-2*z > 0 && math.Abs(z2-z) > .45+2.2*math.Abs(z-z3) {
					edge = 1
				}
			}
			bd := 0
			if edge == 0 && id >= 0 {
				best := 0.0
				for di, d := range dirs {
					dx, dy := int(math.Round(d[0]*float64(r))), int(math.Round(d[1]*float64(r)))
					z2, i2 := at(x+dx, y+dy)
					z3, i3 := at(x-dx, y-dy)
					if i2 != id || i3 != id || math.Abs(z2-z) > 2.5 || math.Abs(z3-z) > 2.5 {
						continue
					}
					if v := (2*z - z2 - z3) / (.55 * .55); v > best { // valley: deeper than both sides
						best, bd = v, di
					}
				}
				// A border between two muscles is drawn even where the groove is shallow.
				// Inside one muscle nothing is drawn: its volume is left to the light.
				lo, hi := .16, .45
				if id == gSkin {
					lo, hi = 9, 10
				}
				if id == gCloth {
					lo, hi = .4, 1.0
				}
				for _, d := range [][2]int{{r, 0}, {0, r}, {r / 2, r / 2}, {r / 2, -r / 2}} {
					if b.label(x+d[0], y+d[1]) != b.label(x-d[0], y-d[1]) {
						lo, hi = .035, .20
					}
				}
				edge = math.Max(0, math.Min(1, (best-lo)/(hi-lo))) * .85
			}
			line[y*n+x] = edge
			crease[y*n+x], cdir[y*n+x] = 0, bd
			if edge < 1 {
				crease[y*n+x], line[y*n+x] = edge, 0
			}
		}
	}
	// Keep only the middle of each crease, then drop specks.
	keep := make([]bool, n*n)
	for y := 3; y < n-3; y++ {
		for x := 3; x < n-3; x++ {
			v, d := crease[y*n+x], dirs[cdir[y*n+x]]
			if v < .06 {
				continue
			}
			top := true
			for _, q := range []float64{-3, -2, -1, 1, 2, 3} {
				w := crease[(y+int(math.Round(d[1]*q)))*n+x+int(math.Round(d[0]*q))]
				if w > v || (w == v && q < 0) {
					top = false
				}
			}
			keep[y*n+x] = top
		}
	}
	seen := make([]bool, n*n)
	for i := range keep {
		if !keep[i] || seen[i] {
			continue
		}
		part := []int{i}
		seen[i] = true
		for q := 0; q < len(part); q++ {
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					j := part[q] + dy*n + dx
					if j >= 0 && j < n*n && keep[j] && !seen[j] {
						seen[j] = true
						part = append(part, j)
					}
				}
			}
		}
		if float64(len(part))*px < 2.0 {
			continue
		}
		for _, j := range part {
			line[j] = math.Max(line[j], crease[j])
		}
	}
	return
}

func (b *Buf) label(x, y int) int {
	return b.lb[max(0, min(b.n-1, y))*b.n+max(0, min(b.n-1, x))]
}

// blur smooths the depth inside each surface without mixing it over the outlines.
func blur(b *Buf, r int) []float64 {
	n := b.n
	src := b.z
	for pass := 0; pass < 4; pass++ {
		dst := make([]float64, n*n)
		step := 1
		if pass%2 == 1 {
			step = n
		}
		for i := range dst {
			sum, w := 0.0, 0.0
			for q := -r; q <= r; q++ {
				j := i + q*step
				if j < 0 || j >= n*n || b.id[j] != b.id[i] || math.Abs(src[j]-src[i]) > 1.2 {
					continue
				}
				// Points in pairs keep the slope unbiased next to an outline.
				if m := i - q*step; m < 0 || m >= n*n || b.id[m] != b.id[i] || math.Abs(src[m]-src[i]) > 1.2 {
					continue
				}
				k := float64(r + 1 - max(q, -q))
				sum, w = sum+src[j]*k, w+k
			}
			dst[i] = sum / w
		}
		src = dst
	}
	return src
}

// light shades the surface softly from the upper left, so that muscles read as volumes.
func light(at func(x, y int) (float64, int), x, y int, px float64) float64 {
	slope := func(dx, dy int) float64 {
		a, _ := at(x-dx, y-dy)
		c, _ := at(x+dx, y+dy)
		z, _ := at(x, y)
		if math.Abs(a-z) > 1.5 {
			a = 2*z - c
		}
		if math.Abs(c-z) > 1.5 {
			c = 2*z - a
		}
		return math.Max(-3, math.Min(3, (c-a)/(4*px)))
	}
	gx, gy := slope(2, 0), slope(0, 2)
	d := (.32*gx - .50*gy + .80) / math.Sqrt(1+gx*gx+gy*gy)
	return .24 + 1.5*math.Pow(math.Max(0, d), 2.2)
}

// Brightness of each material; the light changes it by about a half either way.
var tone = map[int]float64{gSkin: 82, gCloth: 34, gShoe: 72, gPad: 40, gMetal: 62, gPlate: 50}

// thumbFrame is the frame that is easiest to recognise in a small picture; 5 unless listed.
var thumbFrame = map[string]int{
	"deadlift": 1, "dumbbell_fly": 1, "push_up": 1, "clean_and_press": 5, "cable_crossover": 3, "pec_deck": 2,
	"skull_crusher": 2, "triceps_pushdown": 3, "overhead_triceps_extension": 3, "preacher_curl": 3,
	"barbell_curl": 4, "dumbbell_curl": 4, "ez_bar_curl": 4, "cable_curl": 4, "hammer_curl": 4,
	"seated_leg_curl": 3, "leg_curl": 4, "bench_press": 4, "close_grip_bench_press": 4, "decline_bench_press": 4,
}

// thumb draws one frame for lists: a thick outline and shading, without the fine muscle lines.
func thumb(name string, e Exercise) {
	const n, k = 840, 5
	i := 5
	if e.loop {
		i = 1
	}
	if v := thumbFrame[name]; v > 0 {
		i = v
	}
	x := float64(i-1) / 4
	if e.loop {
		x = float64(i-1) / 5
	}
	current = name + " (thumb)"
	center, size := fit(e, func(int) float64 { return x })
	b := render(e.scene(x), n, e.az, e.el, size, center, work[name], heatOf(name))
	line, fill := ink(b, size)
	for j, v := range line {
		if v < 1 {
			line[j] = 0
		}
	}
	save("out/"+name+"-thumb.png", n, k, 4.2, line, fill, b.heat)
}

// save thickens the outline to a disc of radius r and averages k x k pixels.
func save(path string, n, k int, r float64, line, fill, heat []float64) {
	out := make([]float64, n*n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			v := line[y*n+x]
			if v == 0 {
				continue
			}
			q := r
			if v < 1 {
				q = (.6 + 1.5*v) * float64(n) / 1200
			}
			c := int(math.Ceil(q))
			for dy := -c; dy <= c; dy++ {
				for dx := -c; dx <= c; dx++ {
					X, Y := x+dx, y+dy
					if X < 0 || Y < 0 || X >= n || Y >= n || float64(dx*dx+dy*dy) > q*q+.3 {
						continue
					}
					out[Y*n+X] = math.Max(out[Y*n+X], v)
				}
			}
		}
	}
	m := n / k
	img := image.NewRGBA(image.Rect(0, 0, m, m))
	for y := 0; y < m; y++ {
		for x := 0; x < m; x++ {
			l, f, h := 0.0, 0.0, 0.0
			for j := 0; j < k; j++ {
				for i := 0; i < k; i++ {
					l += out[(y*k+j)*n+x*k+i]
					f += fill[(y*k+j)*n+x*k+i]
					h += heat[(y*k+j)*n+x*k+i]
				}
			}
			l, f, h = l/float64(k*k), f/float64(k*k), h/float64(k*k)
			// Working muscles are red: the same light, another colour. Lines stay white.
			tint := func(red, base float64) uint8 {
				c := 21 + f*(1-h) + (base+f*red)*h
				return uint8(math.Min(255, 21+(c-21)*(1-l)+234*math.Min(1, l*1.1)))
			}
			img.Set(x, y, color.RGBA{tint(1.25, 62), tint(.22, 0), tint(.20, 2), 255})
		}
	}
	w, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer w.Close()
	png.Encode(w, img)
}

// fit finds the smallest square view that holds the figure and its equipment in every frame.
func fit(e Exercise, phase func(int) float64) (center V, size float64) {
	const n, wide = 170, 560.0
	mid := V{0, 90, 0}
	x0, y0, x1, y1 := n, n, 0, 0
	for i := 1; i <= 5; i++ {
		b := render(e.scene(phase(i)), n, e.az, e.el, wide, mid, Work{}, nil)
		for j, id := range b.id {
			if id >= 0 {
				x0, x1 = min(x0, j%n), max(x1, j%n)
				y0, y1 = min(y0, j/n), max(y1, j/n)
			}
		}
	}
	_, right, up := camera(e.az, e.el)
	px := wide / n
	center = mid.add(right.mul((float64(x0+x1+1)/2 - n/2) * px)).add(up.mul((n/2 - float64(y0+y1+1)/2) * px))
	return center, float64(max(x1-x0, y1-y0)+3) * px * 1.04
}

// Usage: exercisefigure <name,name...|all> [draft]
//
//	exercisefigure muscles   (figure and layers for the app's muscle map)
//
// Writes out/<name>-1.png .. -5.png (draft: a quick, small 1, 3 and 5).
func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: exercisefigure <name|all> [draft]")
		os.Exit(2)
	}
	n, frames := 1200, []int{1, 2, 3, 4, 5}
	if len(os.Args) > 2 && os.Args[2] == "draft" {
		n, frames = 700, []int{1, 3, 5}
	}
	small := len(os.Args) > 2 && os.Args[2] == "thumb"
	wanted := map[string]bool{}
	for _, name := range strings.Split(os.Args[1], ",") {
		wanted[name] = true
	}
	if err := os.MkdirAll("out", 0o755); err != nil {
		panic(err)
	}
	if os.Args[1] == "muscles" {
		muscleMap()
		return
	}
	if os.Args[1] == "poses" {
		poses()
		return
	}
	found := false
	for name, e := range exercises {
		if !wanted[name] && (!wanted["all"] || strings.HasPrefix(name, "body_")) {
			continue
		}
		found = true
		if small {
			thumb(name, e)
			continue
		}
		// Tells make-gif.py to play the frames round and round instead of back and forth.
		loop := "out/" + name + ".loop"
		if e.loop {
			_ = os.WriteFile(loop, nil, 0o644)
		} else {
			_ = os.Remove(loop)
		}
		phase := func(i int) float64 {
			if e.loop {
				return float64(i-1) / 5
			}
			return float64(i-1) / 4
		}
		current = name + " (framing)"
		center, size := fit(e, phase)
		for _, i := range frames {
			current = fmt.Sprintf("%s-%d", name, i)
			b := render(e.scene(phase(i)), n, e.az, e.el, size, center, work[name], heatOf(name))
			l, f := ink(b, size)
			save(fmt.Sprintf("out/%s-%d.png", name, i), n, 2, 2.3*float64(n)/1200, l, f, b.heat)
		}
	}
	if !found {
		fmt.Println("unknown exercise:", os.Args[1])
		os.Exit(2)
	}
}
