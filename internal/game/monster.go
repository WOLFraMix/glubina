package game

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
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

	greenChance := 0.45
	if depth > 200 && depth < 500 {
		greenChance = 0.65
	} else if depth >= 500 {
		greenChance = 0.85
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

			if m.isLure && g.lightOn {
				dist := math.Hypot(m.x-g.subX, m.y-g.subY)
				if dist < 165 {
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

		// Коллизия: для угря учитываем вытянутую форму
		collided := false
		if m.shape == 1 && !m.isAngler {
			// Угорь: полуширина ~0.5r, полувысота ~1.9r
			dx := math.Abs(m.x-g.subX) / (float64(m.radius)*0.55 + 32)
			dy := math.Abs(m.y-g.subY) / (float64(m.radius)*1.9 + 32)
			if dx*dx+dy*dy < 1.0 {
				collided = true
			}
		} else {
			dist := math.Hypot(m.x-g.subX, m.y-g.subY)
			if dist < float64(35+m.radius) {
				collided = true
			}
		}

		if collided {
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

		if m.y < -300 || m.x < -300 || m.x > float64(ScreenWidth)+300 {
			g.monsters = append(g.monsters[:i], g.monsters[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawMonsters(screen *ebiten.Image) {
	for _, m := range g.monsters {
		x := float64(m.x)
		y := float64(m.y)
		r := m.radius

		if m.isAngler {
			if texAngler != nil {
				op := &ebiten.DrawImageOptions{}
				scale := float64(r) / 52.0
				op.GeoM.Scale(scale, scale)
				// В текстуре тело в (100, 118)
				op.GeoM.Translate(x-100*scale, y-118*scale)
				if g.lightOn && g.lightOnTimer > 120 {
					op.ColorScale.Scale(1.2, 0.95, 0.95, 1.0)
				}
				screen.DrawImage(texAngler, op)
			}
			continue
		}

		var tex *ebiten.Image
		if m.shape == 0 {
			if m.isLure {
				tex = texFishLureCircle
			} else {
				tex = texFishDarkCircle
			}
		} else {
			if m.isLure {
				tex = texFishLureEel
			} else {
				tex = texFishDarkEel
			}
		}
		if tex == nil {
			continue
		}

		op := &ebiten.DrawImageOptions{}
		if m.shape == 0 {
			// Круглая: 128x128, центр (64,64), радиус тела 36
			scale := float64(r) / 36.0
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(x-64*scale, y-64*scale)
		} else {
			// Угорь: 80x240, центр (40,120), длина тела 180 => 4*r
			scale := float64(r) * 4.0 / 180.0
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(x-40*scale, y-120*scale)
		}

		if m.scared {
			op.ColorScale.Scale(0.75, 0.8, 0.85, 0.65)
		}

		screen.DrawImage(tex, op)
	}
}
