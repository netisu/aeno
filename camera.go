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

func ClipRange(eye Vector, all Box) (near, far float64) {
	dist := eye.Sub(all.Center()).Length()
	radius := all.Size().Length() / 2
	return math.Max(dist-radius, dist*0.05) * 0.95, (dist + radius) * 1.05
}