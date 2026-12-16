package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func CreateLightImage() *ebiten.Image {
	size := 240 // Радиус 120
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				normDist := dist / center
				alpha := 1.0 - normDist
				alpha = math.Pow(alpha, 3.0)

				// NRGBA (не premultiplied) + низкая альфа (35)
				img.Set(x, y, color.NRGBA{R: 255, G: 210, B: 80, A: uint8(alpha * 35)})
			}
		}
	}
	return img
}

func (g *Game) drawLight(screen *ebiten.Image) {
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		op.Blend = ebiten.BlendLighter
		op.GeoM.Translate(g.subX-120, g.subY-120)
		screen.DrawImage(g.lightImage, op)
	}
}
