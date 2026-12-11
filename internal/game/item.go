package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Item struct {
	x, y   float64
	radius float32
}

func (g *Game) SpawnItem() {
	g.items = append(g.items, Item{
		x:      rand.Float64() * ScreenWidth,
		y:      ScreenHeight + 50,
		radius: 15,
	})
}

func (g *Game) updateItems() {
	for i := 0; i < len(g.items); i++ {
		it := &g.items[i]
		it.y -= 1.0 // Медленно всплывает навстречу

		// Столкновение с батискафом
		dist := math.Hypot(it.x-g.subX, it.y-g.subY)
		if dist < float64(40+it.radius) {
			// Подбираем кислород
			g.O2 += 40
			if g.O2 > 100 {
				g.O2 = 100
			}

			// Удаляем предмет
			g.items = append(g.items[:i], g.items[i+1:]...)
			i--
			continue
		}

		if it.y < -50 {
			g.items = append(g.items[:i], g.items[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawItems(screen *ebiten.Image) {
	for _, it := range g.items {
		x := float32(it.x)
		y := float32(it.y)
		r := it.radius

		// Рисуем желтый баллон (основной корпус)
		vector.FillRect(screen, x-r/2, y-r, r, r*2, color.RGBA{255, 255, 50, 255}, true)
		// Рисуем крестик (медицинский символ)
		vector.FillRect(screen, x-r/2, y-r/2, r, r/4, color.RGBA{50, 50, 50, 255}, true)
		vector.FillRect(screen, x-r/4, y-r*0.75, r/4, r, color.RGBA{50, 50, 50, 255}, true)
	}
}
