package aeno

import (
	"math"
)

// Shader shader interface
type Shader interface {
	Vertex(Vertex) Vertex
	Fragment(Vertex, *Object) Color
}

// PhongShader implements Phong shading with an optional texture.
type PhongShader struct {
	Matrix         Matrix
	LightDirection Vector
	CameraPosition Vector
	AmbientColor   Color
	DiffuseColor   Color
	SpecularColor  Color
	SpecularPower  float64
	EnableOutline  bool    // A switch to turn the effect on/off
	OutlineColor   Color   // The color of the outline
	OutlineFactor  float64 // Controls line thickness (lower is thicker)
}

// NewPhongShader f
func NewPhongShader(matrix Matrix, lightDirection, cameraPosition Vector, ambient Color, diffuse Color) *PhongShader {
	specular := Color{1, 1, 1, 1}
	return &PhongShader{
		Matrix:         matrix,
		LightDirection: lightDirection,
		CameraPosition: cameraPosition,
		AmbientColor:   ambient,
		DiffuseColor:   diffuse,
		SpecularColor:  specular,
		SpecularPower:  0,
		EnableOutline:  false,
		OutlineColor:   HexColor("000000"),
		OutlineFactor:  0.05,
	}
}

func (s *PhongShader) GetMatrix() Matrix  { return s.Matrix }
func (s *PhongShader) SetMatrix(m Matrix) { s.Matrix = m }

// Vertex f
func (shader *PhongShader) Vertex(v Vertex) Vertex {
	v.Output = shader.Matrix.MulPositionW(v.Position)
	return v
}

// Fragment f
func (shader *PhongShader) Fragment(v Vertex, fromObject *Object) Color {
	if shader.EnableOutline {
		viewDirection := shader.CameraPosition.Sub(v.Position).Normalize()
		dot := viewDirection.Dot(fromObject.Matrix.MulDirection(v.Normal))

		// If the surface normal is nearly perpendicular to the view direction, it's an edge.
		if math.Abs(dot) < shader.OutlineFactor {
			return shader.OutlineColor
		}
	}
	// If the object is flagged to use vertex colors, we return the
	// interpolated vertex color and skip all lighting and texturing.
	color := fromObject.Color
	if fromObject.UseVertexColor {
		color = color.Mul(v.Color)
	}

	light := shader.AmbientColor
	if fromObject.Texture != nil {
		sample := fromObject.Texture.BilinearSample(v.Texture.X, v.Texture.Y)
		if fromObject.UseVertexColor {
			color = color.Mul(sample)
		} else if sample.A > 0 {
			color = color.Lerp(sample.DivScalar(sample.A), sample.A)
		}
	}
	diffuse := math.Max(fromObject.Matrix.MulDirection(v.Normal).Dot(shader.LightDirection), 0)
	light = light.Add(shader.DiffuseColor.MulScalar(diffuse))
	if diffuse > 0 && shader.SpecularPower > 0 {
		camera := shader.CameraPosition.Sub(v.Position).Normalize()
		reflected := shader.LightDirection.Negate().Reflect(fromObject.Matrix.MulDirection(v.Normal))
		specular := math.Max(camera.Dot(reflected), 0)
		if specular > 0 {
			specular = math.Pow(specular, shader.SpecularPower)
			light = light.Add(shader.SpecularColor.MulScalar(specular))
		}
	}

	final := color.Mul(light).Min(White)
	if color.A > 0.0001 && color.A < 1.0 {
		return final.DivScalar(color.A).Alpha(color.A)
	} else if color.A <= 0.0001 {
		return color.Alpha(0)
	}

	return final.Alpha(color.A)
}
