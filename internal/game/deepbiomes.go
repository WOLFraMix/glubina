package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// ============== BONE FIELD (1000-1200) ==============

type BoneSkeleton struct {
	x, y  float64
	scale float32
	angle float64
	spin  float64
	kind  int // 0 = ribs, 1 = spine, 2 = skull
	phase float64
}

func (g *Game) SpawnBone() {
	g.bones = append(g.bones, BoneSkeleton{
		x:     rand.Float64() * float64(ScreenWidth),
		y:     float64(ScreenHeight + 100),
		scale: float32(40 + rand.Float64()*60),
		angle: (rand.Float64() - 0.5) * 0.5,
		spin:  (rand.Float64() - 0.5) * 0.005,
		kind:  rand.Intn(3),
		phase: rand.Float64() * math.Pi * 2,
	})
}

func (g *Game) updateBones() {
	for i := 0; i < len(g.bones); i++ {
		b := &g.bones[i]
		b.y -= 0.5 + g.descentSpeed*0.6
		b.angle += b.spin
		b.phase += 0.03
		if b.y < -200 {
			g.bones = append(g.bones[:i], g.bones[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawBones(screen *ebiten.Image) {
	for _, b := range g.bones {
		x := float32(b.x)
		y := float32(b.y)
		s := b.scale

		boneColor := color.RGBA{75, 95, 78, 230}
		accentColor := color.RGBA{120, 200, 140, 110}

		// Фоновое зелёное свечение от бактерий
		vector.FillCircle(screen, x, y, s*1.2, color.NRGBA{70, 190, 110, 18}, true)

		switch b.kind {
		case 0: // Рёбра
			for i := -2; i <= 2; i++ {
				rx := x + float32(i)*s*0.22
				vector.StrokeLine(screen, rx, y-s*0.55, rx+float32(i)*s*0.12, y+s*0.55, 3.5, boneColor, true)
			}
			vector.StrokeLine(screen, x-s*0.65, y, x+s*0.65, y, 4.5, boneColor, true)
			// Светящиеся точки на рёбрах
			for i := -1; i <= 1; i++ {
				vector.FillCircle(screen, x+float32(i)*s*0.25, y, 2.5, accentColor, true)
			}
		case 1: // Позвоночник
			segs := 7
			for i := 0; i < segs; i++ {
				px := x + float32(i-segs/2)*s*0.18
				vector.FillCircle(screen, px, y, s*0.13, boneColor, true)
				vector.FillCircle(screen, px, y, s*0.05, accentColor, true)
			}
		default: // Череп
			vector.FillCircle(screen, x, y, s*0.36, boneColor, true)
			// Глазницы
			vector.FillCircle(screen, x-s*0.13, y-s*0.08, s*0.09, color.RGBA{8, 14, 10, 255}, true)
			vector.FillCircle(screen, x+s*0.13, y-s*0.08, s*0.09, color.RGBA{8, 14, 10, 255}, true)
			// Свечение в глазницах
			vector.FillCircle(screen, x-s*0.13, y-s*0.08, s*0.035, accentColor, true)
			vector.FillCircle(screen, x+s*0.13, y-s*0.08, s*0.035, accentColor, true)
			// Пасть
			fillPolygon(screen, [][2]float32{
				{x - s*0.26, y + s*0.14},
				{x + s*0.26, y + s*0.14},
				{x, y + s*0.46},
			}, color.RGBA{28, 40, 30, 210})
			// Зубы
			for i := -1; i <= 1; i++ {
				tx := x + float32(i)*s*0.12
				fillPolygon(screen, [][2]float32{
					{tx - 3, y + s*0.15},
					{tx + 3, y + s*0.15},
					{tx, y + s*0.30},
				}, color.RGBA{200, 215, 190, 230})
			}
		}
	}
}

// ============== SULFUR VENTS (1200-1400) ==============

type SulfurVent struct {
	x, y   float64
	radius float32
	timer  int
	phase  float64
}

func (g *Game) SpawnSulfurVent() {
	g.sulfurVents = append(g.sulfurVents, SulfurVent{
		x:      rand.Float64() * float64(ScreenWidth),
		y:      float64(ScreenHeight + 80),
		radius: float32(22 + rand.Float64()*22),
		timer:  rand.Intn(20),
		phase:  rand.Float64() * math.Pi * 2,
	})
}

func (g *Game) updateSulfurVents() {
	for i := 0; i < len(g.sulfurVents); i++ {
		v := &g.sulfurVents[i]
		v.y -= 0.5 + g.descentSpeed*0.6
		v.phase += 0.06

		v.timer--
		if v.timer <= 0 && len(g.particles) < 110 {
			v.timer = 10 + rand.Intn(15)
			maxL := 40
			g.particles = append(g.particles, Particle{
				x:       v.x + (rand.Float64()-0.5)*12,
				y:       v.y - float64(v.radius),
				vx:      (rand.Float64() - 0.5) * 1.8,
				vy:      -1.5 - rand.Float64()*2.0,
				size:    float32(2.5 + rand.Float64()*3),
				alpha:   210,
				kind:    PartSmoke,
				life:    maxL,
				maxLife: maxL,
			})
		}

		if v.y < -150 {
			g.sulfurVents = append(g.sulfurVents[:i], g.sulfurVents[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawSulfurVents(screen *ebiten.Image) {
	for _, v := range g.sulfurVents {
		x := float32(v.x)
		y := float32(v.y)
		r := v.radius
		pulse := float32(0.85 + 0.15*math.Sin(v.phase))

		// Внешнее красное свечение
		vector.FillCircle(screen, x, y, r*2.8*pulse, color.NRGBA{255, 70, 15, 22}, true)
		// Тёмное жерло
		vector.FillCircle(screen, x, y, r*1.6, color.RGBA{18, 10, 6, 255}, true)
		vector.FillCircle(screen, x, y, r*1.3, color.RGBA{40, 18, 8, 240}, true)
		// Красное свечение внутри
		vector.FillCircle(screen, x, y, r*1.1*pulse, color.RGBA{150, 45, 15, 230}, true)
		vector.FillCircle(screen, x, y, r*0.85*pulse, color.RGBA{230, 95, 25, 240}, true)
		vector.FillCircle(screen, x, y, r*0.55*pulse, color.RGBA{255, 200, 80, 255}, true)
		vector.FillCircle(screen, x, y, r*0.25, color.RGBA{255, 250, 220, 255}, true)
		// Искры
		for i := 0; i < 4; i++ {
			ang := rand.Float64() * math.Pi * 2
			dist := rand.Float64() * float64(r) * 0.8
			px := x + float32(math.Cos(ang)*dist)
			py := y - float32(math.Sin(ang)*dist) - 4
			vector.FillCircle(screen, px, py, 1.8, color.RGBA{255, 240, 180, 230}, true)
		}
	}
}

// ============== CRYSTAL CAVES (1400-1600) ==============

type CrystalCluster struct {
	x, y  float64
	size  float32
	hue   int // 0 = cyan, 1 = purple, 2 = pink
	phase float64
}

func (g *Game) SpawnCrystal() {
	g.crystals = append(g.crystals, CrystalCluster{
		x:     rand.Float64() * float64(ScreenWidth),
		y:     float64(ScreenHeight + 80),
		size:  float32(30 + rand.Float64()*45),
		hue:   rand.Intn(3),
		phase: rand.Float64() * math.Pi * 2,
	})
}

func (g *Game) updateCrystals() {
	for i := 0; i < len(g.crystals); i++ {
		c := &g.crystals[i]
		c.y -= 0.5 + g.descentSpeed*0.6
		c.phase += 0.05
		if c.y < -200 {
			g.crystals = append(g.crystals[:i], g.crystals[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawCrystals(screen *ebiten.Image) {
	for _, c := range g.crystals {
		x := float32(c.x)
		y := float32(c.y)
		s := c.size

		var cr, cg, cb uint8
		switch c.hue {
		case 0:
			cr, cg, cb = 100, 220, 255
		case 1:
			cr, cg, cb = 180, 130, 255
		default:
			cr, cg, cb = 255, 150, 220
		}

		pulse := float32(0.85 + 0.15*math.Sin(c.phase))

		// Внешнее свечение
		vector.FillCircle(screen, x, y, s*1.5*pulse, color.NRGBA{cr, cg, cb, 28}, true)

		// Главный кристалл (ромб)
		fillPolygon(screen, [][2]float32{
			{x, y - s},
			{x + s*0.45*pulse, y - s*0.05},
			{x + s*0.25*pulse, y + s*0.55},
			{x - s*0.25*pulse, y + s*0.55},
			{x - s*0.45*pulse, y - s*0.05},
		}, color.NRGBA{cr, cg, cb, 220})

		// Внутренняя грань (блик)
		fillPolygon(screen, [][2]float32{
			{x, y - s*0.9},
			{x + s*0.25*pulse, y - s*0.1},
			{x, y + s*0.45},
			{x - s*0.15*pulse, y - s*0.1},
		}, color.NRGBA{255, 255, 255, 115})

		// Маленькие кристаллики вокруг
		for i := 0; i < 3; i++ {
			ang := float64(i)*2*math.Pi/3 + c.phase
			ox := x + float32(math.Cos(ang))*s*0.6
			oy := y + float32(math.Sin(ang))*s*0.6
			small := s * 0.3
			fillPolygon(screen, [][2]float32{
				{ox, oy - small},
				{ox + small*0.4, oy},
				{ox, oy + small},
				{ox - small*0.4, oy},
			}, color.NRGBA{cr, cg, cb, 180})
		}
	}
}

// ============== SUNKEN RUINS (1600-1800) ==============

type RuinPillar struct {
	x, y   float64
	width  float32
	height float32
	kind   int // 0 = pillar, 1 = arch, 2 = obelisk
	phase  float64
}

func (g *Game) SpawnRuin() {
	g.ruins = append(g.ruins, RuinPillar{
		x:      rand.Float64() * float64(ScreenWidth),
		y:      float64(ScreenHeight + 150),
		width:  float32(35 + rand.Float64()*45),
		height: float32(100 + rand.Float64()*120),
		kind:   rand.Intn(3),
		phase:  rand.Float64() * math.Pi * 2,
	})
}

func (g *Game) updateRuins() {
	for i := 0; i < len(g.ruins); i++ {
		r := &g.ruins[i]
		r.y -= 0.5 + g.descentSpeed*0.6
		r.phase += 0.04
		if r.y < -350 {
			g.ruins = append(g.ruins[:i], g.ruins[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawRuins(screen *ebiten.Image) {
	for _, r := range g.ruins {
		x := float32(r.x)
		y := float32(r.y)
		w := r.width
		h := r.height

		baseColor := color.RGBA{55, 65, 62, 235}
		accentColor := color.RGBA{85, 110, 100, 190}
		shadowColor := color.RGBA{22, 28, 26, 200}

		switch r.kind {
		case 0: // Колонна
			vector.FillRect(screen, x-w/2, y-h, w, h, baseColor, true)
			// Капитель
			vector.FillRect(screen, x-w*0.75, y-h, w*1.5, h*0.08, accentColor, true)
			vector.FillRect(screen, x-w*0.65, y-h*0.96, w*1.3, h*0.04, baseColor, true)
			// База
			vector.FillRect(screen, x-w*0.6, y-h*0.08, w*1.2, h*0.08, accentColor, true)
			// Вертикальные борозды
			for i := -1; i <= 1; i++ {
				vector.StrokeLine(screen, x+float32(i)*w*0.2, y-h*0.9, x+float32(i)*w*0.2, y-h*0.1, 1.5, shadowColor, true)
			}
			// Трещина
			vector.StrokeLine(screen, x-w*0.25, y-h*0.65, x+w*0.25, y-h*0.45, 2, shadowColor, true)
		case 1: // Арка
			pillarW := w * 0.32
			vector.FillRect(screen, x-w*0.85, y-h, pillarW, h, baseColor, true)
			vector.FillRect(screen, x+w*0.85-pillarW, y-h, pillarW, h, baseColor, true)
			// Верхняя перемычка
			vector.FillRect(screen, x-w*0.85, y-h, w*1.7, h*0.14, accentColor, true)
			// Декоративный замок
			vector.FillRect(screen, x-w*0.15, y-h, w*0.3, h*0.2, baseColor, true)
			vector.FillCircle(screen, x, y-h*0.1, w*0.12, accentColor, true)
		default: // Обелиск
			fillPolygon(screen, [][2]float32{
				{x - w*0.5, y},
				{x - w*0.3, y - h},
				{x + w*0.3, y - h},
				{x + w*0.5, y},
			}, baseColor)
			// Светящийся символ
			crest := float32(0.7 + 0.3*math.Sin(r.phase))
			vector.FillCircle(screen, x, y-h*0.65, w*0.18*crest, color.NRGBA{100, 220, 190, 220}, true)
			vector.FillCircle(screen, x, y-h*0.65, w*0.32*crest, color.NRGBA{80, 200, 170, 45}, true)
			// Горизонтальные полосы
			for i := 1; i <= 3; i++ {
				lineY := y - h*float32(i)*0.22
				halfW := w * (0.5 - float32(i)*0.08)
				vector.StrokeLine(screen, x-halfW, lineY, x+halfW, lineY, 1.5, shadowColor, true)
			}
		}
	}
}

// ============== THE CORE (1800+) ==============

type LavaCrack struct {
	x, y  float64
	width float32
	phase float64
}

func (g *Game) SpawnLavaCrack() {
	g.lavaCracks = append(g.lavaCracks, LavaCrack{
		x:     rand.Float64() * float64(ScreenWidth),
		y:     float64(ScreenHeight + 50),
		width: float32(70 + rand.Float64()*120),
		phase: rand.Float64() * math.Pi * 2,
	})
}

func (g *Game) updateLavaCracks() {
	for i := 0; i < len(g.lavaCracks); i++ {
		c := &g.lavaCracks[i]
		c.y -= 0.5 + g.descentSpeed*0.6
		c.phase += 0.08
		if c.y < -100 {
			g.lavaCracks = append(g.lavaCracks[:i], g.lavaCracks[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawLavaCracks(screen *ebiten.Image) {
	for _, c := range g.lavaCracks {
		x := float32(c.x)
		y := float32(c.y)
		w := c.width
		pulse := float32(0.7 + 0.3*math.Sin(c.phase))

		// Огромное красное свечение вокруг трещины
		vector.FillCircle(screen, x, y, w*1.1*pulse, color.NRGBA{255, 60, 10, 25}, true)
		vector.FillCircle(screen, x, y, w*0.7*pulse, color.NRGBA{255, 100, 20, 55}, true)

		// Тёмная база трещины
		fillPolygon(screen, [][2]float32{
			{x - w*0.5, y - 4},
			{x - w*0.35, y - 8},
			{x + w*0.35, y - 6},
			{x + w*0.5, y + 4},
			{x + w*0.3, y + 8},
			{x - w*0.3, y + 6},
		}, color.RGBA{28, 8, 4, 255})

		// Яркая лава внутри
		fillPolygon(screen, [][2]float32{
			{x - w*0.4, y - 2},
			{x - w*0.25, y - 5},
			{x + w*0.25, y - 4},
			{x + w*0.4, y + 2},
			{x + w*0.2, y + 4},
			{x - w*0.2, y + 3},
		}, color.NRGBA{255, 140, 40, uint8(220 + 35*pulse)})

		// Раскалённое ядро
		vector.FillRect(screen, x-w*0.2, y-2, w*0.4, 3, color.RGBA{255, 240, 160, 255}, true)

		// Восходящие искры
		for i := 0; i < 3; i++ {
			px := x + (rand.Float64()-0.5)*float64(w)*0.6
			py := y - rand.Float64()*20 - 5
			vector.FillCircle(screen, float32(px), float32(py), 1.8, color.RGBA{255, 220, 120, 220}, true)
		}
	}
}
