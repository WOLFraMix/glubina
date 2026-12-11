package game

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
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
	O2           float64 // Кислород (0-100)
	iFrames      int

	sonarTimer    int // Время действия сонара
	sonarCooldown int // Перезарядка

	particles []Particle
	monsters  []Monster
	items     []Item

	lightImage *ebiten.Image
}

func NewGame() *Game {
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
	g.monsters = nil
	g.items = nil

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
	if g.sonarTimer > 0 {
		g.sonarTimer--
	}
	if g.sonarCooldown > 0 {
		g.sonarCooldown--
	}

	// Тратим кислород
	g.O2 -= 0.03
	if g.O2 <= 0 {
		g.HP = 0 // Умираем от удушья
	}

	// Сонар (Кнопка E)
	if ebiten.IsKeyPressed(ebiten.KeyE) && g.sonarCooldown == 0 {
		g.sonarTimer = 90     // Светится 1.5 секунды
		g.sonarCooldown = 240 // Кулдаун 4 секунды
	}

	g.scrollY += 0.5
	g.updateSubmarine()
	g.updateMonsters()
	g.updateItems()

	g.lightOn = ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	// Спавн
	if rand.Float64() < 0.008 {
		g.SpawnMonster()
	}
	if rand.Float64() < 0.004 {
		g.SpawnItem()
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
	depth := g.scrollY / 100.0
	bgB := uint8(30 - depth)
	if bgB < 10 {
		bgB = 10
	}
	screen.Fill(color.RGBA{5, 10, bgB, 255})

	g.drawParticles(screen)
	g.drawItems(screen)
	g.drawMonsters(screen)
	g.drawSubmarine(screen)
	g.drawLight(screen)
	g.drawHUD(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
