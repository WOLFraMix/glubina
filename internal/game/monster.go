package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Monster struct {
	x, y     float64
	vx, vy   float64
	radius   float32
	isLure   bool
	shape    int
	scared   bool
	isAngler bool // Новое поле: является ли рыба удильщиком
}

func (g *Game) SpawnMonster() {
	// 10% шанс заспавнить Удильщика вместо обычной рыбы
	if rand.Float64() < 0.1 {
		g.monsters = append(g.monsters, Monster{
			x:        rand.Float64() * ScreenWidth,
			y:        ScreenHeight + 100, // Появляется чуть ниже
			vx:       0,
			vy:       -0.1, // Очень медленно поднимается
			radius:   50,   // Огромный размер
			isLure:   true, // У него есть приманка
			shape:    2,    // Специальная форма для удильщика
			scared:   false,
			isAngler: true,
		})
		return
	}

	// Обычные рыбы
	randomSize := 5 + float32(math.Pow(rand.Float64(), 2))*35

	m := Monster{
		x:        rand.Float64() * ScreenWidth,
		y:        ScreenHeight + 50,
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

		speedMult := 1.0

		// --- ЛОГИКА УДИЛЬЩИКА ---
		if m.isAngler {
			// Если батискаф близко, удильщик резко бросается
			dist := math.Hypot(m.x-g.subX, m.y-g.subY)
			if dist < 250 && !m.scared {
				// Атака! Летит прямо на игрока
				angle := math.Atan2(g.subY-m.y, g.subX-m.x)
				m.vx = math.Cos(angle) * 4.0
				m.vy = math.Sin(angle) * 4.0
				m.scared = true // Используем флаг scared как "агрессия"
			} else if !m.scared {
				// Медленное парение
				m.y += m.vy
			}
		} else {
			// --- ЛОГИКА ОБЫЧНЫХ РЫБ ---
			if m.scared {
				speedMult = 2.0
				m.vy = -1.5
			}

			m.y += m.vy * speedMult
			m.x += m.vx * speedMult

			// Реакция на свет
			if m.isLure && g.lightOn && !m.isAngler {
				dist := math.Hypot(m.x-g.subX, m.y-g.subY)
				if dist < 100 {
					m.scared = true
					if m.x < g.subX {
						m.vx -= 0.1
					} else {
						m.vx += 0.1
					}
				}
			} else if !m.isAngler {
				m.scared = false
			}
		}

		// --- СТОЛКНОВЕНИЯ И ФИЗИКА ---
		dist := math.Hypot(m.x-g.subX, m.y-g.subY)
		if dist < float64(40+m.radius) {

			if g.iFrames <= 0 {
				// Урон зависит от размера (удильщик бьет очень больно)
				damage := int(m.radius/3) + 4
				if m.isAngler {
					damage = 50
				}

				g.HP -= damage
				g.iFrames = 45

				PlayHitSound()
			}

			// ФИЗИКА ОТТАЛКИВАНИЯ
			angle := math.Atan2(m.y-g.subY, m.x-g.subX)

			m.vx += math.Cos(angle) * 2.5
			m.vy += math.Sin(angle) * 2.5

			g.subVX -= math.Cos(angle) * 1.5
			g.subVY -= math.Sin(angle) * 1.5
		}

		// Удаление, если уплыли
		if m.y < -200 || m.x < -200 || m.x > ScreenWidth+200 {
			g.monsters = append(g.monsters[:i], g.monsters[i+1:]...)
			i--
		}
	}
}

// ПОЛНАЯ ФУНКЦИЯ ОТРИСОВКИ МОНСТРОВ
func (g *Game) drawMonsters(screen *ebiten.Image) {
	for _, m := range g.monsters {
		x := float32(m.x)
		y := float32(m.y)
		r := m.radius

		// 1. Если сонар активен, рисуем только контур
		if g.sonarTimer > 0 {
			sonarColor := color.RGBA{0, 255, 255, 255} // Неоновый голубой
			if m.isAngler {
				vector.StrokeCircle(screen, x, y, r, 3, sonarColor, true)
				vector.StrokeLine(screen, x, y-r, x+20, y-r-40, 2, sonarColor, true) // Контур стебля
			} else if m.shape == 0 {
				vector.StrokeCircle(screen, x, y, r, 2, sonarColor, true)
			} else {
				vector.StrokeRect(screen, x-r/2, y-r*2, r, r*4, 2, sonarColor, true)
			}
			continue
		}

		// 2. Обычная отрисовка
		baseColor := color.RGBA{80, 20, 20, 200}
		if m.isLure {
			baseColor = color.RGBA{20, 60, 40, 200}
		}
		if m.scared && !m.isAngler {
			baseColor = color.RGBA{100, 100, 100, 150}
		}

		if m.isAngler {
			// Рисуем Удильщика
			// Тело
			vector.FillCircle(screen, x, y, r, color.RGBA{30, 10, 10, 255}, true)
			// Пасть (зубы)
			vector.FillTriangle(screen, x-r*0.8, y-r*0.2, x+r*0.8, y-r*0.2, x, y+r*0.8, color.RGBA{60, 0, 0, 255}, true)
			// Стебель с приманкой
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
