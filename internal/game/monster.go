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
	randomSize := 5 + float32(math.Pow(rand.Float64(), 2))*30

	m := Monster{
		x:      rand.Float64() * ScreenWidth,
		y:      ScreenHeight + 50,
		vx:     (rand.Float64() - 0.5) * 0.3,
		vy:     -0.3 - rand.Float64()*0.7,
		radius: randomSize,
		isLure: rand.Float64() < 0.5, // 50 на 50 опасных и безопасных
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

		// Реакция на свет (радиус страха 100, так как свет теперь меньше)
		if m.isLure && g.lightOn {
			dist := math.Hypot(m.x-g.subX, m.y-g.subY)
			if dist < 100 {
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

		// --- СТОЛКНОВЕНИЯ ---
		// Батискаф имеет радиус примерно 40
		if g.iFrames <= 0 {
			dist := math.Hypot(m.x-g.subX, m.y-g.subY)
			// Если опасная рыба (!isLure) коснулась батискафа
			if !m.isLure && dist < float64(40+m.radius) {
				g.HP -= 20
				g.iFrames = 60 // Неуязвимость на 1 секунду (60 кадров)

				// Отталкиваем батискаф от рыбы
				if g.subY > m.y {
					g.subVY += 2.0
				} else {
					g.subVY -= 2.0
				}
			}
		}

		if m.y < -150 || m.x < -150 || m.x > ScreenWidth+150 {
			g.monsters = append(g.monsters[:i], g.monsters[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawMonsters(screen *ebiten.Image) {
	for _, m := range g.monsters {
		baseColor := color.RGBA{80, 20, 20, 200} // Опасные (темные)
		if m.isLure {
			baseColor = color.RGBA{20, 60, 40, 200} // Безопасные (светящиеся)
		}
		if m.scared {
			baseColor = color.RGBA{100, 100, 100, 150}
		}

		x := float32(m.x)
		y := float32(m.y)
		r := m.radius

		if m.shape == 0 {
			vector.FillCircle(screen, x, y, r, baseColor, true)
		} else {
			vector.FillRect(screen, x-r/2, y-r*2, r, r*4, baseColor, true)
		}

		if m.isLure {
			lureColor := color.RGBA{100, 255, 150, 255}
			vector.FillCircle(screen, x, y-r, r*0.3, lureColor, true)
		}
	}
}
