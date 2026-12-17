package game

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type RockPoint struct {
	dy    float32 // Смещение вниз от верха скалы
	depth float32 // Насколько глубоко скала вдается в экран
}

type Wall struct {
	y        float64
	height   float32
	isLeft   bool
	points   []RockPoint
	maxDepth float32
	glowDots [][2]float32 // Светящиеся прожилки/точки на камне
}

func (g *Game) SpawnWall() {
	h := float32(240 + rand.Intn(160))
	maxD := float32(65 + rand.Intn(85)) // До 150px, проход всегда остается
	isLeft := rand.Float64() < 0.5

	points := []RockPoint{
		{dy: 0, depth: 0},
	}

	// 5-6 рваных зубцов на внутреннем крае
	teeth := 5 + rand.Intn(2)
	step := h / float32(teeth+1)
	for i := 1; i <= teeth; i++ {
		dy := float32(i) * step
		// Чередуем выступы и выемки
		factor := float32(0.55 + rand.Float64()*0.45)
		if i%2 == 0 {
			factor = float32(0.35 + rand.Float64()*0.3)
		}
		points = append(points, RockPoint{
			dy:    dy,
			depth: maxD * factor,
		})
	}
	points = append(points, RockPoint{dy: h, depth: 0})

	// Пара светящихся точек на породе
	var dots [][2]float32
	for i := 0; i < 3; i++ {
		dy := float32(40 + rand.Intn(int(h)-80))
		d := maxD * float32(0.25+rand.Float64()*0.4)
		dots = append(dots, [2]float32{d, dy})
	}

	g.walls = append(g.walls, Wall{
		y:        float64(ScreenHeight + 80),
		height:   h,
		isLeft:   isLeft,
		points:   points,
		maxDepth: maxD,
		glowDots: dots,
	})
}

// Интерполяция глубины выступа скалы на конкретной высоте Y
func (w *Wall) depthAt(y float64) float32 {
	localY := float32(y - w.y)
	if localY <= 0 || localY >= w.height {
		return 0
	}
	for i := 0; i < len(w.points)-1; i++ {
		p1 := w.points[i]
		p2 := w.points[i+1]
		if localY >= p1.dy && localY <= p2.dy {
			t := (localY - p1.dy) / (p2.dy - p1.dy)
			return p1.depth + t*(p2.depth-p1.depth)
		}
	}
	return 0
}

func (g *Game) updateWalls() {
	for i := 0; i < len(g.walls); i++ {
		w := &g.walls[i]
		w.y -= 1.8

		// Проверка столкновения по реальному зубчатому контуру
		if g.subY > w.y && g.subY < w.y+float64(w.height) {
			d := w.depthAt(g.subY)
			subRadius := float32(32)

			collided := false
			pushDir := float32(1)
			if w.isLeft {
				if float32(g.subX)-subRadius < d {
					collided = true
					pushDir = 1
				}
			} else {
				if float32(g.subX)+subRadius > float32(ScreenWidth)-d {
					collided = true
					pushDir = -1
				}
			}

			if collided {
				if g.iFrames <= 0 {
					g.HP -= 20
					g.iFrames = 60
					PlayHitSound()
				}
				g.subVX += float64(pushDir) * 0.8
			}
		}

		if w.y < -float64(w.height)-100 {
			g.walls = append(g.walls[:i], g.walls[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawWalls(screen *ebiten.Image) {
	for _, w := range g.walls {
		var p vector.Path
		yBase := float32(w.y)

		if w.isLeft {
			p.MoveTo(0, yBase)
			for _, pt := range w.points {
				p.LineTo(pt.depth, yBase+pt.dy)
			}
			p.LineTo(0, yBase+w.height)
		} else {
			p.MoveTo(ScreenWidth, yBase)
			for _, pt := range w.points {
				p.LineTo(ScreenWidth-pt.depth, yBase+pt.dy)
			}
			p.LineTo(ScreenWidth, yBase+w.height)
		}
		p.Close()

		// Заливка камня
		op := &vector.DrawPathOptions{}
		op.AntiAlias = true
		op.ColorScale.ScaleWithColor(color.RGBA{16, 18, 26, 255})
		vector.FillPath(screen, &p, nil, op)

		// Контур зубчатого края (двойной: тёмный + светлый ободок)
		for i := 0; i < len(w.points)-1; i++ {
			pt1 := w.points[i]
			pt2 := w.points[i+1]
			var x1, x2 float32
			if w.isLeft {
				x1, x2 = pt1.depth, pt2.depth
			} else {
				x1, x2 = ScreenWidth-pt1.depth, ScreenWidth-pt2.depth
			}
			vector.StrokeLine(screen, x1, yBase+pt1.dy, x2, yBase+pt2.dy, 4, color.RGBA{6, 7, 12, 255}, true)
			vector.StrokeLine(screen, x1, yBase+pt1.dy, x2, yBase+pt2.dy, 2, color.RGBA{45, 55, 75, 255}, true)
		}

		// Светящиеся минералы/точки на камне
		for _, dot := range w.glowDots {
			var gx float32
			if w.isLeft {
				gx = dot[0]
			} else {
				gx = ScreenWidth - dot[0]
			}
			vector.FillCircle(screen, gx, yBase+dot[1], 2.5, color.RGBA{70, 180, 190, 200}, true)
		}
	}
}
