package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func CreateLightImage() *ebiten.Image {
	size := 600 // Огромная текстура для сильного рассеивания
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				normDist := dist / center // от 0 до 1

				// Делаем градиент очень пологим, чтобы свет "размывался"
				alpha := 1.0 - normDist
				alpha = math.Pow(alpha, 3.0)

				// Очень низкая непрозрачность самой текстуры (рассеянный свет)
				img.Set(x, y, color.RGBA{100, 200, 255, uint8(alpha * 60)})
			}
		}
	}
	return img
}

func (g *Game) drawLight(screen *ebiten.Image) {
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		op.Blend = ebiten.BlendLighter // Аддитивное смешивание

		// Центрируем 600x600 изображение на батискафе
		op.GeoM.Translate(g.subX-300, g.subY-300)

		// Накладываем
		screen.DrawImage(g.lightImage, op)
	}
}
