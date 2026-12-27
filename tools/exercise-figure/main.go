package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"sync"
)

type Buf struct {
	n  int
	z  []float64
	id []int
}

func render(s *Scene, n int, az, el, size float64, center V) *Buf {
	a, e := az*math.Pi/180, el*math.Pi/180
	dir := V{math.Cos(e) * math.Cos(a), math.Sin(e), math.Cos(e) * math.Sin(a)}.mul(-1)
	right := dir.cross(V{0, 1, 0}).norm()
	up := right.cross(dir)
	b := &Buf{n, make([]float64, n*n), make([]int, n*n)}
	var wg sync.WaitGroup
	const tile = 8
	px := size / float64(n)
	ray := func(x, y float64) V {
		return center.add(right.mul((x/float64(n) - .5) * size)).add(up.mul((.5 - y/float64(n)) * size)).sub(dir.mul(170))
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
					t0 := 0.0
					for i := 0; i < 200 && t0 < 340; i++ {
						d, _ := s.eval(mid.add(dir.mul(t0)))
						if d < r+.05 {
							break
						}
						t0 += (d - r) * .8
					}
					for y := ty; y < min(n, ty+tile); y++ {
						for x := tx; x < min(n, tx+tile); x++ {
							o, t, id := ray(float64(x), float64(y)), t0, -1
							for i := 0; i < 160 && t < 340; i++ {
								d, g := s.eval(o.add(dir.mul(t)))
								if d < .004 {
									id = g
									break
								}
								t += d * .8
							}
							if id < 0 {
								t = 500
							}
							b.z[y*n+x], b.id[y*n+x] = t, id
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
	dirs := [][2]float64{{1, 0}, {.924, .383}, {.707, .707}, {.383, .924}, {0, 1}, {-.383, .924}, {-.707, .707}, {-.924, .383}}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			z, id := at(x, y)
			if id >= 0 {
				fill[y*n+x] = tone[id]
			}
			edge := 0.0
			for _, d := range [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
				z2, id2 := at(x+d[0], y+d[1])
				z3, _ := at(x-d[0], y-d[1])
				if id+id2 == gHair+gSkin && id*id2 == 0 && math.Abs(z2-z) < 1 {
					continue // hairline and brows: a change of tone, no outline
				}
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
				lo, hi := .13, .42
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

// Quiet tones tell hair, clothes and equipment apart from skin.
var tone = map[int]float64{gSkin: 14, gCloth: 40, gHair: 105, gShoe: 60, gPad: 34, gMetal: 26, gPlate: 48}

func save(path string, n, k int, line, fill []float64) {
	// Thicken the outline to a disc, then average k x k pixels.
	out := make([]float64, n*n)
	r := 2.3
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			v := line[y*n+x]
			if v == 0 {
				continue
			}
			q := r
			if v < 1 {
				q = .6 + 1.5*v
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
			l, f := 0.0, 0.0
			for j := 0; j < k; j++ {
				for i := 0; i < k; i++ {
					l += out[(y*k+j)*n+x*k+i]
					f += fill[(y*k+j)*n+x*k+i]
				}
			}
			l, f = l/float64(k*k), f/float64(k*k)
			v := uint8(21 + 234*math.Min(1, l*1.1) + f*(1-l))
			img.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	w, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer w.Close()
	png.Encode(w, img)
}

// Usage: exercisefigure <name|all> [draft]
// Writes out/<name>-1.png .. -5.png (draft: a quick, small 1, 3 and 5).
func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: exercisefigure <name|all> [draft]")
		os.Exit(2)
	}
	n, frames := 1200, []int{1, 2, 3, 4, 5}
	if len(os.Args) > 2 && os.Args[2] == "draft" {
		n, frames = 900, []int{1, 3, 5}
	}
	if err := os.MkdirAll("out", 0o755); err != nil {
		panic(err)
	}
	found := false
	for name, e := range exercises {
		if os.Args[1] != "all" && os.Args[1] != name {
			continue
		}
		found = true
		for _, i := range frames {
			b := render(e.scene(float64(i-1)/4), n, e.az, e.el, e.size, e.center)
			l, f := ink(b, e.size)
			save(fmt.Sprintf("out/%s-%d.png", name, i), n, 2, l, f)
		}
	}
	if !found {
		fmt.Println("unknown exercise:", os.Args[1])
		os.Exit(2)
	}
}
