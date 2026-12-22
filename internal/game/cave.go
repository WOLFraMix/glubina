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

	hasVent      bool
	ventTimer    int
	ventPos      [2]float32 // x = глубина от края, y = смещение вниз
	hasLava      bool
	lavaPoints   [][2]float32
	hasThermal   bool
	thermalPos   [2]float32
	thermalTimer int
}

func (g *Game) SpawnWall() {
	depth := g.scrollY / 10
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

	w := Wall{
		y:        float64(ScreenHeight + 80),
		height:   h,
		isLeft:   isLeft,
		points:   points,
		maxDepth: maxD,
		seed:     rand.Int63(),
	}

	// Гидротермальные курильщики: в Abyss (500-700) 35%, в Hadal (700+) 30%
	if depth >= 500 {
		chance := 0.35
		if depth >= 700 {
			chance = 0.30
		}
		if rand.Float64() < chance {
			w.hasVent = true
			w.ventPos = [2]float32{
				maxD * float32(0.45+rand.Float64()*0.35),
				h * float32(0.25+rand.Float64()*0.5),
			}
			w.ventTimer = rand.Intn(15)
		}
	}

	// Лавовые трещины: только Hadal (700+), 45%
	if depth >= 700 && rand.Float64() < 0.45 {
		w.hasLava = true
		// Генерируем 3-5 ломаных линий внутри скалы
		for i := 0; i < 3+rand.Intn(3); i++ {
			cx := maxD * float32(0.15+rand.Float64()*0.6)
			cy := h * float32(0.15+rand.Float64()*0.7)
			w.lavaPoints = append(w.lavaPoints, [2]float32{cx, cy})
		}
	}

	// Термальные источники O2: Hadal (700+), 40%
	if depth >= 700 && rand.Float64() < 0.40 {
		w.hasThermal = true
		w.thermalPos = [2]float32{
			maxD * float32(0.5+rand.Float64()*0.3),
			h * float32(0.2+rand.Float64()*0.6),
		}
	}

	g.walls = append(g.walls, w)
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

		// Курильщик: дым и пузырьки
		if w.hasVent {
			w.ventTimer--
			if w.ventTimer <= 0 {
				w.ventTimer = 6 + rand.Intn(10)
				var vx float32
				if w.isLeft {
					vx = w.ventPos[0]
				} else {
					vx = float32(ScreenWidth) - w.ventPos[0]
				}
				vy := float32(w.y) + w.ventPos[1]
				g.particles = append(g.particles, NewSmoke(float64(vx), float64(vy)))
				// Дополнительный пузырёк
				g.particles = append(g.particles, Particle{
					x:     float64(vx) + (rand.Float64()-0.5)*8,
					y:     float64(vy),
					speed: 0.8 + rand.Float64()*1.2,
					size:  float32(1.5 + rand.Float64()*2),
					alpha: 140,
					kind:  PartBubble,
				})
			}
		}

		// Термальный источник O2: пузырьки и пополнение кислорода рядом
		if w.hasThermal {
			w.thermalTimer--
			if w.thermalTimer <= 0 {
				w.thermalTimer = 8 + rand.Intn(8)
				var tx float32
				if w.isLeft {
					tx = w.thermalPos[0]
				} else {
					tx = float32(ScreenWidth) - w.thermalPos[0]
				}
				ty := float32(w.y) + w.thermalPos[1]
				g.particles = append(g.particles, Particle{
					x:     float64(tx) + (rand.Float64()-0.5)*12,
					y:     float64(ty),
					speed: 1.0 + rand.Float64()*1.2,
					size:  float32(2 + rand.Float64()*2),
					alpha: 180,
					kind:  PartBubble,
				})
			}

			// Проверяем близость батискафа к источнику
			var tx float32
			if w.isLeft {
				tx = w.thermalPos[0]
			} else {
				tx = float32(ScreenWidth) - w.thermalPos[0]
			}
			ty := float32(w.y) + w.thermalPos[1]
			dx := float32(g.subX) - tx
			dy := float32(g.subY) - ty
			if dx*dx+dy*dy < 90*90 {
				g.O2 += 0.15
				if g.O2 > 100 {
					g.O2 = 100
				}
			}
		}

		// Столкновение со скалой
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

		// 1. Тёмная внешняя окантовка
		outer := buildRockPath(w, yBase, 1.04)
		opOuter := &vector.DrawPathOptions{AntiAlias: true}
		opOuter.ColorScale.ScaleWithColor(color.RGBA{55, 72, 98, 255})
		vector.FillPath(screen, &outer, nil, opOuter)

		// 2. Основное тело скалы
		body := buildRockPath(w, yBase, 1.0)
		opBody := &vector.DrawPathOptions{AntiAlias: true}
		opBody.ColorScale.ScaleWithColor(color.RGBA{18, 23, 34, 255})
		vector.FillPath(screen, &body, nil, opBody)

		// 3. Внутренний слой породы
		midLayer := buildRockPath(w, yBase, 0.68)
		opMid := &vector.DrawPathOptions{AntiAlias: true}
		opMid.ColorScale.ScaleWithColor(color.RGBA{11, 14, 22, 255})
		vector.FillPath(screen, &midLayer, nil, opMid)

		// 4. Глубокое ядро скалы
		coreLayer := buildRockPath(w, yBase, 0.32)
		opCore := &vector.DrawPathOptions{AntiAlias: true}
		opCore.ColorScale.ScaleWithColor(color.RGBA{5, 7, 12, 255})
		vector.FillPath(screen, &coreLayer, nil, opCore)

		// 5. Чёткий контур зубчатого края + световой ободок
		for i := 0; i < len(w.points)-1; i++ {
			pt1 := w.points[i]
			pt2 := w.points[i+1]

			var x1, x2 float32
			if w.isLeft {
				x1, x2 = pt1.depth, pt2.depth
			} else {
				x1, x2 = float32(ScreenWidth)-pt1.depth, float32(ScreenWidth)-pt2.depth
			}

			vector.StrokeLine(screen, x1, yBase+pt1.dy, x2, yBase+pt2.dy, 5, color.RGBA{6, 8, 14, 255}, true)
			vector.StrokeLine(screen, x1, yBase+pt1.dy, x2, yBase+pt2.dy, 2.5, color.RGBA{82, 112, 148, 255}, true)
		}

		// 6. Внутренние сколы и трещины
		r := rand.New(rand.NewSource(w.seed))
		for i := 0; i < len(w.points)-1; i++ {
			pt := w.points[i]
			if pt.depth < 30 {
				continue
			}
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

		// 7. Гидротермальный курильщик (жерло)
		if w.hasVent {
			var vx float32
			if w.isLeft {
				vx = w.ventPos[0]
			} else {
				vx = float32(ScreenWidth) - w.ventPos[0]
			}
			vy := yBase + w.ventPos[1]
			// Тёмное отверстие
			vector.FillCircle(screen, vx, vy, 12, color.RGBA{8, 5, 5, 255}, true)
			// Оранжевое свечение внутри
			vector.FillCircle(screen, vx, vy, 8, color.RGBA{200, 70, 20, 180}, true)
			vector.FillCircle(screen, vx, vy, 4, color.RGBA{255, 200, 80, 220}, true)
		}

		// 8. Лавовые трещины
		if w.hasLava {
			for _, lp := range w.lavaPoints {
				var lx float32
				if w.isLeft {
					lx = lp[0]
				} else {
					lx = float32(ScreenWidth) - lp[0]
				}
				ly := yBase + lp[1]
				// Внешнее свечение
				vector.StrokeLine(screen, lx-10, ly+6, lx+12, ly-8, 5, color.RGBA{220, 60, 10, 80}, true)
				// Яркая трещина
				vector.StrokeLine(screen, lx-10, ly+6, lx+12, ly-8, 2, color.RGBA{255, 170, 50, 240}, true)
				vector.FillCircle(screen, lx, ly, 3, color.RGBA{255, 240, 180, 255}, true)
			}
		}

		// 9. Термальный источник O2
		if w.hasThermal {
			var tx float32
			if w.isLeft {
				tx = w.thermalPos[0]
			} else {
				tx = float32(ScreenWidth) - w.thermalPos[0]
			}
			ty := yBase + w.thermalPos[1]
			vector.FillCircle(screen, tx, ty, 14, color.RGBA{60, 180, 220, 45}, true)
			vector.FillCircle(screen, tx, ty, 7, color.RGBA{120, 230, 255, 160}, true)
			vector.FillCircle(screen, tx, ty, 3, color.RGBA{230, 255, 255, 240}, true)
		}
	}
}
