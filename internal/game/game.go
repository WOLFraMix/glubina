package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	ScreenWidth  = 540
	ScreenHeight = 960
)

const (
	StateMenu = iota
	StatePlaying
	StateGameOver
)

type Game struct {
	state        int
	scrollY      float64
	subX, subY   float64
	subVX, subVY float64
	lightOn      bool
	lightOnTimer int // Таймер непрерывного горения света
	HP           int
	O2           float64
	iFrames      int

	sonarTimer    int
	sonarCooldown int
	sonarRadius   float64
	subSonarTimer int // Таймер подсветки самого батискафа

	particles []Particle
	monsters  []Monster
	items     []Item
	schools   []School
	fogs      []DarkFog
	walls     []Wall // Пещеры

	lightImage *ebiten.Image
}

func NewGame() *Game {
	vignetteImage = CreateVignette()
	g := &Game{
		state:      StateMenu,
		lightImage: CreateLightImage(),
	}
	InitAudio()
	g.Reset()
	return g
}

func (g *Game) Reset() {
	g.scrollY = 0
	g.subX = float64(ScreenWidth / 2)
	g.subY = float64(ScreenHeight / 3)
	g.subVX = 0
	g.subVY = 0
	g.HP = 100
	g.O2 = 100
	g.iFrames = 0
	g.lightOnTimer = 0
	g.sonarTimer = 0
	g.sonarCooldown = 0
	g.sonarRadius = 0
	g.subSonarTimer = 0
	g.monsters = nil
	g.items = nil
	g.schools = nil
	g.fogs = nil
	g.walls = nil

	g.particles = nil
	for i := 0; i < 60; i++ {
		g.particles = append(g.particles, NewParticle())
	}
}

func (g *Game) Update() error {
	g.updateParticles()

	switch g.state {
	case StateMenu:
		if ebiten.IsKeyPressed(ebiten.KeySpace) {
			g.Reset()
			g.state = StatePlaying
		}
	case StatePlaying:
		g.updatePlaying()
	case StateGameOver:
		if ebiten.IsKeyPressed(ebiten.KeySpace) {
			g.state = StateMenu
		}
	}
	return nil
}

func (g *Game) updatePlaying() {
	if g.iFrames > 0 {
		g.iFrames--
	}
	if g.sonarCooldown > 0 {
		g.sonarCooldown--
	}
	if g.subSonarTimer > 0 {
		g.subSonarTimer--
	}

	// Логика света и удильщика
	g.lightOn = ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if g.lightOn {
		g.lightOnTimer++
		// Спавним удильщика, если светим и его еще нет
		hasAngler := false
		for _, m := range g.monsters {
			if m.isAngler {
				hasAngler = true
				break
			}
		}
		if !hasAngler && g.lightOnTimer > 60 && rand.Float64() < 0.05 {
			// Удильщик появляется с края
			vx := 1.0
			x := -100.0
			if rand.Float64() < 0.5 {
				vx = -1.0
				x = float64(ScreenWidth) + 100
			}
			g.monsters = append(g.monsters, Monster{
				x: x, y: rand.Float64() * 400, vx: vx, vy: 0,
				radius: 50, isLure: true, shape: 2, isAngler: true,
			})
		}
	} else {
		g.lightOnTimer = 0 // Сброс таймера, если свет выключили
	}

	// Сонар
	if g.sonarTimer > 0 {
		g.sonarTimer--
		g.sonarRadius += 10.0

		// Если волна накрыла батискаф (начало волны), подсвечиваем его
		if g.sonarRadius < 50 && g.subSonarTimer == 0 {
			g.subSonarTimer = 120
		}

		for i := range g.monsters {
			m := &g.monsters[i]
			dist := math.Hypot(m.x-g.subX, m.y-g.subY)
			if math.Abs(dist-g.sonarRadius) < 40 {
				m.sonarHitTimer = 120
			}
		}
	}

	if ebiten.IsKeyPressed(ebiten.KeyE) && g.sonarCooldown == 0 {
		g.sonarTimer = 60
		g.sonarRadius = 40
		g.sonarCooldown = 240
	}

	g.O2 -= 0.03
	if g.O2 <= 0 {
		g.HP = 0
	}

	g.scrollY += 0.5
	g.updateSubmarine()
	g.updateMonsters()
	g.updateItems()
	g.updateSchools()
	g.updateFogs()
	g.updateWalls()

	depth := g.scrollY / 10

	// СПАВН
	monsterRate := 0.008
	itemRate := 0.0015
	if depth > 200 && depth < 500 {
		monsterRate = 0.015
	} else if depth >= 500 {
		monsterRate = 0.025
		itemRate = 0.001
	}

	if rand.Float64() < monsterRate {
		g.SpawnMonster()
	}
	if rand.Float64() < itemRate {
		g.SpawnItem()
	}
	if rand.Float64() < 0.005 {
		g.SpawnSchool()
	}

	// ТУМАН: теперь очень редкий (0.0005 вместо 0.004)
	if rand.Float64() < 0.0005 {
		g.SpawnFog()
	}

	// ПЕЩЕРЫ: появляются только после 500 метров
	if depth > 500 && rand.Float64() < 0.01 {
		g.SpawnWall()
	}

	if g.HP <= 0 {
		g.state = StateGameOver
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	switch g.state {
	case StateMenu:
		screen.Fill(color.RGBA{5, 10, 20, 255})
		g.drawParticles(screen)
		ebitenutil.DebugPrintAt(screen, "=== THE DEPTH ===", ScreenWidth/2-60, ScreenHeight/2-50)
		ebitenutil.DebugPrintAt(screen, "Press SPACE to Start\n\nWASD - Move\nSHIFT - Light\nE - Sonar", ScreenWidth/2-70, ScreenHeight/2)
	case StatePlaying:
		g.drawPlaying(screen)
	case StateGameOver:
		screen.Fill(color.RGBA{20, 0, 0, 255})
		g.drawParticles(screen)
		ebitenutil.DebugPrintAt(screen, "GAME OVER", ScreenWidth/2-30, ScreenHeight/2-50)
		ebitenutil.DebugPrintAt(screen, "Press SPACE to return to menu", ScreenWidth/2-80, ScreenHeight/2)
	}
}

func (g *Game) drawPlaying(screen *ebiten.Image) {
	depth := g.scrollY / 10

	if depth < 200 {
		screen.Fill(color.RGBA{10, 25, 50, 255})
	} else if depth < 500 {
		screen.Fill(color.RGBA{5, 10, 25, 255})
	} else {
		screen.Fill(color.RGBA{2, 0, 5, 255})
	}

	// 1. Мир (фон, частицы, стены, рыбы, предметы)
	g.drawParticles(screen)
	g.drawSchools(screen)
	g.drawWalls(screen) // Стены пещер
	g.drawItems(screen)
	g.drawMonsters(screen)

	// 2. Батискаф
	g.drawSubmarine(screen)

	// 3. Туман (скрывает рыбу и батискаф)
	g.drawFogs(screen)

	// 4. СВЕТ (рисуется ПОВЕРХ тумана, чтобы рассеивать его)
	g.drawLight(screen)

	// 5. Сонар (поверх всего)
	g.drawSonarOverlays(screen)

	// 6. Виньетка и HUD
	g.drawEffects(screen)
	g.drawHUD(screen)
}

func (g *Game) drawSonarOverlays(screen *ebiten.Image) {
	if g.sonarTimer > 0 {
		vector.StrokeCircle(screen, float32(g.subX), float32(g.subY), float32(g.sonarRadius), 2, color.RGBA{0, 255, 255, 100}, true)
	}

	// Контур батискафа от сонара
	if g.subSonarTimer > 0 {
		vector.StrokeCircle(screen, float32(g.subX), float32(g.subY), 45, 2, color.RGBA{0, 255, 255, 255}, true)
	}

	for _, m := range g.monsters {
		if m.sonarHitTimer > 0 {
			x := float32(m.x)
			y := float32(m.y)
			r := m.radius
			sonarColor := color.RGBA{0, 255, 255, 255}

			if m.isAngler {
				vector.StrokeCircle(screen, x, y, r, 3, sonarColor, true)
			} else if m.shape == 0 {
				vector.StrokeCircle(screen, x, y, r, 2, sonarColor, true)
			} else {
				vector.StrokeRect(screen, x-r/2, y-r*2, r, r*4, 2, sonarColor, true)
			}
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
