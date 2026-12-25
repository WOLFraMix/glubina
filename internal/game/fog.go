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
	vx := 0.6 + rand.Float64()*0.9
	if rand.Float64() < 0.5 {
		startX = float64(ScreenWidth) + 300
		vx = -vx
	}

	w := float32(220 + rand.Intn(160))
	h := float32(180 + rand.Intn(180))
	alpha := uint8(75)

	if g.scrollY/10 > 700 {
		w += 40
		h += 40
		alpha = 90
	}

	g.fogs = append(g.fogs, DarkFog{
		x:      startX,
		y:      rand.Float64() * float64(ScreenHeight),
		width:  w,
		height: h,
		vx:     vx,
		alpha:  alpha,
	})
}

func (g *Game) updateFogs() {
	for i := 0; i < len(g.fogs); i++ {
		f := &g.fogs[i]
		f.x += f.vx

		halfW := float64(f.width) / 2
		halfH := float64(f.height) / 2

		if g.lightOn {
			if g.subX > f.x-halfW && g.subX < f.x+halfW &&
				g.subY > f.y-halfH && g.subY < f.y+halfH {
				if f.alpha > 5 {
					f.alpha -= 3
				}
			}
		}

		if f.x < -700 || f.x > float64(ScreenWidth)+700 || f.alpha <= 5 {
			g.fogs = append(g.fogs[:i], g.fogs[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawFogs(screen *ebiten.Image) {
	for _, f := range g.fogs {
		c := color.RGBA{0, 0, 5, f.alpha}
		// 3 круга вместо 5 — дымка полупрозрачная, а не сплошной чёрный экран
		vector.FillCircle(screen, float32(f.x), float32(f.y), f.height/2, c, true)
		vector.FillCircle(screen, float32(f.x)+f.width/4, float32(f.y)-f.height/4, f.height/2, c, true)
		vector.FillCircle(screen, float32(f.x)-f.width/4, float32(f.y)+f.height/4, f.height/2, c, true)
	}
}
