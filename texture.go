package aeno

import (
	"bytes"
	"image"
	"image/draw"
	_ "image/jpeg" // Ensure decoders are present
	_ "image/png"
	"math"
)

type Texture interface {
	Sample(u, v float64) Color
	BilinearSample(u, v float64) Color
}

type ImageTexture struct {
	Width, Height int
	Image         image.Image
	pix           []uint8
}

func NewImageTexture(im image.Image) Texture {
	b := im.Bounds()
	pm := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(pm, pm.Bounds(), im, b.Min, draw.Src)
	return &ImageTexture{Width: b.Dx(), Height: b.Dy(), Image: im, pix: pm.Pix}
}

func bl(p []uint8, i00, i10, i01, i11, c int, tx, ty float64) float64 {
	top := float64(p[i00+c])*(1-tx) + float64(p[i10+c])*tx
	bot := float64(p[i01+c])*(1-tx) + float64(p[i11+c])*tx
	return (top*(1-ty) + bot*ty) / 255
}

func (t *ImageTexture) BilinearSample(u, v float64) Color {
	u = math.Max(0, math.Min(1-1e-9, u))
	v = math.Max(0, math.Min(1-1e-9, v))
	fx, fy := u*float64(t.Width-1), v*float64(t.Height-1)
	x0, y0 := int(fx), int(fy)
	x1, y1 := x0+1, y0+1
	if x1 >= t.Width {
		x1 = t.Width - 1
	}
	if y1 >= t.Height {
		y1 = t.Height - 1
	}
	tx, ty := fx-float64(x0), fy-float64(y0)

	i00, i10 := (y0*t.Width+x0)*4, (y0*t.Width+x1)*4
	i01, i11 := (y1*t.Width+x0)*4, (y1*t.Width+x1)*4
	p := t.pix
	return Color{
		bl(p, i00, i10, i01, i11, 0, tx, ty),
		bl(p, i00, i10, i01, i11, 1, tx, ty),
		bl(p, i00, i10, i01, i11, 2, tx, ty),
		bl(p, i00, i10, i01, i11, 3, tx, ty),
	}
}

func (t *ImageTexture) Sample(u, v float64) Color {
	u -= math.Floor(u)
	v -= math.Floor(v)
	x := int(u * float64(t.Width))
	y := int(v * float64(t.Height))
	if x >= t.Width {
		x = t.Width - 1
	}
	if y >= t.Height {
		y = t.Height - 1
	}
	i := (y*t.Width + x) * 4
	return Color{
		float64(t.pix[i]) / 255,
		float64(t.pix[i+1]) / 255,
		float64(t.pix[i+2]) / 255,
		float64(t.pix[i+3]) / 255,
	}
}

func TexFromBytes(data []byte) Texture {
	im, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return NewImageTexture(im)
}
