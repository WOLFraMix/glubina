package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func CreateLightImage() *ebiten.Image {
	size := 300
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				normDist := dist / center

				// Очень крутое затухание
				alpha := 1.0 - normDist
				alpha = math.Pow(alpha, 4.0)

				// Убрали BlendLighter, оставили просто мягкий полупрозрачный свет
				img.Set(x, y, color.RGBA{R: 255, G: 240, B: 200, A: uint8(alpha * 45)})
			}
		}
	}
	return img
}

func (g *Game) drawLight(screen *ebiten.Image) {
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		// НИКАКОГО BlendLighter. Просто рисуем картинку.
		op.GeoM.Translate(g.subX-150, g.subY-150)
		screen.DrawImage(g.lightImage, op)
	}
}
