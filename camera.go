package aeno

import "math"

func FrameBox(focus Box, viewDir, up Vector, fovyDeg, aspect, padding float64) (eye, center Vector) {
	center = focus.Center()
	f := viewDir.Normalize()
	right := up.Cross(f).Normalize()
	u := f.Cross(right)
	tanY := math.Tan(Radians(fovyDeg) / 2)
	tanX := tanY * aspect

	d := 0.0
	for _, c := range focus.Corners() {
		p := c.Sub(center)
		need := p.Dot(f) + math.Max(math.Abs(p.Dot(right))/tanX, math.Abs(p.Dot(u))/tanY)
		d = math.Max(d, need)
	}
	return center.Add(f.MulScalar(d * padding)), center
}

// finds the tightest camera along viewDir that fits every point. padding=1 touches the edges.
func FramePoints(pts []Vector, viewDir, up Vector, fovyDeg, aspect, padding float64) (eye, center Vector) {
	f := viewDir.Normalize()
	right := up.Cross(f).Normalize()
	u := f.Cross(right)
	tanY := math.Tan(Radians(fovyDeg) / 2)
	tanX := tanY * aspect

	type pt struct{ x, y, a float64 }
	ps := make([]pt, len(pts))
	minX, maxX := math.Inf(1), math.Inf(-1)
	minY, maxY := math.Inf(1), math.Inf(-1)
	var meanA float64
	for i, p := range pts {
		ps[i] = pt{p.Dot(right), p.Dot(u), p.Dot(f)}
		minX, maxX = math.Min(minX, ps[i].x), math.Max(maxX, ps[i].x)
		minY, maxY = math.Min(minY, ps[i].y), math.Max(maxY, ps[i].y)
		meanA += ps[i].a
	}
	meanA /= float64(len(ps))

	cx, cy := (minX+maxX)/2, (minY+maxY)/2
	solveD := func() float64 {
		d := math.Inf(-1)
		for _, p := range ps {
			need := p.a + math.Max(math.Abs(p.x-cx)/tanX, math.Abs(p.y-cy)/tanY)*padding
			d = math.Max(d, need)
		}
		return d
	}
	d := solveD()

	for iter := 0; iter < 40; iter++ {
		nxMin, nxMax := math.Inf(1), math.Inf(-1)
		nyMin, nyMax := math.Inf(1), math.Inf(-1)
		for _, p := range ps {
			depth := math.Max(d-p.a, 1e-6)
			nx := (p.x - cx) / (depth * tanX)
			ny := (p.y - cy) / (depth * tanY)
			nxMin, nxMax = math.Min(nxMin, nx), math.Max(nxMax, nx)
			nyMin, nyMax = math.Min(nyMin, ny), math.Max(nyMax, ny)
		}
		dx := (nxMin + nxMax) / 2
		dy := (nyMin + nyMax) / 2
		cx += dx * tanX * (d - meanA)
		cy += dy * tanY * (d - meanA)
		nd := solveD()
		if math.Abs(dx) < 1e-6 && math.Abs(dy) < 1e-6 && math.Abs(nd-d) < 1e-9 {
			d = nd
			break
		}
		d = nd
	}

	center = right.MulScalar(cx).Add(u.MulScalar(cy))
	eye = center.Add(f.MulScalar(d))
	return eye, center
}

func ClipRange(eye Vector, all Box) (near, far float64) {
	dist := eye.Sub(all.Center()).Length()
	radius := all.Size().Length() / 2
	return math.Max(dist-radius, dist*0.05) * 0.95, (dist + radius) * 1.05
}