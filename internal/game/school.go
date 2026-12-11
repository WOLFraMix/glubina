package game

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type SmallFish struct {
	x, y float64
}

type School struct {
	fishes []SmallFish
	vx, vy float64
}

func (g *Game) SpawnSchool() {
	// Спавним стаю сбоку экрана
	s := School{
		vx: (rand.Float64() - 0.5) * 2,
		vy: -0.5 - rand.Float64(),
	}

	startX := rand.Float64() * ScreenWidth
	startY := ScreenHeight + 50

	// Создаем 15-25 рыбок в стае
	count := 15 + rand.Intn(10)
	for i := 0; i < count; i++ {
		s.fishes = append(s.fishes, SmallFish{
			x: startX + (rand.Float64()-0.5)*60,
			y: startY + (rand.Float64()-0.5)*60,
		})
	}
	g.schools = append(g.schools, s)
}

func (g *Game) updateSchools() {
	for i := 0; i < len(g.schools); i++ {
		s := &g.schools[i]

		// Двигаем стаю
		for j := range s.fishes {
			s.fishes[j].x += s.vx
			s.fishes[j].y += s.vy
		}

		// Удаляем, если улетела
		if s.fishes[0].y < -100 || s.fishes[0].x < -100 || s.fishes[0].x > ScreenWidth+100 {
			g.schools = append(g.schools[:i], g.schools[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawSchools(screen *ebiten.Image) {
	for _, s := range g.schools {
		for _, f := range s.fishes {
			// Маленькие, едва заметные рыбки
			vector.FillCircle(screen, float32(f.x), float32(f.y), 2, color.RGBA{100, 150, 200, 100}, true)
		}
	}
}
