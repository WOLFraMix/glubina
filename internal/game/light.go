package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func CreateLightImage() *ebiten.Image {
	size := 400 // Радиус 200
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				normDist := dist / center

				// Плавное затухание: центр яркий, края очень прозрачные
				alpha := 1.0 - normDist
				alpha = math.Pow(alpha, 3.0)

				// Теплый желтоватый свет (как от галогеновой лампы)
				img.Set(x, y, color.RGBA{R: 255, G: 240, B: 180, A: uint8(alpha * 180)})
			}
		}
	}
	return img
}

func (g *Game) drawLight(screen *ebiten.Image) {
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		op.Blend = ebiten.BlendLighter

		// Центрируем 400x400 изображение на батискафе (вычитаем 200)
		op.GeoM.Translate(g.subX-200, g.subY-200)

		screen.DrawImage(g.lightImage, op)
	}
}
