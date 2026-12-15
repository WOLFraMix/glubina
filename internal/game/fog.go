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
		alpha:  200,
	})
}

func (g *Game) updateFogs() {
	for i := 0; i < len(g.fogs); i++ {
		f := &g.fogs[i]
		f.x += f.vx

		// ИСПРАВЛЕНО: приводим размеры к float64 для корректного сравнения
		halfW := float64(f.width) / 2
		halfH := float64(f.height) / 2

		// Если свет включен и батискаф внутри дымки
		if g.lightOn {
			if g.subX > f.x-halfW && g.subX < f.x+halfW &&
				g.subY > f.y-halfH && g.subY < f.y+halfH {
				if f.alpha > 5 {
					f.alpha -= 3 // Дымка рассеивается
				}
			}
		}

		// Удаляем, если ушла за экран или полностью рассеялась
		if f.x < -600 || f.x > float64(ScreenWidth)+600 || f.alpha <= 5 {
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
