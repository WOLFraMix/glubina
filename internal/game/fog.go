package game

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type DarkFog struct {
	x, y          float64
	width, height float32
	vx            float64
	alpha         uint8
}

func (g *Game) SpawnFog() {
	startX := -300.0
	vx := 0.5 + rand.Float64()*1.0
	if rand.Float64() < 0.5 {
		startX = float64(ScreenWidth) + 300
		vx = -vx
	}

	g.fogs = append(g.fogs, DarkFog{
		x:      startX,
		y:      rand.Float64() * float64(ScreenHeight),
		width:  float32(400 + rand.Intn(200)),
		height: float32(300 + rand.Intn(300)),
		vx:     vx,
		alpha:  200, // Более плотный туман
	})
}

func (g *Game) updateFogs() {
	for i := 0; i < len(g.fogs); i++ {
		f := &g.fogs[i]
		f.x += f.vx

		if f.x < -600 || f.x > float64(ScreenWidth)+600 {
			g.fogs = append(g.fogs[:i], g.fogs[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawFogs(screen *ebiten.Image) {
	for _, f := range g.fogs {
		c := color.RGBA{0, 0, 0, f.alpha}
		// Рисуем несколько кругов, чтобы получилось одно большое пятно
		vector.FillCircle(screen, float32(f.x), float32(f.y), f.height/2, c, true)
		vector.FillCircle(screen, float32(f.x)+f.width/4, float32(f.y)-f.height/4, f.height/2, c, true)
		vector.FillCircle(screen, float32(f.x)-f.width/4, float32(f.y)+f.height/4, f.height/2, c, true)
		vector.FillCircle(screen, float32(f.x)+f.width/2, float32(f.y), f.height/2.5, c, true)
		vector.FillCircle(screen, float32(f.x)-f.width/2, float32(f.y), f.height/2.5, c, true)
	}
}
