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
	depth := g.scrollY / 10

	startX := -300.0
	vx := 0.6 + rand.Float64()*1.1
	if rand.Float64() < 0.5 {
		startX = float64(ScreenWidth) + 300
		vx = -vx
	}

	w := float32(380 + rand.Intn(240))
	h := float32(300 + rand.Intn(320))

	// В бездне (700+) дымка плотнее и шире
	if depth > 700 {
		w += 120
		h += 100
	}

	g.fogs = append(g.fogs, DarkFog{
		x:      startX,
		y:      rand.Float64() * float64(ScreenHeight),
		width:  w,
		height: h,
		vx:     vx,
		alpha:  210,
	})
}

func (g *Game) updateFogs() {
	for i := 0; i < len(g.fogs); i++ {
		f := &g.fogs[i]
		f.x += f.vx

		halfW := float64(f.width) / 2
		halfH := float64(f.height) / 2

		// Свет рассеивает дымку, если батискаф внутри неё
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
		c := color.RGBA{0, 0, 0, f.alpha}
		vector.FillCircle(screen, float32(f.x), float32(f.y), f.height/2, c, true)
		vector.FillCircle(screen, float32(f.x)+f.width/4, float32(f.y)-f.height/4, f.height/2, c, true)
		vector.FillCircle(screen, float32(f.x)-f.width/4, float32(f.y)+f.height/4, f.height/2, c, true)
		vector.FillCircle(screen, float32(f.x)+f.width/2, float32(f.y), f.height/2.5, c, true)
		vector.FillCircle(screen, float32(f.x)-f.width/2, float32(f.y), f.height/2.5, c, true)
	}
}
