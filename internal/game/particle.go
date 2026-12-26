package game

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	PartBubble = iota
	PartPlankton
	PartSnow
	PartSmoke
)

type Particle struct {
	x, y    float64
	vx, vy  float64
	speed   float64
	size    float32
	alpha   uint8
	layer   float64
	kind    int
	life    int
	maxLife int
}

func NewParticle() Particle {
	layer := 0.5 + rand.Float64()*1.0
	return Particle{
		x:     rand.Float64() * float64(ScreenWidth),
		y:     rand.Float64() * float64(ScreenHeight),
		speed: (0.2 + rand.Float64()*0.5) * layer,
		size:  float32(1+rand.Float64()*2.5) * float32(layer),
		alpha: uint8(20 + rand.Intn(80)/int(layer*2)),
		layer: layer,
		kind:  PartBubble,
	}
}

func NewPlankton() Particle {
	return Particle{
		x:     rand.Float64() * float64(ScreenWidth),
		y:     rand.Float64() * float64(ScreenHeight),
		vx:    (rand.Float64() - 0.5) * 0.3,
		vy:    0.1 + rand.Float64()*0.3,
		size:  float32(1.2 + rand.Float64()*1.5),
		alpha: uint8(90 + rand.Intn(110)),
		kind:  PartPlankton,
	}
}

func NewSnow() Particle {
	return Particle{
		x:     rand.Float64() * float64(ScreenWidth),
		y:     rand.Float64() * float64(ScreenHeight),
		vx:    (rand.Float64() - 0.5) * 0.2,
		vy:    0.2 + rand.Float64()*0.5,
		size:  float32(1 + rand.Float64()*2),
		alpha: uint8(60 + rand.Intn(90)),
		kind:  PartSnow,
	}
}

func NewSmoke(x, y float64) Particle {
	maxLife := 50 + rand.Intn(50)
	return Particle{
		x:       x + (rand.Float64()-0.5)*10,
		y:       y,
		vx:      (rand.Float64() - 0.5) * 0.4,
		vy:      -0.8 - rand.Float64()*1.2,
		size:    float32(3 + rand.Float64()*4),
		alpha:   200,
		kind:    PartSmoke,
		life:    maxLife,
		maxLife: maxLife,
	}
}

func (g *Game) updateParticles() {
	deep := g.scrollY/10 >= 700

	for i := 0; i < len(g.particles); i++ {
		p := &g.particles[i]
		switch p.kind {
		case PartBubble:
			p.y -= p.speed + g.descentSpeed*1.1
			if p.y < -10 {
				// В бездне часть пузырьков постепенно исчезает
				if deep && rand.Float64() < 0.5 {
					g.particles = append(g.particles[:i], g.particles[i+1:]...)
					i--
					continue
				}
				g.particles[i] = NewParticle()
				g.particles[i].y = float64(ScreenHeight) + 10
			}
		case PartPlankton:
			p.x += p.vx + float64(p.layer)*0.1
			p.y += p.vy - g.descentSpeed*0.9
			if p.y > float64(ScreenHeight)+10 {
				p.y = -10
				p.x = rand.Float64() * float64(ScreenWidth)
			} else if p.y < -10 {
				if deep {
					g.particles = append(g.particles[:i], g.particles[i+1:]...)
					i--
					continue
				}
				p.y = float64(ScreenHeight) + 10
				p.x = rand.Float64() * float64(ScreenWidth)
			}
		case PartSnow:
			p.x += p.vx
			p.y += p.vy - g.descentSpeed*0.8
			if p.y > float64(ScreenHeight)+10 {
				p.y = -10
				p.x = rand.Float64() * float64(ScreenWidth)
			} else if p.y < -10 {
				if deep {
					g.particles = append(g.particles[:i], g.particles[i+1:]...)
					i--
					continue
				}
				p.y = float64(ScreenHeight) + 10
				p.x = rand.Float64() * float64(ScreenWidth)
			}
		case PartSmoke:
			p.x += p.vx
			p.y += p.vy - g.descentSpeed*0.6
			p.vy *= 0.99
			p.life--
			if p.life <= 0 {
				g.particles = append(g.particles[:i], g.particles[i+1:]...)
				i--
			} else {
				p.alpha = uint8(float64(p.life) / float64(p.maxLife) * 200)
			}
		}
	}
}

func (g *Game) drawParticles(screen *ebiten.Image) {
	for _, p := range g.particles {
		var c color.RGBA
		switch p.kind {
		case PartBubble:
			c = color.RGBA{150, 220, 255, p.alpha}
		case PartPlankton:
			c = color.RGBA{130, 255, 190, p.alpha}
		case PartSnow:
			c = color.RGBA{200, 215, 230, p.alpha}
		case PartSmoke:
			c = color.RGBA{255, 90, 30, p.alpha}
		}
		vector.FillCircle(screen, float32(p.x), float32(p.y), p.size, c, true)
	}
}
