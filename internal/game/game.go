package game

import (
	"fmt"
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
	iFrames      int // Кадры неуязвимости

	particles []Particle
	monsters  []Monster

	lightImage *ebiten.Image
}

func NewGame() *Game {
	g := &Game{
		state:      StateMenu,
		lightImage: CreateLightImage(),
	}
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
	g.iFrames = 0
	g.monsters = nil

	g.particles = nil
	for i := 0; i < 50; i++ {
		g.particles = append(g.particles, NewParticle())
	}
}

func (g *Game) Update() error {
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

	g.scrollY += 0.5
	g.updateSubmarine()
	g.updateParticles()
	g.updateMonsters()

	g.lightOn = ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	if rand.Float64() < 0.008 {
		g.SpawnMonster()
	}

	// Проверка на смерть
	if g.HP <= 0 {
		g.state = StateGameOver
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	switch g.state {
	case StateMenu:
		screen.Fill(color.RGBA{5, 10, 20, 255})
		ebitenutil.DebugPrintAt(screen, "=== THE DEPTH ===", ScreenWidth/2-60, ScreenHeight/2-50)
		ebitenutil.DebugPrintAt(screen, "Press SPACE to Start\n\nWASD - Move\nSHIFT - Light", ScreenWidth/2-60, ScreenHeight/2)
	case StatePlaying:
		g.drawPlaying(screen)
	case StateGameOver:
		screen.Fill(color.RGBA{30, 0, 0, 255})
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
	g.drawMonsters(screen)

	// Мерцание батискафа при неуязвимости
	if g.iFrames == 0 || (g.iFrames > 0 && g.iFrames%10 > 5) {
		g.drawSubmarine(screen)
	}

	g.drawLight(screen)
	g.drawHUD(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

// Заглушка для форматирования, чтобы не ругался компилятор, если fmt не используется
var _ = fmt.Sprintf
