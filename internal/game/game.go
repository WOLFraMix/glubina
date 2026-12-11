package game

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	ScreenWidth  = 540
	ScreenHeight = 960
)

type Game struct {
	scrollY      float64
	subX, subY   float64
	subVX, subVY float64
	lightOn      bool

	particles []Particle
	monsters  []Monster

	lightImage *ebiten.Image
}

func NewGame() *Game {
	g := &Game{
		subX:       float64(ScreenWidth / 2),
		subY:       float64(ScreenHeight / 3),
		lightImage: CreateLightImage(),
	}

	for i := 0; i < 50; i++ {
		g.particles = append(g.particles, NewParticle())
	}

	return g
}

func (g *Game) Update() error {
	g.scrollY += 0.5 // Медленное погружение

	g.updateSubmarine()
	g.updateParticles()
	g.updateMonsters()

	g.lightOn = ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	if rand.Float64() < 0.005 { // Спавним реже
		g.SpawnMonster()
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Фон темнеет
	depth := g.scrollY / 100.0
	bgB := uint8(30 - depth)
	if bgB < 10 {
		bgB = 10
	}
	screen.Fill(color.RGBA{5, 10, bgB, 255})

	// Все сущности
	g.drawParticles(screen)
	g.drawMonsters(screen)
	g.drawSubmarine(screen)
	g.drawLight(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
