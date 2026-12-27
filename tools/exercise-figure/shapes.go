package main

import "math"

// Muscles are built from two shapes: a tube (spindle muscles such as the biceps) and a sheet
// (flat, fan-shaped muscles such as the lat). Both pass through points attached to the bones,
// so they stretch and turn with the pose.

func catmull(a, b, c, d, t float64) float64 {
	return b + .5*t*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a)))
}

func clampI(i, n int) int { return max(0, min(n-1, i)) }

func curveV(p []V, x float64) V {
	i := clampI(int(x), len(p)-1)
	t := x - float64(i)
	a, b, c, d := p[clampI(i-1, len(p))], p[i], p[clampI(i+1, len(p))], p[clampI(i+2, len(p))]
	var o V
	for k := range o {
		o[k] = catmull(a[k], b[k], c[k], d[k], t)
	}
	return o
}

func curveF(p []float64, x float64) float64 {
	i := clampI(int(x), len(p)-1)
	return math.Max(.05, catmull(p[clampI(i-1, len(p))], p[i], p[clampI(i+1, len(p))], p[clampI(i+2, len(p))], x-float64(i)))
}

// tube returns a smooth spindle through the points with the given radii.
func tube(points []V, radii []float64) []*Prim {
	const steps = 14
	var out []*Prim
	last := float64(len(points) - 1)
	for i := 0; i < steps; i++ {
		x, y := last*float64(i)/steps, last*float64(i+1)/steps
		out = append(out, &Prim{kind: kCone, c: curveV(points, x), b: curveV(points, y), r1: curveF(radii, x), r2: curveF(radii, y)})
	}
	return out
}

// sheet returns a curved plate through a grid of points; thick is the half thickness at each of them.
func sheet(grid [][]V, thick [][]float64) []*Prim {
	const nr, nc = 14, 12
	rows, cols := float64(len(grid)-1), float64(len(grid[0])-1)
	var p [nr + 1][nc + 1]V
	var h [nr + 1][nc + 1]float64
	for r := 0; r <= nr; r++ {
		for c := 0; c <= nc; c++ {
			var pr []V
			var hr []float64
			for i := range grid {
				pr = append(pr, curveV(grid[i], cols*float64(c)/nc))
				hr = append(hr, curveF(thick[i], cols*float64(c)/nc))
			}
			p[r][c], h[r][c] = curveV(pr, rows*float64(r)/nr), curveF(hr, rows*float64(r)/nr)
		}
	}
	var out []*Prim
	tri := func(a, b, c V, x, y, z float64) {
		out = append(out, &Prim{kind: kTri, c: a, b: b, u: c, r: V{x, y, z}})
	}
	for r := 0; r < nr; r++ {
		for c := 0; c < nc; c++ {
			tri(p[r][c], p[r+1][c], p[r][c+1], h[r][c], h[r+1][c], h[r][c+1])
			tri(p[r+1][c+1], p[r][c+1], p[r+1][c], h[r+1][c+1], h[r][c+1], h[r+1][c])
		}
	}
	return out
}

// muscle joins the parts into one labelled shape blended into the skin; k is the blend width:
// small values leave a sharp groove between neighbours.
func (s *Scene) muscle(k float64, parts []*Prim) *Prim {
	return s.push(&Prim{kind: kMany, parts: parts, k: k, group: gSkin})
}
