package game

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Particle struct {
	x, y  float64
	speed float64
	size  float32
	alpha uint8
	layer float64 // Новое поле: слой (глубина)
}

func NewParticle() Particle {
	// Слой от 0.5 (далеко) до 1.5 (близко)
	layer := 0.5 + rand.Float64()*1.0
	return Particle{
		x:     rand.Float64() * ScreenWidth,
		y:     rand.Float64() * ScreenHeight,
		speed: (0.2 + rand.Float64()*0.5) * layer,
		size:  float32(1+rand.Float64()*2.5) * float32(layer),
		alpha: uint8(20 + rand.Intn(80)/int(layer*2)), // Дальние более прозрачные
		layer: layer,
	}
}

func (g *Game) updateParticles() {
	for i := range g.particles {
		g.particles[i].y -= g.particles[i].speed
		if g.particles[i].y < -10 {
			g.particles[i] = NewParticle()
			g.particles[i].y = ScreenHeight + 10
		}
	}
}

func (g *Game) drawParticles(screen *ebiten.Image) {
	for _, p := range g.particles {
		c := color.RGBA{150, 220, 255, p.alpha}
		vector.FillCircle(screen, float32(p.x), float32(p.y), p.size, c, true)
	}
}
