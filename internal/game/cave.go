package game

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Wall struct {
	x, y          float64
	width, height float32
}

func (g *Game) SpawnWall() {
	// Ширина максимум 170 (из 540) — всегда остается проход минимум 370px
	wallWidth := float32(80 + rand.Intn(90))
	wallHeight := float32(220 + rand.Intn(160))
	y := float64(ScreenHeight + 100)

	isLeft := rand.Float64() < 0.5
	if isLeft {
		g.walls = append(g.walls, Wall{
			x:      0,
			y:      y,
			width:  wallWidth,
			height: wallHeight,
		})
	} else {
		g.walls = append(g.walls, Wall{
			x:      float64(ScreenWidth) - float64(wallWidth),
			y:      y,
			width:  wallWidth,
			height: wallHeight,
		})
	}
}

func (g *Game) updateWalls() {
	for i := 0; i < len(g.walls); i++ {
		w := &g.walls[i]
		w.y -= 1.8

		if g.iFrames <= 0 {
			cx := float32(g.subX)
			cy := float32(g.subY)
			subRadius := float32(35)

			if cx+subRadius > float32(w.x) && cx-subRadius < float32(w.x)+w.width &&
				cy+subRadius > float32(w.y) && cy-subRadius < float32(w.y)+w.height {

				g.HP -= 20
				g.iFrames = 60
				PlayHitSound()

				// Отталкиваем от стены в сторону прохода
				if cx < float32(w.x)+w.width/2 {
					g.subVX -= 4.0
				} else {
					g.subVX += 4.0
				}
			}
		}

		if w.y < -400 {
			g.walls = append(g.walls[:i], g.walls[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawWalls(screen *ebiten.Image) {
	for _, w := range g.walls {
		vector.FillRect(screen, float32(w.x), float32(w.y), w.width, w.height, color.RGBA{15, 15, 22, 255}, true)
		// Контур скалы чуть светлее, чтобы было видно границу даже в темноте
		vector.StrokeRect(screen, float32(w.x), float32(w.y), w.width, w.height, 2, color.RGBA{35, 35, 45, 255}, true)
	}
}
