package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func CreateLightImage() *ebiten.Image {
	size := 300 // Радиус 150
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				normDist := dist / center

				// Очень плавное затухание к краям
				alpha := 1.0 - normDist
				alpha = math.Pow(alpha, 3.0)

				// ВАЖНО: Синий канал (B) равен 0. При BlendLighter это даст
				// красивый желто-оранжевый свет, а не белый.
				img.Set(x, y, color.RGBA{R: 255, G: 180, B: 0, A: uint8(alpha * 150)})
			}
		}
	}
	return img
}

func (g *Game) drawLight(screen *ebiten.Image) {
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		op.Blend = ebiten.BlendLighter
		op.GeoM.Translate(g.subX-150, g.subY-150)
		screen.DrawImage(g.lightImage, op)
	}
}
