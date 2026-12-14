package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Monster struct {
	x, y          float64
	vx, vy        float64
	radius        float32
	isLure        bool
	shape         int
	scared        bool
	isAngler      bool
	sonarHitTimer int
}

func (g *Game) SpawnMonster() {
	randomSize := 5 + float32(math.Pow(rand.Float64(), 2))*35
	m := Monster{
		x:        rand.Float64() * float64(ScreenWidth),
		y:        float64(ScreenHeight + 50),
		vx:       (rand.Float64() - 0.5) * 0.3,
		vy:       -0.3 - rand.Float64()*0.7,
		radius:   randomSize,
		isLure:   rand.Float64() < 0.5,
		shape:    rand.Intn(2),
		scared:   false,
		isAngler: false,
	}
	g.monsters = append(g.monsters, m)
}

func (g *Game) updateMonsters() {
	for i := 0; i < len(g.monsters); i++ {
		m := &g.monsters[i]

		if m.sonarHitTimer > 0 {
			m.sonarHitTimer--
		}

		// --- ЛОГИКА УДИЛЬЩИКА ---
		if m.isAngler {
			if g.lightOn {
				// Если свет горит, удильщик медленно плывет к игроку
				angle := math.Atan2(g.subY-m.y, g.subX-m.x)
				speed := 1.0

				// Если свет горит больше 2 секунд (120 кадров), он ускоряется (агрессия)
				if g.lightOnTimer > 120 {
					speed = 3.5
				}

				m.vx = math.Cos(angle) * speed
				m.vy = math.Sin(angle) * speed
				m.x += m.vx
				m.y += m.vy
			} else {
				// Если свет выключен, он теряет цель и просто дрейфует
				m.x += m.vx * 0.2
				m.y += m.vy * 0.2
			}
		} else {
			// --- ОБЫЧНЫЕ РЫБЫ ---
			speedMult := 1.0
			if m.scared {
				speedMult = 2.0
				m.vy = -1.5
			}

			m.y += m.vy * speedMult
			m.x += m.vx * speedMult

			// РАДИУС СТРАХА ТЕПЕРЬ 150 (как радиус света)
			if m.isLure && g.lightOn {
				dist := math.Hypot(m.x-g.subX, m.y-g.subY)
				if dist < 150 {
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
		}

		// Столкновения (для всех)
		dist := math.Hypot(m.x-g.subX, m.y-g.subY)
		if dist < float64(40+m.radius) {
			if g.iFrames <= 0 {
				damage := int(m.radius/3) + 4
				if m.isAngler {
					damage = 50
				}
				g.HP -= damage
				g.iFrames = 45
				PlayHitSound()
			}

			angle := math.Atan2(m.y-g.subY, m.x-g.subX)
			m.vx += math.Cos(angle) * 2.5
			m.vy += math.Sin(angle) * 2.5
			g.subVX -= math.Cos(angle) * 1.5
			g.subVY -= math.Sin(angle) * 1.5
		}

		// Удаление (удильщик не удаляется, пока не уйдет далеко)
		if m.y < -300 || m.x < -300 || m.x > float64(ScreenWidth)+300 {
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

		baseColor := color.RGBA{80, 20, 20, 200}
		if m.isLure {
			baseColor = color.RGBA{20, 60, 40, 200}
		}
		if m.scared && !m.isAngler {
			baseColor = color.RGBA{100, 100, 100, 150}
		}

		if m.isAngler {
			vector.FillCircle(screen, x, y, r, color.RGBA{30, 10, 10, 255}, true)
			var mouthPath vector.Path
			mouthPath.MoveTo(x-r*0.8, y-r*0.2)
			mouthPath.LineTo(x+r*0.8, y-r*0.2)
			mouthPath.LineTo(x, y+r*0.8)
			mouthPath.Close()
			drawOp := &vector.DrawPathOptions{}
			drawOp.AntiAlias = true
			drawOp.ColorScale.ScaleWithColor(color.RGBA{60, 0, 0, 255})
			vector.FillPath(screen, &mouthPath, nil, drawOp)

			vector.StrokeLine(screen, x, y-r, x+20, y-r-50, 2, color.RGBA{100, 100, 100, 255}, true)
			vector.FillCircle(screen, x+20, y-r-50, 8, color.RGBA{100, 255, 150, 255}, true)
		} else if m.shape == 0 {
			vector.FillCircle(screen, x, y, r, baseColor, true)
			if m.isLure {
				vector.FillCircle(screen, x, y-r, r*0.3, color.RGBA{100, 255, 150, 255}, true)
			}
		} else {
			vector.FillRect(screen, x-r/2, y-r*2, r, r*4, baseColor, true)
			if m.isLure {
				vector.FillCircle(screen, x, y-r*2-r*0.3, r*0.3, color.RGBA{100, 255, 150, 255}, true)
			}
		}
	}
}
