package game

import (
	"image/color"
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
	HP           int
	O2           float64
	iFrames      int

	sonarTimer    int
	sonarCooldown int
	sonarRadius   float64 // Радиус расходящейся волны

	particles []Particle
	monsters  []Monster
	items     []Item
	schools   []School
	fogs      []DarkFog // Тёмная дымка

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
	g.sonarTimer = 0
	g.sonarCooldown = 0
	g.sonarRadius = 0
	g.monsters = nil
	g.items = nil
	g.schools = nil
	g.fogs = nil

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

	// Логика сонара
	if g.sonarTimer > 0 {
		g.sonarTimer--
		g.sonarRadius += 8.0 // Волна расходится
	}
	if g.sonarCooldown > 0 {
		g.sonarCooldown--
	}

	g.O2 -= 0.03
	if g.O2 <= 0 {
		g.HP = 0
	}

	if ebiten.IsKeyPressed(ebiten.KeyE) && g.sonarCooldown == 0 {
		g.sonarTimer = 60  // Волна живет 1 секунду
		g.sonarRadius = 40 // Начинается от батискафа
		g.sonarCooldown = 240
	}

	g.scrollY += 0.5
	g.updateSubmarine()
	g.updateMonsters()
	g.updateItems()
	g.updateSchools()
	g.updateFogs()

	g.lightOn = ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	depth := g.scrollY / 10
	monsterRate := 0.008
	itemRate := 0.0015 // БАЛЛОНЫ СТАЛИ РЕЖЕ

	if depth > 200 && depth < 500 {
		monsterRate = 0.015
	} else if depth >= 500 {
		monsterRate = 0.025
		itemRate = 0.001 // В бездне еще реже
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

	// Спавн тумана
	if rand.Float64() < 0.003 {
		g.SpawnFog()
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

	g.drawParticles(screen)
	g.drawSchools(screen)
	g.drawItems(screen)
	g.drawMonsters(screen)

	// ТУМАН РИСУЕТСЯ ПОВЕРХ МОНСТРОВ, ЧТОБЫ СКРЫВАТЬ ИХ
	g.drawFogs(screen)

	g.drawSubmarine(screen)
	g.drawLight(screen)

	// Рисуем волну сонара (видимое кольцо)
	if g.sonarTimer > 0 {
		vector.StrokeCircle(screen, float32(g.subX), float32(g.subY), float32(g.sonarRadius), 2, color.RGBA{0, 255, 255, 150}, true)
	}

	g.drawEffects(screen)
	g.drawHUD(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
