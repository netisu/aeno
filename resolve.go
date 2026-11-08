package aeno

import (
	"image"
	"runtime"
	"sync"
)

// ResolveSSAA box-filters a supersampled buffer down by `scale`, weighting
// color by alpha so silhouettes don't pick up dark fringes.
func ResolveSSAA(src *image.NRGBA, scale int) *image.NRGBA {
	w, h := src.Bounds().Dx()/scale, src.Bounds().Dy()/scale
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	n := float64(scale * scale)

	workers := runtime.NumCPU()
	var wg sync.WaitGroup
	wg.Add(workers)
	for wi := 0; wi < workers; wi++ {
		go func(wi int) {
			defer wg.Done()
			for y := wi; y < h; y += workers {
				for x := 0; x < w; x++ {
					var r, g, b, a float64
					for sy := 0; sy < scale; sy++ {
						i := (y*scale+sy)*src.Stride + x*scale*4
						for sx := 0; sx < scale; sx++ {
							al := float64(src.Pix[i+3])
							r += float64(src.Pix[i]) * al
							g += float64(src.Pix[i+1]) * al
							b += float64(src.Pix[i+2]) * al
							a += al
							i += 4
						}
					}
					if a > 0 {
						o := y*dst.Stride + x*4
						dst.Pix[o] = uint8(r/a + 0.5)
						dst.Pix[o+1] = uint8(g/a + 0.5)
						dst.Pix[o+2] = uint8(b/a + 0.5)
						dst.Pix[o+3] = uint8(a/n + 0.5)
					}
				}
			}
		}(wi)
	}
	wg.Wait()
	return dst
}