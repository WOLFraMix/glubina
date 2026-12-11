package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func CreateLightImage() *ebiten.Image {
	size := 250 // Уменьшили радиус (было 400)
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				normDist := dist / center

				// Степень 5.0 делает свет очень быстро затухающим к краям
				alpha := 1.0 - normDist
				alpha = math.Pow(alpha, 5.0)

				// Снизили максимальную яркость до 80 (вместо 180)
				// Цвет сделали чуть более желтым и теплым
				img.Set(x, y, color.RGBA{R: 255, G: 230, B: 160, A: uint8(alpha * 80)})
			}
		}
	}
	return img
}

func (g *Game) drawLight(screen *ebiten.Image) {
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		op.Blend = ebiten.BlendLighter

		// Центрируем 250x250 изображение
		op.GeoM.Translate(g.subX-125, g.subY-125)

		screen.DrawImage(g.lightImage, op)
	}
}
