package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var vignetteImage *ebiten.Image

func CreateVignette() *ebiten.Image {
	img := ebiten.NewImage(ScreenWidth, ScreenHeight)
	// Рисуем черные края с прозрачным центром
	for y := 0; y < ScreenHeight; y++ {
		for x := 0; x < ScreenWidth; x++ {
			// Расстояние от центра (нормализованное)
			dx := (float64(x) - ScreenWidth/2) / (ScreenWidth / 2)
			dy := (float64(y) - ScreenHeight/2) / (ScreenHeight / 2)
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist > 0.6 { // Начинаем затемнение с 60% от центра
				alpha := (dist - 0.6) / 0.4
				if alpha > 1 {
					alpha = 1
				}
				// Степень для плавности
				alpha = math.Pow(alpha, 2.0)
				img.Set(x, y, color.RGBA{0, 0, 0, uint8(alpha * 150)})
			}
		}
	}
	return img
}

func (g *Game) drawEffects(screen *ebiten.Image) {
	// 1. Виньетка (всегда)
	if vignetteImage != nil {
		op := &ebiten.DrawImageOptions{}
		screen.DrawImage(vignetteImage, op)
	}

	// 2. Трещины (если HP < 30)
	if g.HP < 30 {
		crackColor := color.RGBA{150, 200, 255, 150} // Ледяной цвет трещин
		// Процедурно рисуем несколько линий от краев
		rand.Seed(42) // Фиксируем сид, чтобы трещины не мерцали каждый кадр
		for i := 0; i < 5; i++ {
			x1 := float32(rand.Intn(100))
			y1 := float32(rand.Intn(ScreenHeight))
			vector.StrokeLine(screen, x1, y1, x1+float32(rand.Intn(80)), y1+float32(rand.Intn(80)), 2, crackColor, true)
		}
	}
}
