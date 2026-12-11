package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func CreateLightImage() *ebiten.Image {
	size := 200 // Компактный размер (радиус 100)
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				normDist := dist / center
				// Степень 7.0 делает свет очень узким и резко затухающим к краям
				alpha := 1.0 - normDist
				alpha = math.Pow(alpha, 7.0)

				// Очень мягкий, теплый свет. Яркость низкая (60 из 255).
				img.Set(x, y, color.RGBA{R: 255, G: 240, B: 200, A: uint8(alpha * 60)})
			}
		}
	}
	return img
}

func (g *Game) drawLight(screen *ebiten.Image) {
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		// Используем стандартное смешивание! (Без BlendLighter)
		// Свет будет мягко ложиться поверх темноты, не выжигая экран.

		op.GeoM.Translate(g.subX-100, g.subY-100)
		screen.DrawImage(g.lightImage, op)
	}
}
