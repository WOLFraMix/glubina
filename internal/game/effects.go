package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var vignetteImage *ebiten.Image
var crackLines [][4]float32 // [x1, y1, x2, y2]

func CreateVignette() *ebiten.Image {
	img := ebiten.NewImage(ScreenWidth, ScreenHeight)
	for y := 0; y < ScreenHeight; y++ {
		for x := 0; x < ScreenWidth; x++ {
			dx := (float64(x) - ScreenWidth/2) / (ScreenWidth / 2)
			dy := (float64(y) - ScreenHeight/2) / (ScreenHeight / 2)
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist > 0.65 {
				alpha := (dist - 0.65) / 0.35
				if alpha > 1 {
					alpha = 1
				}
				alpha = math.Pow(alpha, 2.0)
				img.Set(x, y, color.RGBA{0, 0, 0, uint8(alpha * 140)})
			}
		}
	}
	return img
}

// Генерируем трещины ОДИН РАЗ с локальным генератором, чтобы не ломать rand игры
func CreateCracks() {
	r := rand.New(rand.NewSource(42))
	corners := [][2]float32{
		{0, 0}, {ScreenWidth, 0}, {0, ScreenHeight}, {ScreenWidth, ScreenHeight},
	}

	for _, c := range corners {
		cx, cy := c[0], c[1]
		// От каждого угла по 2-3 ветвящихся трещины
		for branch := 0; branch < 2; branch++ {
			x, y := cx, cy
			angle := math.Atan2(float64(ScreenHeight/2)-float64(cy), float64(ScreenWidth/2)-float64(cx))
			angle += (r.Float64() - 0.5) * 0.6

			for step := 0; step < 6; step++ {
				length := float32(30 + r.Intn(40))
				nx := x + float32(math.Cos(angle))*length
				ny := y + float32(math.Sin(angle))*length
				crackLines = append(crackLines, [4]float32{x, y, nx, ny})
				x, y = nx, ny
				angle += (r.Float64() - 0.5) * 0.7
			}
		}
	}
}

func (g *Game) drawEffects(screen *ebiten.Image) {
	if vignetteImage != nil {
		screen.DrawImage(vignetteImage, &ebiten.DrawImageOptions{})
	}

	// Трещины только при HP < 30, статичные, от углов
	if g.HP < 30 && len(crackLines) > 0 {
		intensity := float64(30-g.HP) / 30.0
		if intensity < 0.2 {
			intensity = 0.2
		}
		crackColor := color.RGBA{160, 210, 255, uint8(140 * intensity)}
		for _, l := range crackLines {
			vector.StrokeLine(screen, l[0], l[1], l[2], l[3], 2, crackColor, true)
		}
	}
}
