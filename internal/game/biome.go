package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	BiomeSunlight = iota
	BiomeTwilight
	BiomeAbyss
	BiomeHadal
)

func GetBiome(depth float64) int {
	if depth < 200 {
		return BiomeSunlight
	} else if depth < 500 {
		return BiomeTwilight
	} else if depth < 700 {
		return BiomeAbyss
	}
	return BiomeHadal
}

// ---------- МЕДУЗЫ (Twilight) ----------

type Medusa struct {
	x, y   float64
	vx, vy float64
	size   float32
	phase  float64
	hue    int
}

func (g *Game) SpawnMedusa() {
	g.medusas = append(g.medusas, Medusa{
		x:     rand.Float64() * float64(ScreenWidth),
		y:     float64(ScreenHeight + 60),
		vx:    (rand.Float64() - 0.5) * 0.4,
		vy:    -0.25 - rand.Float64()*0.35,
		size:  float32(22 + rand.Float64()*18),
		phase: rand.Float64() * math.Pi * 2,
		hue:   rand.Intn(3),
	})
}

func (g *Game) updateMedusas() {
	for i := 0; i < len(g.medusas); i++ {
		m := &g.medusas[i]
		m.x += m.vx
		m.y += m.vy
		m.phase += 0.04
		if m.y < -80 || m.x < -80 || m.x > float64(ScreenWidth)+80 {
			g.medusas = append(g.medusas[:i], g.medusas[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawMedusas(screen *ebiten.Image) {
	for _, m := range g.medusas {
		x := float32(m.x)
		y := float32(m.y)
		pulse := float32(1.0 + 0.12*math.Sin(m.phase))
		r := m.size * pulse

		var coreCol, glowCol color.RGBA
		switch m.hue {
		case 0:
			coreCol = color.RGBA{110, 220, 255, 220}
			glowCol = color.RGBA{60, 170, 255, 45}
		case 1:
			coreCol = color.RGBA{180, 140, 255, 220}
			glowCol = color.RGBA{120, 80, 255, 45}
		default:
			coreCol = color.RGBA{110, 255, 200, 220}
			glowCol = color.RGBA{60, 220, 160, 45}
		}

		// Мягкое свечение вокруг
		vector.FillCircle(screen, x, y, r*1.6, glowCol, true)
		// Купол
		vector.FillCircle(screen, x, y, r, color.RGBA{coreCol.R, coreCol.G, coreCol.B, 170}, true)
		// Внутреннее ядро
		vector.FillCircle(screen, x, y+2, r*0.55, color.RGBA{coreCol.R, coreCol.G, coreCol.B, 235}, true)
		// Щупальца (волнистые линии вниз)
		for t := -2; t <= 2; t++ {
			tx := x + float32(t)*r*0.28
			wave := float32(math.Sin(float64(m.phase)+float64(t)*0.8)) * 5
			vector.StrokeLine(screen, tx, y+r*0.6, tx+wave, y+r*1.9, 2, color.RGBA{coreCol.R, coreCol.G, coreCol.B, 120}, true)
		}
	}
}

// ---------- ПАДАЮЩИЕ КАМНИ (Abyss) ----------

type FallingRock struct {
	x, y   float64
	vx, vy float64
	radius float32
	angle  float64
	spin   float64
	shape  []float32 // радиуса по углам
}

func (g *Game) SpawnFallingRock() {
	shape := make([]float32, 7)
	for i := range shape {
		shape[i] = float32(0.7 + rand.Float64()*0.5)
	}
	g.fallingRocks = append(g.fallingRocks, FallingRock{
		x:      rand.Float64() * float64(ScreenWidth),
		y:      -60,
		vx:     (rand.Float64() - 0.5) * 0.8,
		vy:     2.0 + rand.Float64()*1.8,
		radius: float32(14 + rand.Float64()*16),
		angle:  rand.Float64() * math.Pi * 2,
		spin:   (rand.Float64() - 0.5) * 0.06,
		shape:  shape,
	})
}

func (g *Game) updateFallingRocks() {
	for i := 0; i < len(g.fallingRocks); i++ {
		r := &g.fallingRocks[i]
		r.x += r.vx
		r.y += r.vy
		r.angle += r.spin

		// Столкновение с батискафом
		dist := math.Hypot(r.x-g.subX, r.y-g.subY)
		if dist < float64(35+r.radius) {
			if g.iFrames <= 0 {
				g.HP -= 28
				g.iFrames = 50
				PlayHitSound()
			}
			// Отталкиваем камень
			angle := math.Atan2(r.y-g.subY, r.x-g.subX)
			r.vx += math.Cos(angle) * 3.5
			r.vy += math.Sin(angle) * 2.0
		}

		if r.y > float64(ScreenHeight)+80 || r.x < -100 || r.x > float64(ScreenWidth)+100 {
			g.fallingRocks = append(g.fallingRocks[:i], g.fallingRocks[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawFallingRocks(screen *ebiten.Image) {
	for _, r := range g.fallingRocks {
		var p vector.Path
		n := len(r.shape)
		for i := 0; i < n; i++ {
			ang := r.angle + float64(i)*2*math.Pi/float64(n)
			rad := r.radius * r.shape[i]
			px := float32(r.x + math.Cos(ang)*float64(rad))
			py := float32(r.y + math.Sin(ang)*float64(rad))
			if i == 0 {
				p.MoveTo(px, py)
			} else {
				p.LineTo(px, py)
			}
		}
		p.Close()

		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(color.RGBA{26, 24, 30, 255})
		vector.FillPath(screen, &p, nil, op)

		// Контур
		op2 := &vector.DrawPathOptions{AntiAlias: true}
		op2.ColorScale.ScaleWithColor(color.RGBA{70, 62, 78, 200})
		// Рисуем контур через StrokePath? В vector есть StrokePath? Используем StrokeLine по сегментам
		_ = op2
		for i := 0; i < n; i++ {
			ang1 := r.angle + float64(i)*2*math.Pi/float64(n)
			ang2 := r.angle + float64(i+1)*2*math.Pi/float64(n)
			rad1 := r.radius * r.shape[i]
			rad2 := r.radius * r.shape[(i+1)%n]
			x1 := float32(r.x + math.Cos(ang1)*float64(rad1))
			y1 := float32(r.y + math.Sin(ang1)*float64(rad1))
			x2 := float32(r.x + math.Cos(ang2)*float64(rad2))
			y2 := float32(r.y + math.Sin(ang2)*float64(rad2))
			vector.StrokeLine(screen, x1, y1, x2, y2, 2, color.RGBA{70, 62, 78, 200}, true)
		}
	}
}

// ---------- ЛЕВИАФАН (Hadal) ----------

type Leviathan struct {
	x, y  float64
	vx    float64
	size  float32
	alpha uint8
	timer int
}

func (g *Game) SpawnLeviathan() {
	dir := 1.0
	x := -200.0
	if rand.Float64() < 0.5 {
		dir = -1.0
		x = float64(ScreenWidth) + 200
	}
	g.leviathan = &Leviathan{
		x:     x,
		y:     250 + rand.Float64()*400,
		vx:    dir * (0.6 + rand.Float64()*0.5),
		size:  140 + float32(rand.Float64()*80),
		alpha: 38,
		timer: 900,
	}
}

func (g *Game) updateLeviathan() {
	if g.leviathan == nil {
		return
	}
	l := g.leviathan
	l.x += l.vx
	l.timer--
	if l.timer <= 0 || l.x < -400 || l.x > float64(ScreenWidth)+400 {
		g.leviathan = nil
	}
}

func (g *Game) drawLeviathan(screen *ebiten.Image) {
	if g.leviathan == nil {
		return
	}
	l := g.leviathan
	c := color.RGBA{10, 12, 18, l.alpha}

	// Огромный силуэт: вытянутое тело + плавники + хвост
	vector.FillCircle(screen, float32(l.x), float32(l.y), l.size*0.45, c, true)
	// Хвост
	vector.FillTriangle(screen, float32(l.x)-l.size*0.8, float32(l.y),
		float32(l.x)-l.size*0.3, float32(l.y)-l.size*0.25,
		float32(l.x)-l.size*0.3, float32(l.y)+l.size*0.25, c)
	// Спинной плавник
	vector.FillTriangle(screen, float32(l.x)-l.size*0.1, float32(l.y)-l.size*0.4,
		float32(l.x)+l.size*0.3, float32(l.y)-l.size*0.7,
		float32(l.x)+l.size*0.2, float32(l.y)-l.size*0.3, c)

	// Слабый отблеск глаза
	eyeX := float32(l.x + l.size*0.28)
	eyeY := float32(l.y - l.size*0.1)
	vector.FillCircle(screen, eyeX, eyeY, 4, color.RGBA{180, 240, 180, 90}, true)
}

// ---------- СОЛНЕЧНЫЕ ЛУЧИ И ВОДОРОСЛИ (Sunlight) ----------

func (g *Game) drawGodRays(screen *ebiten.Image) {
	t := float64(g.tick) * 0.01
	for i := 0; i < 6; i++ {
		offset := float64(i)*120 + math.Sin(t+float64(i))*40
		xTop := offset - 100
		xBottom := offset + 120
		alpha := uint8(18 + 8*math.Sin(t*1.3+float64(i)))
		c := color.RGBA{130, 190, 255, alpha}

		fillPolygon(screen, [][2]float32{
			{float32(xTop), 0},
			{float32(xTop) + 70, 0},
			{float32(xBottom) + 50, float32(ScreenHeight)},
			{float32(xBottom), float32(ScreenHeight)},
		}, c)
	}
}

func (g *Game) drawSeaweed(screen *ebiten.Image) {
	t := float64(g.tick) * 0.05
	// Слева
	for i := 0; i < 4; i++ {
		baseX := float32(18 + i*14)
		segments := 10
		prevX := baseX
		prevY := float32(ScreenHeight)
		for s := 1; s <= segments; s++ {
			y := float32(ScreenHeight - s*70)
			wave := float32(math.Sin(t+float64(i)*0.7+float64(s)*0.6)) * 8
			curX := baseX + wave
			vector.StrokeLine(screen, prevX, prevY, curX, y, 4, color.RGBA{25, 75, 50, 210}, true)
			prevX = curX
			prevY = y
		}
	}
	// Справа
	for i := 0; i < 4; i++ {
		baseX := float32(ScreenWidth - 18 - i*14)
		segments := 10
		prevX := baseX
		prevY := float32(ScreenHeight)
		for s := 1; s <= segments; s++ {
			y := float32(ScreenHeight - s*70)
			wave := float32(math.Sin(t+1.5+float64(i)*0.7+float64(s)*0.6)) * 8
			curX := baseX + wave
			vector.StrokeLine(screen, prevX, prevY, curX, y, 4, color.RGBA{25, 75, 50, 210}, true)
			prevX = curX
			prevY = y
		}
	}
}

// ---------- ОБЩАЯ ЛОГИКА БИОМОВ ----------

func (g *Game) updateBiome() {
	depth := g.scrollY / 10
	g.biome = GetBiome(depth)

	// Спавн медуз в Twilight
	if g.biome == BiomeTwilight && rand.Float64() < 0.004 {
		g.SpawnMedusa()
	}
	g.updateMedusas()

	// Падающие камни в Abyss
	if g.biome == BiomeAbyss && rand.Float64() < 0.003 {
		g.SpawnFallingRock()
	}
	g.updateFallingRocks()

	// Левиафан в Hadal
	if g.biome == BiomeHadal {
		if g.leviathan == nil && rand.Float64() < 0.0015 {
			g.SpawnLeviathan()
		}
		g.updateLeviathan()

		// Нарастание тряски
		if g.cameraShake < 3.0 {
			g.cameraShake += 0.01
		}
	} else {
		g.cameraShake = 0
	}

	// Планктон / морской снег: поддерживаем плотность частиц
	if g.tick%4 == 0 {
		depth := g.scrollY / 10
		if depth < 200 {
			if len(g.particles) < 110 {
				g.particles = append(g.particles, NewPlankton())
			}
		} else if depth < 700 {
			if len(g.particles) < 110 {
				g.particles = append(g.particles, NewSnow())
			}
		}
	}
}
