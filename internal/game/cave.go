package game

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type RockPoint struct {
	dy    float32
	depth float32
}

type Wall struct {
	y        float64
	height   float32
	isLeft   bool
	points   []RockPoint
	maxDepth float32
	seed     int64
}

func (g *Game) SpawnWall() {
	h := float32(240 + rand.Intn(160))
	maxD := float32(65 + rand.Intn(85))
	isLeft := rand.Float64() < 0.5

	points := []RockPoint{
		{dy: 0, depth: 0},
	}

	teeth := 5 + rand.Intn(2)
	step := h / float32(teeth+1)
	for i := 1; i <= teeth; i++ {
		dy := float32(i) * step
		factor := float32(0.55 + rand.Float64()*0.45)
		if i%2 == 0 {
			factor = float32(0.30 + rand.Float64()*0.30)
		}
		points = append(points, RockPoint{
			dy:    dy,
			depth: maxD * factor,
		})
	}
	points = append(points, RockPoint{dy: h, depth: 0})

	g.walls = append(g.walls, Wall{
		y:        float64(ScreenHeight + 80),
		height:   h,
		isLeft:   isLeft,
		points:   points,
		maxDepth: maxD,
		seed:     rand.Int63(),
	})
}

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

// Вспомогательная функция для построения полигона скалы с заданным масштабом глубины
func buildRockPath(w Wall, yBase float32, depthScale float32) vector.Path {
	var p vector.Path
	if w.isLeft {
		p.MoveTo(0, yBase)
		for _, pt := range w.points {
			p.LineTo(pt.depth*depthScale, yBase+pt.dy)
		}
		p.LineTo(0, yBase+w.height)
	} else {
		p.MoveTo(float32(ScreenWidth), yBase)
		for _, pt := range w.points {
			p.LineTo(float32(ScreenWidth)-pt.depth*depthScale, yBase+pt.dy)
		}
		p.LineTo(float32(ScreenWidth), yBase+w.height)
	}
	p.Close()
	return p
}

func (g *Game) drawWalls(screen *ebiten.Image) {
	for _, w := range g.walls {
		yBase := float32(w.y)

		// 1. Тёмная внешняя окантовка (чтобы силуэт отделялся от чёрного фона)
		outer := buildRockPath(w, yBase, 1.04)
		opOuter := &vector.DrawPathOptions{AntiAlias: true}
		opOuter.ColorScale.ScaleWithColor(color.RGBA{55, 72, 98, 255})
		vector.FillPath(screen, &outer, nil, opOuter)

		// 2. Основное тело скалы
		body := buildRockPath(w, yBase, 1.0)
		opBody := &vector.DrawPathOptions{AntiAlias: true}
		opBody.ColorScale.ScaleWithColor(color.RGBA{18, 23, 34, 255})
		vector.FillPath(screen, &body, nil, opBody)

		// 3. Внутренний слой породы (глубже к стене) — создаёт грани и объём
		midLayer := buildRockPath(w, yBase, 0.68)
		opMid := &vector.DrawPathOptions{AntiAlias: true}
		opMid.ColorScale.ScaleWithColor(color.RGBA{11, 14, 22, 255})
		vector.FillPath(screen, &midLayer, nil, opMid)

		// 4. Глубокое ядро скалы
		coreLayer := buildRockPath(w, yBase, 0.32)
		opCore := &vector.DrawPathOptions{AntiAlias: true}
		opCore.ColorScale.ScaleWithColor(color.RGBA{5, 7, 12, 255})
		vector.FillPath(screen, &coreLayer, nil, opCore)

		// 5. Чёткий контур зубчатого края + световой ободок (где именно хитбокс)
		for i := 0; i < len(w.points)-1; i++ {
			pt1 := w.points[i]
			pt2 := w.points[i+1]

			var x1, x2 float32
			if w.isLeft {
				x1, x2 = pt1.depth, pt2.depth
			} else {
				x1, x2 = float32(ScreenWidth)-pt1.depth, float32(ScreenWidth)-pt2.depth
			}

			// Тёмная обводка снаружи
			vector.StrokeLine(screen, x1, yBase+pt1.dy, x2, yBase+pt2.dy, 5, color.RGBA{6, 8, 14, 255}, true)
			// Светлый каменный кант (чётко показывает край)
			vector.StrokeLine(screen, x1, yBase+pt1.dy, x2, yBase+pt2.dy, 2.5, color.RGBA{82, 112, 148, 255}, true)
		}

		// 6. Внутренние сколы и трещины (строго внутри полигона)
		r := rand.New(rand.NewSource(w.seed))
		for i := 0; i < len(w.points)-1; i++ {
			pt := w.points[i]
			if pt.depth < 30 {
				continue
			}
			// Линия трещины от края внутрь скалы
			dyOff := float32(r.Intn(24) - 12)
			var startX, endX float32
			if w.isLeft {
				startX = pt.depth * 0.85
				endX = pt.depth * 0.25
			} else {
				startX = float32(ScreenWidth) - pt.depth*0.85
				endX = float32(ScreenWidth) - pt.depth*0.25
			}
			vector.StrokeLine(screen, startX, yBase+pt.dy, endX, yBase+pt.dy+dyOff, 1.5, color.RGBA{42, 58, 82, 180}, true)
		}

		// 7. Редкие тусклые минеральные прожилки (без ярких пузырей)
		for _, pt := range w.points {
			if pt.depth < 45 {
				continue
			}
			var gx float32
			if w.isLeft {
				gx = pt.depth * 0.45
			} else {
				gx = float32(ScreenWidth) - pt.depth*0.45
			}
			gy := yBase + pt.dy
			vector.StrokeLine(screen, gx, gy-6, gx+4, gy+6, 1.8, color.RGBA{60, 130, 155, 140}, true)
		}
	}
}
