package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Monster struct {
	x, y   float64
	vx, vy float64
	radius float32
	isLure bool
	shape  int // 0 - Круг (медуза), 1 - Вытянутый (угорь)
	scared bool
}

func (g *Game) SpawnMonster() {
	// Появляются СНИЗУ и плывут ВВЕРХ
	m := Monster{
		x:      rand.Float64() * ScreenWidth,
		y:      ScreenHeight + 50,
		vx:     (rand.Float64() - 0.5) * 0.5, // Медленное горизонтальное движение
		vy:     -0.5 - rand.Float64()*1.0,    // Медленный подъем вверх
		radius: 15 + rand.Float32()*20,
		isLure: rand.Float64() < 0.6,
		shape:  rand.Intn(2),
		scared: false,
	}
	g.monsters = append(g.monsters, m)
}

func (g *Game) updateMonsters() {
	for i := 0; i < len(g.monsters); i++ {
		m := &g.monsters[i]

		// Если монстр испугался, он уплывает быстрее
		speedMult := 1.0
		if m.scared {
			speedMult = 2.5
			m.vy = -2.0 // Уплывает наверх
		}

		m.y += m.vy * speedMult
		m.x += m.vx * speedMult

		// Реакция на свет
		if m.isLure && g.lightOn {
			dist := math.Hypot(m.x-g.subX, m.y-g.subY)
			if dist < 180 {
				m.scared = true
				if m.x < g.subX {
					m.vx -= 0.2
				} else {
					m.vx += 0.2
				}
			}
		} else {
			m.scared = false // Если свет выключен, успокаивается
		}

		// Удаление
		if m.y < -150 || m.x < -150 || m.x > ScreenWidth+150 {
			g.monsters = append(g.monsters[:i], g.monsters[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawMonsters(screen *ebiten.Image) {
	for _, m := range g.monsters {
		baseColor := color.RGBA{80, 20, 20, 200} // Темные
		if m.isLure {
			baseColor = color.RGBA{20, 60, 40, 200} // Светящиеся
		}
		if m.scared {
			baseColor = color.RGBA{100, 100, 100, 150} // Бледнеют от страха
		}

		if m.shape == 0 {
			// Круглый
			vector.DrawFilledCircle(screen, float32(m.x), float32(m.y), m.radius, baseColor, true)
		} else {
			// Вытянутый (Угорь) - рисуем овал через скейл
			// (Для простоты пока используем прямоугольник со скруглением)
			vector.FillRect(screen, float32(m.x-m.radius), float32(m.y-m.radius*2), m.radius*2, m.radius*4, baseColor, true)
		}

		// Приманка
		if m.isLure {
			lureColor := color.RGBA{100, 255, 150, 255}
			vector.DrawFilledCircle(screen, float32(m.x), float32(m.y)-m.radius, 5, lureColor, true)
		}
	}
}
