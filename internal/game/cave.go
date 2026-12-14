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
	// Появляются либо слева, либо справа
	isLeft := rand.Float64() < 0.5
	wallWidth := float32(100 + rand.Intn(150))
	y := float64(ScreenHeight + 200)

	if isLeft {
		g.walls = append(g.walls, Wall{
			x:      -50, // Чуть за экраном
			y:      y,
			width:  wallWidth,
			height: float32(300 + rand.Intn(300)),
		})
	} else {
		g.walls = append(g.walls, Wall{
			x:      float64(ScreenWidth) - float64(wallWidth) + 50,
			y:      y,
			width:  wallWidth,
			height: float32(300 + rand.Intn(300)),
		})
	}
}

func (g *Game) updateWalls() {
	for i := 0; i < len(g.walls); i++ {
		w := &g.walls[i]
		w.y -= 2.0 // Плывут навстречу

		// Столкновение
		if g.iFrames <= 0 {
			cx := float32(g.subX)
			cy := float32(g.subY)
			subRadius := float32(40)

			if cx+subRadius > float32(w.x) && cx-subRadius < float32(w.x)+w.width &&
				cy+subRadius > float32(w.y) && cy-subRadius < float32(w.y)+w.height {

				g.HP -= 25
				g.iFrames = 60
				PlayHitSound()

				// Отталкиваем игрока от стены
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
		vector.FillRect(screen, float32(w.x), float32(w.y), w.width, w.height, color.RGBA{15, 15, 20, 255}, true)
	}
}
