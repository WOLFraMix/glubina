package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func CreateLightImage() *ebiten.Image {
	size := 220 // Еще немного уменьшили
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				normDist := dist / center

				// Степень 6.0 делает свет очень быстро затухающим
				alpha := 1.0 - normDist
				alpha = math.Pow(alpha, 6.0)

				// Сильно снизили яркость (с 80 до 45), чтобы свет не слепил
				img.Set(x, y, color.RGBA{R: 255, G: 230, B: 180, A: uint8(alpha * 45)})
			}
		}
	}
	return img
}

func (g *Game) drawLight(screen *ebiten.Image) {
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		op.Blend = ebiten.BlendLighter

		op.GeoM.Translate(g.subX-110, g.subY-110) // size/2 = 110
		screen.DrawImage(g.lightImage, op)
	}
}
