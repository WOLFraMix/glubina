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
	// Размеры: маленькие чаще, большие реже
	randomSize := 5 + float32(math.Pow(rand.Float64(), 2))*35

	m := Monster{
		x:      rand.Float64() * ScreenWidth,
		y:      ScreenHeight + 50,
		vx:     (rand.Float64() - 0.5) * 0.3,
		vy:     -0.3 - rand.Float64()*0.7,
		radius: randomSize,
		isLure: rand.Float64() < 0.5,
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
			speedMult = 2.0
			m.vy = -1.5 // Уплывают вверх
		}

		m.y += m.vy * speedMult
		m.x += m.vx * speedMult

		// Реакция на свет
		if m.isLure && g.lightOn {
			dist := math.Hypot(m.x-g.subX, m.y-g.subY)
			if dist < 100 {
				m.scared = true
				if m.x < g.subX {
					m.vx -= 0.1
				} else {
					m.vx += 0.1
				}
			}
		} else {
			m.scared = false
		}

		// --- СТОЛКНОВЕНИЯ И ФИЗИКА ---
		dist := math.Hypot(m.x-g.subX, m.y-g.subY)
		// Радиус батискафа ~40
		if dist < float64(40+m.radius) {

			// Кулдаун урона, чтобы не убило за 1 кадр
			if g.iFrames <= 0 {
				// Урон зависит от размера рыбы (от 4 до 15)
				damage := int(m.radius/3) + 4
				g.HP -= damage
				g.iFrames = 45 // 0.75 секунды неуязвимости (без мерцания)

				// Звук удара
				PlayHitSound()
			}

			// ФИЗИКА ОТТАЛКИВАНИЯ
			// Угол от батискафа к рыбе
			angle := math.Atan2(m.y-g.subY, m.x-g.subX)

			// Рыбу отталкивает сильнее
			m.vx += math.Cos(angle) * 2.5
			m.vy += math.Sin(angle) * 2.5

			// Батискаф тоже отлетает (но меньше, он тяжелее)
			g.subVX -= math.Cos(angle) * 1.5
			g.subVY -= math.Sin(angle) * 1.5
		}

		if m.y < -150 || m.x < -150 || m.x > ScreenWidth+150 {
			g.monsters = append(g.monsters[:i], g.monsters[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawMonsters(screen *ebiten.Image) {
	for _, m := range g.monsters {
		x := float32(m.x)
		y := float32(m.y)
		r := m.radius

		// Если сонар активен, рисуем контур
		if g.sonarTimer > 0 {
			sonarColor := color.RGBA{0, 255, 255, 255} // Неоновый голубой
			vector.StrokeCircle(screen, x, y, r, 2, sonarColor, true)
			if m.shape == 1 {
				vector.StrokeRect(screen, x-r/2, y-r*2, r, r*4, 2, sonarColor, true)
			}
			continue // Не рисуем обычный цвет, только контур
		}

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
