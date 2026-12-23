package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

var texGodRay *ebiten.Image

func CreateLightImage() *ebiten.Image {
	size := 360
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				normDist := dist / center
				a := math.Pow(1.0-normDist, 2.4)

				r := uint8(190 * a)
				g := uint8(150 * a)
				b := uint8(55 * a)

				img.Set(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
			}
		}
	}
	return img
}

func CreateGodRayTexture() *ebiten.Image {
	w, h := 140, 620
	img := ebiten.NewImage(w, h)

	for y := 0; y < h; y++ {
		ny := float64(y) / float64(h)
		// Плавное затухание вниз: к ~60% высоты луча уже почти 0
		vAlpha := math.Pow(1.0-ny, 1.8)
		if vAlpha < 0 {
			vAlpha = 0
		}
		for x := 0; x < w; x++ {
			nx := (float64(x) - float64(w)/2) / (float64(w) / 2)
			hAlpha := math.Pow(math.Max(0, 1.0-math.Abs(nx)), 2.2)
			a := vAlpha * hAlpha
			if a > 0.001 {
				img.Set(x, y, color.NRGBA{R: 160, G: 210, B: 255, A: uint8(a * 60)})
			}
		}
	}
	return img
}

func (g *Game) drawLight(screen *ebiten.Image) {
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		op.Blend = ebiten.BlendLighter
		op.GeoM.Translate(g.subX-180, g.subY-180)
		screen.DrawImage(g.lightImage, op)
	}
}
