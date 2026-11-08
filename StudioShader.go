package aeno

import (
	"math"
)

type StudioLight struct {
	Dir   Vector // surface → light, normalized
	Color Color  // linear
}

type StudioShader struct {
	Matrix         Matrix
	CameraPosition Vector
	Lights         [3]StudioLight // 0 key, 1 fill, 2 rim
	Sky, Ground    Color          // linear hemisphere ambient
	Wrap           float64
	SpecStrength   float64
	RimStrength    float64
}

func (s *StudioShader) GetMatrix() Matrix  { return s.Matrix }
func (s *StudioShader) SetMatrix(m Matrix) { s.Matrix = m }

func (s *StudioShader) Vertex(v Vertex) Vertex {
	v.Output = s.Matrix.MulPositionW(v.Position)
	return v
}

func (s *StudioShader) Fragment(v Vertex, o *Object) Color {
	base := o.Color
	if o.UseVertexColor {
		base = base.Mul(v.Color)
	}
	if o.Texture != nil {
		smp := o.Texture.BilinearSample(v.Texture.X, v.Texture.Y)
		if o.UseVertexColor {
			base = base.Mul(smp)
		} else if smp.A > 0 {
			base = base.Lerp(smp.DivScalar(smp.A), smp.A)
		}
	}
	if base.A <= 0.0001 {
		return base.Alpha(0)
	}
	inv := 1 / base.A // partial-alpha colors arrive premultiplied
	cr, cg, cb := base.R*inv, base.G*inv, base.B*inv

	n := v.Normal.Normalize()
	view := s.CameraPosition.Sub(v.Position).Normalize()

	h := n.Y*0.5 + 0.5
	lr := s.Ground.R + (s.Sky.R-s.Ground.R)*h
	lg := s.Ground.G + (s.Sky.G-s.Ground.G)*h
	lb := s.Ground.B + (s.Sky.B-s.Ground.B)*h

	for i := range s.Lights {
		l := &s.Lights[i]
		d := (n.Dot(l.Dir) + s.Wrap) / (1 + s.Wrap)
		if d > 0 {
			lr += l.Color.R * d
			lg += l.Color.G * d
			lb += l.Color.B * d
		}
	}

	spec := 0.0
	if n.Dot(s.Lights[0].Dir) > 0 {
		nh := math.Max(n.Dot(s.Lights[0].Dir.Add(view).Normalize()), 0)
		nh *= nh; nh *= nh; nh *= nh; nh *= nh; nh *= nh // ^32
		spec = nh * s.SpecStrength
	}
	f := 1 - math.Max(n.Dot(view), 0)
	rim := f * f * f * s.RimStrength * math.Max(n.Dot(s.Lights[2].Dir)+0.5, 0)

	r := cr*cr*lr + spec + rim
	g := cg*cg*lg + spec + rim
	b := cb*cb*lb + spec + rim
	return Color{math.Sqrt(math.Min(r, 1)), math.Sqrt(math.Min(g, 1)), math.Sqrt(math.Min(b, 1)), base.A}
}

func NewStudioShader(matrix Matrix, eye Vector) *StudioShader {
	return &StudioShader{
		Matrix: matrix, CameraPosition: eye,
		Lights: [3]StudioLight{
			{V(-0.55, 0.65, 0.75).Normalize(), Color{0.85, 0.82, 0.76, 1}}, // key
			{V(0.8, 0.2, 0.5).Normalize(), Color{0.14, 0.16, 0.20, 1}},     // fill
			{V(0.2, 0.5, -1).Normalize(), Color{0.35, 0.35, 0.35, 1}},      // rim
		},
		Sky: Color{0.28, 0.30, 0.34, 1}, Ground: Color{0.18, 0.16, 0.15, 1},
		Wrap: 0.25, SpecStrength: 0.18, RimStrength: 0.35,
	}
}