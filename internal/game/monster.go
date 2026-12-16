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
	depth := g.scrollY / 10

	// Чем глубже — тем больше шанс зелёной (светящейся) рыбы
	greenChance := 0.45
	if depth > 200 && depth < 500 {
		greenChance = 0.65
	} else if depth >= 500 {
		greenChance = 0.85 // В бездне почти все зелёные, чтобы светом расчищать путь
	}

	randomSize := 5 + float32(math.Pow(rand.Float64(), 2))*35
	m := Monster{
		x:        rand.Float64() * float64(ScreenWidth),
		y:        float64(ScreenHeight + 50),
		vx:       (rand.Float64() - 0.5) * 0.3,
		vy:       -0.3 - rand.Float64()*0.7,
		radius:   randomSize,
		isLure:   rand.Float64() < greenChance,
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

		if m.isAngler {
			if g.lightOn {
				angle := math.Atan2(g.subY-m.y, g.subX-m.x)
				speed := 1.0
				if g.lightOnTimer > 120 {
					speed = 3.2
				}
				m.vx = math.Cos(angle) * speed
				m.vy = math.Sin(angle) * speed
				m.x += m.vx
				m.y += m.vy
			} else {
				// Уплывает вверх и вбок без света
				m.vy = -3.0
				m.y += m.vy
				m.x += m.vx * 0.5
			}
		} else {
			speedMult := 1.0
			if m.scared {
				speedMult = 2.2
				m.vy = -1.8
			}

			m.y += m.vy * speedMult
			m.x += m.vx * speedMult

			// Радиус страха 135 (подогнан под новый радиус света 120 + запас)
			if m.isLure && g.lightOn {
				dist := math.Hypot(m.x-g.subX, m.y-g.subY)
				if dist < 135 {
					m.scared = true
					if m.x < g.subX {
						m.vx -= 0.15
					} else {
						m.vx += 0.15
					}
				}
			} else {
				m.scared = false
			}
		}

		dist := math.Hypot(m.x-g.subX, m.y-g.subY)
		if dist < float64(35+m.radius) {
			if g.iFrames <= 0 {
				damage := int(m.radius/3) + 4
				if m.isAngler {
					damage = 45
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

		if m.y < -250 || m.x < -250 || m.x > float64(ScreenWidth)+250 {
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

		baseColor := color.RGBA{90, 25, 25, 220} // Красные (опасные)
		if m.isLure {
			baseColor = color.RGBA{20, 75, 45, 220} // Зелёные (пугаются света)
		}
		if m.scared && !m.isAngler {
			baseColor = color.RGBA{110, 110, 110, 160}
		}

		if m.isAngler {
			vector.FillCircle(screen, x, y, r, color.RGBA{35, 10, 10, 255}, true)
			var mouthPath vector.Path
			mouthPath.MoveTo(x-r*0.8, y-r*0.2)
			mouthPath.LineTo(x+r*0.8, y-r*0.2)
			mouthPath.LineTo(x, y+r*0.8)
			mouthPath.Close()
			drawOp := &vector.DrawPathOptions{}
			drawOp.AntiAlias = true
			drawOp.ColorScale.ScaleWithColor(color.RGBA{70, 0, 0, 255})
			vector.FillPath(screen, &mouthPath, nil, drawOp)

			vector.StrokeLine(screen, x, y-r, x+20, y-r-50, 2, color.RGBA{110, 110, 110, 255}, true)
			vector.FillCircle(screen, x+20, y-r-50, 8, color.RGBA{120, 255, 160, 255}, true)
		} else if m.shape == 0 {
			vector.FillCircle(screen, x, y, r, baseColor, true)
			if m.isLure {
				vector.FillCircle(screen, x, y-r, r*0.35, color.RGBA{120, 255, 160, 255}, true)
			}
		} else {
			vector.FillRect(screen, x-r/2, y-r*2, r, r*4, baseColor, true)
			if m.isLure {
				vector.FillCircle(screen, x, y-r*2-r*0.3, r*0.35, color.RGBA{120, 255, 160, 255}, true)
			}
		}
	}
}
