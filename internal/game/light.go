package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func CreateLightImage() *ebiten.Image {
	size := 360 // Радиус 180
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				normDist := dist / center
				// Плавное затухание
				a := math.Pow(1.0-normDist, 2.4)

				// Premultiplied RGB: яркость ядра и мягкое исчезновение к краям
				r := uint8(190 * a)
				g := uint8(150 * a)
				b := uint8(55 * a)

				img.Set(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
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
