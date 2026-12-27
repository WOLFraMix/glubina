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
	BiomeBoneField
	BiomeSulfurVents
	BiomeCrystalCaves
	BiomeRuins
	BiomeCore
)

func GetBiome(depth float64) int {
	switch {
	case depth < 200:
		return BiomeSunlight
	case depth < 500:
		return BiomeTwilight
	case depth < 700:
		return BiomeAbyss
	case depth < 1000:
		return BiomeHadal
	case depth < 1200:
		return BiomeBoneField
	case depth < 1400:
		return BiomeSulfurVents
	case depth < 1600:
		return BiomeCrystalCaves
	case depth < 1800:
		return BiomeRuins
	default:
		return BiomeCore
	}
}

// ---------- МЕДУЗЫ (Twilight) ----------

type Medusa struct {
	x, y   float64
	vx, vy float64
	size   float32
	phase  float64
	hue    int
	fade   float32
}

func (g *Game) SpawnMedusa() {
	g.medusas = append(g.medusas, Medusa{
		x:     rand.Float64() * float64(ScreenWidth),
		y:     float64(ScreenHeight + 60),
		vx:    (rand.Float64() - 0.5) * 0.35,
		vy:    -0.22 - rand.Float64()*0.28,
		size:  float32(14 + rand.Float64()*14),
		phase: rand.Float64() * math.Pi * 2,
		hue:   rand.Intn(3),
		fade:  1.0,
	})
}

func (g *Game) updateMedusas() {
	inTwilight := g.biome == BiomeTwilight
	for i := 0; i < len(g.medusas); i++ {
		m := &g.medusas[i]
		m.x += m.vx
		m.y += m.vy
		m.phase += 0.04

		if !inTwilight {
			m.fade -= 0.01
		}

		if m.fade <= 0 || m.y < -80 || m.x < -80 || m.x > float64(ScreenWidth)+80 {
			g.medusas = append(g.medusas[:i], g.medusas[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawMedusas(screen *ebiten.Image) {
	for _, m := range g.medusas {
		if m.fade <= 0 {
			continue
		}
		x := float32(m.x)
		y := float32(m.y)
		pulse := float32(1.0 + 0.10*math.Sin(m.phase))
		r := m.size * pulse

		var coreR, coreG, coreB uint8
		switch m.hue {
		case 0:
			coreR, coreG, coreB = 110, 220, 255
		case 1:
			coreR, coreG, coreB = 180, 140, 255
		default:
			coreR, coreG, coreB = 110, 255, 200
		}

		f := float64(m.fade)
		aGlow := uint8(34 * f)
		aBody := uint8(150 * f)
		aCore := uint8(205 * f)
		aTent := uint8(105 * f)

		vector.FillCircle(screen, x, y, r*1.25, color.NRGBA{coreR, coreG, coreB, aGlow}, true)
		vector.FillCircle(screen, x, y, r, color.NRGBA{coreR, coreG, coreB, aBody}, true)
		vector.FillCircle(screen, x, y+2, r*0.5, color.NRGBA{coreR, coreG, coreB, aCore}, true)
		for t := -2; t <= 2; t++ {
			tx := x + float32(t)*r*0.26
			wave := float32(math.Sin(float64(m.phase)+float64(t)*0.8)) * 4
			vector.StrokeLine(screen, tx, y+r*0.55, tx+wave, y+r*1.65, 1.8, color.NRGBA{coreR, coreG, coreB, aTent}, true)
		}
	}
}

// ---------- ПАДАЮЩИЕ КАМНИ (Abyss) ----------

type FallingRock struct {
	x, y          float64
	vx, vy        float64
	radius        float32
	angle         float64
	spin          float64
	shape         []float32
	sonarHitTimer int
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

		if r.sonarHitTimer > 0 {
			r.sonarHitTimer--
		}

		dist := math.Hypot(r.x-g.subX, r.y-g.subY)
		if dist < float64(35+r.radius) {
			if g.iFrames <= 0 {
				g.HP -= 28
				g.iFrames = 50
				PlayHitSound()
			}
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

	lx := float32(l.x)
	ly := float32(l.y)
	sz := l.size

	vector.FillCircle(screen, lx, ly, sz*0.45, c, true)

	fillPolygon(screen, [][2]float32{
		{lx - sz*0.8, ly},
		{lx - sz*0.3, ly - sz*0.25},
		{lx - sz*0.3, ly + sz*0.25},
	}, c)

	fillPolygon(screen, [][2]float32{
		{lx - sz*0.1, ly - sz*0.4},
		{lx + sz*0.3, ly - sz*0.7},
		{lx + sz*0.2, ly - sz*0.3},
	}, c)

	eyeX := lx + sz*0.28
	eyeY := ly - sz*0.1
	vector.FillCircle(screen, eyeX, eyeY, 4, color.RGBA{180, 240, 180, 90}, true)
}

// ---------- СОЛНЕЧНЫЕ ЛУЧИ И ВОДОРОСЛИ (Sunlight) ----------

func (g *Game) drawGodRays(screen *ebiten.Image) {
	if texGodRay == nil {
		return
	}
	t := float64(g.tick) * 0.008

	rays := []struct {
		x     float64
		angle float64
		scale float64
		alpha float64
	}{
		{115 + 25*math.Sin(t), 0.16, 0.88, 0.70},
		{285 + 20*math.Sin(t*1.2+1.7), 0.05, 1.00, 0.95},
		{430 + 25*math.Sin(t*0.9+3.1), -0.12, 0.82, 0.60},
	}

	for _, r := range rays {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-70, 0)
		op.GeoM.Scale(1.0, r.scale)
		op.GeoM.Rotate(r.angle)
		op.GeoM.Translate(r.x, -20)
		op.ColorScale.ScaleAlpha(float32(r.alpha))
		op.Blend = ebiten.BlendLighter
		screen.DrawImage(texGodRay, op)
	}
}

func (g *Game) drawSeaweed(screen *ebiten.Image) {
	t := float64(g.tick) * 0.05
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

	if g.biome == BiomeTwilight && len(g.medusas) < 5 && rand.Float64() < 0.003 {
		g.SpawnMedusa()
	} else if g.biome == BiomeAbyss && len(g.medusas) < 2 && rand.Float64() < 0.0008 {
		g.SpawnMedusa()
	}
	g.updateMedusas()

	if g.biome == BiomeAbyss && rand.Float64() < 0.003 {
		g.SpawnFallingRock()
	}
	g.updateFallingRocks()

	if g.biome == BiomeHadal {
		if g.leviathan == nil && rand.Float64() < 0.0015 {
			g.SpawnLeviathan()
		}
		g.updateLeviathan()

		if g.shakeTimer <= 0 && rand.Float64() < 0.0035 {
			g.shakeTimer = 18
			g.shakeAmp = 2.4
		}
	}

	// Декор новых биомов
	switch g.biome {
	case BiomeBoneField:
		if rand.Float64() < 0.004 {
			g.SpawnBone()
		}
		g.updateBones()
	case BiomeSulfurVents:
		if rand.Float64() < 0.007 {
			g.SpawnSulfurVent()
		}
		g.updateSulfurVents()
	case BiomeCrystalCaves:
		if rand.Float64() < 0.005 {
			g.SpawnCrystal()
		}
		g.updateCrystals()
	case BiomeRuins:
		if rand.Float64() < 0.004 {
			g.SpawnRuin()
		}
		g.updateRuins()
	case BiomeCore:
		if rand.Float64() < 0.010 {
			g.SpawnLavaCrack()
		}
		g.updateLavaCracks()
		// В Ядре тряска чаще
		if g.shakeTimer <= 0 && rand.Float64() < 0.008 {
			g.shakeTimer = 20
			g.shakeAmp = 3.0
		}
	}

	if g.tick%4 == 0 {
		if depth < 200 {
			if len(g.particles) < 100 {
				g.particles = append(g.particles, NewPlankton())
			}
		} else if depth < 700 {
			if len(g.particles) < 100 {
				g.particles = append(g.particles, NewSnow())
			}
		}
	}
}
