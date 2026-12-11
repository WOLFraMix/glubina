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
	shape  int
	scared bool
}

func (g *Game) SpawnMonster() {
	// МАЛЕНЬКИЕ РЫБЫ ПОЯВЛЯЮТСЯ ЧАЩЕ (возводим в квадрат для смещения к меньшим значениям)
	randomSize := 5 + float32(math.Pow(rand.Float64(), 2))*30 // От 5 до 35, но большинство ближе к 5-15

	m := Monster{
		x:      rand.Float64() * ScreenWidth,
		y:      ScreenHeight + 50,
		vx:     (rand.Float64() - 0.5) * 0.3,
		vy:     -0.3 - rand.Float64()*0.7, // Медленные
		radius: randomSize,
		isLure: rand.Float64() < 0.6,
		shape:  rand.Intn(2),
		scared: false,
	}
	g.monsters = append(g.monsters, m)
}

func (g *Game) updateMonsters() {
	for i := 0; i < len(g.monsters); i++ {
		m := &g.monsters[i]

		speedMult := 1.0
		if m.scared {
			speedMult = 2.5
			m.vy = -2.0
		}

		m.y += m.vy * speedMult
		m.x += m.vx * speedMult

		// Реакция на свет (учитываем новый радиус света)
		if m.isLure && g.lightOn {
			dist := math.Hypot(m.x-g.subX, m.y-g.subY)
			if dist < 150 { // Уменьшили радиус страха под новый свет
				m.scared = true
				if m.x < g.subX {
					m.vx -= 0.2
				} else {
					m.vx += 0.2
				}
			}
		} else {
			m.scared = false
		}

		if m.y < -150 || m.x < -150 || m.x > ScreenWidth+150 {
			g.monsters = append(g.monsters[:i], g.monsters[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawMonsters(screen *ebiten.Image) {
	for _, m := range g.monsters {
		baseColor := color.RGBA{80, 20, 20, 200}
		if m.isLure {
			baseColor = color.RGBA{20, 60, 40, 200}
		}
		if m.scared {
			baseColor = color.RGBA{100, 100, 100, 150}
		}

		x := float32(m.x)
		y := float32(m.y)
		r := m.radius

		if m.shape == 0 {
			// Круглый (Медуза)
			vector.FillCircle(screen, x, y, r, baseColor, true)
		} else {
			// Вытянутый (Угорь) - сделали его тоньше и аккуратнее
			vector.FillRect(screen, x-r/2, y-r*2, r, r*4, baseColor, true)
		}

		if m.isLure {
			lureColor := color.RGBA{100, 255, 150, 255}
			vector.FillCircle(screen, x, y-r, r*0.3, lureColor, true)
		}
	}
}
