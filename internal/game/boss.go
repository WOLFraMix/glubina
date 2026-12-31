package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var bossTextures [9]*ebiten.Image

type Boss struct {
	x, y          float64
	vx, vy        float64
	radius        float32
	kind          int
	phase         float64
	sonarHitTimer int
}

func InitBossTextures() {
	bossTextures[BiomeSunlight] = createSharkTexture()
	bossTextures[BiomeTwilight] = createBarracudaTexture()
	bossTextures[BiomeAbyss] = createMorayTexture()
	bossTextures[BiomeHadal] = createGiantSquidTexture()
	bossTextures[BiomeBoneField] = createSkeletalSharkTexture()
	bossTextures[BiomeSulfurVents] = createFirewormTexture()
	bossTextures[BiomeCrystalCaves] = createCrystalRayTexture()
	bossTextures[BiomeRuins] = createCrocodileTexture()
	bossTextures[BiomeCore] = createMagmaWyrmTexture()
}

func (g *Game) SpawnBoss(biome int) {
	dir := 1.0
	x := -130.0
	if rand.Float64() < 0.5 {
		dir = -1.0
		x = float64(ScreenWidth) + 130
	}
	y := 260 + rand.Float64()*380
	g.boss = &Boss{
		x:      x,
		y:      y,
		vx:     dir * 0.75,
		radius: 62,
		kind:   biome,
		phase:  rand.Float64() * math.Pi * 2,
	}
}

func (g *Game) updateBoss() {
	if g.boss == nil {
		return
	}
	b := g.boss
	b.phase += 0.03
	b.x += b.vx
	b.y += math.Sin(b.phase) * 0.55
	if b.sonarHitTimer > 0 {
		b.sonarHitTimer--
	}

	dist := math.Hypot(b.x-g.subX, b.y-g.subY)
	if dist < float64(b.radius)+32 {
		if g.iFrames <= 0 {
			g.HP -= 40
			g.iFrames = 60
			PlayHitSound()
		}
		ang := math.Atan2(g.subY-b.y, g.subX-b.x)
		g.subVX += math.Cos(ang) * 3.2
		g.subVY += math.Sin(ang) * 3.2
	}

	if b.x < -250 || b.x > float64(ScreenWidth)+250 {
		g.boss = nil
	}
}

func (g *Game) drawBoss(screen *ebiten.Image) {
	if g.boss == nil {
		return
	}
	b := g.boss
	tex := bossTextures[b.kind]
	if tex == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-110, -70)
	if b.vx < 0 {
		op.GeoM.Scale(-1, 1)
	}
	tilt := math.Sin(b.phase) * 0.05
	op.GeoM.Rotate(tilt)
	op.GeoM.Translate(b.x, b.y)
	screen.DrawImage(tex, op)
}

func (g *Game) drawBossSonar(screen *ebiten.Image) {
	if g.boss == nil || g.boss.sonarHitTimer <= 0 {
		return
	}
	b := g.boss
	x := float32(b.x)
	y := float32(b.y)
	r := b.radius
	sc := color.RGBA{0, 255, 255, 255}
	vector.StrokeCircle(screen, x, y, r, 3, sc, true)
	vector.StrokeCircle(screen, x, y, r+8, 1.5, color.RGBA{0, 255, 255, 120}, true)
	vector.StrokeLine(screen, x-r-10, y, x-r+6, y, 2, sc, true)
	vector.StrokeLine(screen, x+r-6, y, x+r+10, y, 2, sc, true)
	vector.StrokeLine(screen, x, y-r-10, x, y-r+6, 2, sc, true)
	vector.StrokeLine(screen, x, y+r-6, x, y+r+10, 2, sc, true)
}

// ================= ТЕКСТУРЫ БОССОВ =================

func createSharkTexture() *ebiten.Image {
	img := ebiten.NewImage(220, 140)
	body := color.NRGBA{68, 82, 102, 245}
	belly := color.NRGBA{185, 200, 215, 230}
	dark := color.NRGBA{35, 45, 60, 245}
	white := color.NRGBA{235, 240, 245, 255}

	fillPolygon(img, [][2]float32{{30, 70}, {4, 28}, {18, 60}, {10, 70}, {18, 80}, {4, 112}}, body)
	fillPolygon(img, [][2]float32{{30, 70}, {70, 40}, {120, 34}, {170, 40}, {200, 58}, {210, 70}, {200, 82}, {170, 100}, {120, 106}, {70, 98}, {30, 70}}, body)
	fillPolygon(img, [][2]float32{{70, 82}, {120, 96}, {170, 92}, {195, 82}, {195, 90}, {170, 100}, {120, 106}, {70, 98}, {50, 86}}, belly)
	fillPolygon(img, [][2]float32{{100, 40}, {125, 6}, {150, 44}}, body)
	fillPolygon(img, [][2]float32{{95, 90}, {65, 126}, {120, 100}}, dark)

	vector.StrokeLine(img, 148, 52, 143, 82, 2, dark, true)
	vector.StrokeLine(img, 158, 50, 153, 80, 2, dark, true)
	vector.StrokeLine(img, 178, 76, 208, 72, 3, dark, true)

	for i := 0; i < 4; i++ {
		tx := float32(182 + i*7)
		fillPolygon(img, [][2]float32{{tx, 74}, {tx + 2, 67}, {tx + 4, 74}}, white)
	}

	vector.FillCircle(img, 168, 62, 6, white, true)
	vector.FillCircle(img, 168, 62, 3, dark, true)
	return img
}

func createBarracudaTexture() *ebiten.Image {
	img := ebiten.NewImage(220, 140)
	body := color.NRGBA{120, 150, 130, 245}
	dark := color.NRGBA{60, 80, 70, 240}
	white := color.NRGBA{240, 250, 245, 255}
	stripe := color.NRGBA{50, 70, 60, 180}

	fillPolygon(img, [][2]float32{{20, 70}, {2, 45}, {16, 65}, {8, 70}, {16, 75}, {2, 95}}, body)
	fillPolygon(img, [][2]float32{{18, 70}, {50, 52}, {110, 48}, {160, 52}, {195, 62}, {210, 70}, {195, 78}, {160, 88}, {110, 92}, {50, 88}, {18, 70}}, body)

	for i := 0; i < 6; i++ {
		x := float32(55 + i*22)
		vector.StrokeLine(img, x, 56, x+2, 86, 2, stripe, true)
	}

	fillPolygon(img, [][2]float32{{175, 72}, {210, 64}, {212, 76}, {180, 84}}, dark)

	for i := 0; i < 5; i++ {
		tx := float32(185 + i*5)
		fillPolygon(img, [][2]float32{{tx, 70}, {tx + 1.5, 63}, {tx + 3, 70}}, white)
	}

	fillPolygon(img, [][2]float32{{100, 50}, {110, 40}, {125, 52}}, body)
	fillPolygon(img, [][2]float32{{100, 90}, {108, 100}, {122, 88}}, body)

	vector.FillCircle(img, 170, 62, 5, white, true)
	vector.FillCircle(img, 170, 62, 2.5, dark, true)
	return img
}

func createMorayTexture() *ebiten.Image {
	img := ebiten.NewImage(220, 140)
	body := color.NRGBA{40, 70, 45, 245}
	dark := color.NRGBA{18, 32, 22, 240}
	yellow := color.NRGBA{210, 200, 60, 240}
	white := color.NRGBA{240, 240, 230, 255}
	glow := color.NRGBA{180, 255, 120, 180}

	pts := [][2]float32{{20, 70}, {50, 40}, {90, 90}, {130, 42}, {165, 78}, {200, 50}}
	for i := 0; i < len(pts)-1; i++ {
		vector.StrokeLine(img, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 34, body, true)
	}
	for _, p := range pts {
		vector.FillCircle(img, p[0], p[1], 17, body, true)
	}
	for i := 0; i < len(pts)-1; i++ {
		mx := (pts[i][0] + pts[i+1][0]) / 2
		my := (pts[i][1] + pts[i+1][1]) / 2
		vector.FillCircle(img, mx, my, 8, yellow, true)
	}

	vector.FillCircle(img, 195, 55, 22, dark, true)
	vector.FillCircle(img, 200, 52, 15, color.RGBA{90, 15, 20, 255}, true)

	for i := 0; i < 5; i++ {
		tx := float32(188 + i*5)
		fillPolygon(img, [][2]float32{{tx, 42}, {tx + 2, 32}, {tx + 4, 42}}, white)
		fillPolygon(img, [][2]float32{{tx, 68}, {tx + 2, 78}, {tx + 4, 68}}, white)
	}

	vector.FillCircle(img, 178, 48, 4, glow, true)
	vector.FillCircle(img, 178, 48, 1.8, dark, true)
	return img
}

func createGiantSquidTexture() *ebiten.Image {
	img := ebiten.NewImage(220, 140)
	body := color.NRGBA{90, 20, 35, 245}
	dark := color.NRGBA{40, 8, 18, 240}
	white := color.NRGBA{245, 240, 240, 255}
	tent := color.NRGBA{110, 30, 50, 220}
	glow := color.NRGBA{255, 180, 100, 180}

	fillPolygon(img, [][2]float32{{20, 70}, {45, 40}, {95, 42}, {120, 65}, {120, 75}, {95, 98}, {45, 100}}, body)
	fillPolygon(img, [][2]float32{{25, 70}, {5, 40}, {40, 52}}, body)
	fillPolygon(img, [][2]float32{{25, 70}, {5, 100}, {40, 88}}, body)

	for i := 0; i < 6; i++ {
		yBase := float32(50 + i*8)
		yEnd := yBase + (float32(i)-2.5)*12
		vector.StrokeLine(img, 120, yBase, 215, yEnd, 4, tent, true)
		for j := 0; j < 3; j++ {
			t := float32(j+1) / 4.0
			x := 120 + t*95
			y := yBase + t*(yEnd-yBase)
			vector.FillCircle(img, x, y, 2.5, glow, true)
		}
	}

	vector.FillCircle(img, 78, 70, 12, white, true)
	vector.FillCircle(img, 78, 70, 7, dark, true)
	vector.FillCircle(img, 76, 68, 2.5, white, true)
	vector.FillCircle(img, 55, 60, 6, dark, true)
	vector.FillCircle(img, 90, 55, 5, dark, true)
	vector.FillCircle(img, 95, 85, 6, dark, true)
	return img
}

func createSkeletalSharkTexture() *ebiten.Image {
	img := ebiten.NewImage(220, 140)
	bone := color.NRGBA{200, 210, 195, 240}
	dark := color.NRGBA{8, 14, 10, 255}
	glow := color.NRGBA{120, 255, 150, 220}
	shadow := color.NRGBA{60, 80, 65, 100}

	fillPolygon(img, [][2]float32{{30, 70}, {70, 42}, {120, 36}, {170, 42}, {200, 60}, {210, 70}, {200, 80}, {170, 98}, {120, 104}, {70, 96}, {30, 70}}, shadow)

	for i := 0; i < 8; i++ {
		x := float32(50 + i*20)
		vector.FillCircle(img, x, 70, 7, bone, true)
	}

	for i := 0; i < 7; i++ {
		x := float32(70 + i*18)
		vector.StrokeLine(img, x, 60, x-2, 92, 3, bone, true)
		vector.StrokeLine(img, x, 78, x+2, 106, 3, bone, true)
	}

	fillPolygon(img, [][2]float32{{170, 52}, {210, 64}, {208, 80}, {180, 88}, {165, 78}}, bone)
	vector.FillCircle(img, 190, 68, 8, dark, true)
	vector.FillCircle(img, 190, 68, 3, glow, true)
	vector.StrokeLine(img, 170, 82, 208, 80, 3, bone, true)

	for i := 0; i < 5; i++ {
		tx := float32(178 + i*6)
		fillPolygon(img, [][2]float32{{tx, 78}, {tx + 1.5, 72}, {tx + 3, 78}}, bone)
	}

	fillPolygon(img, [][2]float32{{30, 70}, {6, 42}, {20, 62}, {12, 70}, {20, 78}, {6, 98}}, bone)
	vector.StrokeLine(img, 100, 44, 125, 14, 4, bone, true)
	vector.StrokeLine(img, 125, 14, 148, 46, 4, bone, true)
	return img
}

func createFirewormTexture() *ebiten.Image {
	img := ebiten.NewImage(220, 140)
	body := color.NRGBA{140, 40, 15, 245}
	hot := color.NRGBA{255, 140, 40, 255}
	core := color.NRGBA{255, 230, 130, 255}
	dark := color.NRGBA{60, 20, 10, 240}

	pts := [][2]float32{{20, 90}, {50, 50}, {90, 80}, {130, 40}, {165, 80}, {200, 55}}

	for i := 0; i < len(pts)-1; i++ {
		vector.StrokeLine(img, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 34, color.NRGBA{255, 100, 30, 60}, true)
	}
	for i := 0; i < len(pts)-1; i++ {
		vector.StrokeLine(img, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 24, body, true)
	}
	for _, p := range pts {
		vector.FillCircle(img, p[0], p[1], 13, body, true)
		vector.FillCircle(img, p[0], p[1], 8, hot, true)
		vector.FillCircle(img, p[0], p[1], 4, core, true)
	}

	vector.FillCircle(img, 205, 52, 16, body, true)
	vector.FillCircle(img, 205, 52, 10, hot, true)
	fillPolygon(img, [][2]float32{{210, 42}, {220, 32}, {216, 44}}, dark)
	fillPolygon(img, [][2]float32{{210, 62}, {220, 72}, {216, 60}}, dark)
	vector.FillCircle(img, 200, 46, 3, core, true)
	vector.FillCircle(img, 200, 58, 3, core, true)
	return img
}

func createCrystalRayTexture() *ebiten.Image {
	img := ebiten.NewImage(220, 140)
	body := color.NRGBA{80, 40, 130, 230}
	bright := color.NRGBA{180, 130, 255, 240}
	crystal := color.NRGBA{100, 230, 255, 240}
	glow := color.NRGBA{150, 220, 255, 80}
	white := color.NRGBA{240, 250, 255, 255}

	vector.FillCircle(img, 110, 70, 65, glow, true)
	fillPolygon(img, [][2]float32{{110, 15}, {190, 70}, {150, 110}, {110, 125}, {70, 110}, {30, 70}}, body)
	fillPolygon(img, [][2]float32{{110, 15}, {190, 70}, {130, 70}}, bright)
	fillPolygon(img, [][2]float32{{110, 15}, {30, 70}, {90, 70}}, bright)

	for i := 0; i < 4; i++ {
		t := float32(i+1) / 5.0
		x1 := float32(110 + 80*t)
		y1 := float32(15 + 55*t)
		fillPolygon(img, [][2]float32{{x1 - 4, y1 - 4}, {x1 + 12, y1 - 8}, {x1 + 4, y1 + 4}}, crystal)
		x2 := float32(110 - 80*t)
		y2 := float32(15 + 55*t)
		fillPolygon(img, [][2]float32{{x2 + 4, y2 - 4}, {x2 - 12, y2 - 8}, {x2 - 4, y2 + 4}}, crystal)
	}

	fillPolygon(img, [][2]float32{{110, 40}, {125, 70}, {110, 100}, {95, 70}}, bright)
	fillPolygon(img, [][2]float32{{110, 40}, {115, 70}, {110, 100}, {105, 70}}, white)
	vector.StrokeLine(img, 110, 110, 110, 138, 4, body, true)

	vector.FillCircle(img, 95, 70, 4, white, true)
	vector.FillCircle(img, 125, 70, 4, white, true)
	vector.FillCircle(img, 95, 70, 2, body, true)
	vector.FillCircle(img, 125, 70, 2, body, true)
	return img
}

func createCrocodileTexture() *ebiten.Image {
	img := ebiten.NewImage(220, 140)
	body := color.NRGBA{50, 75, 45, 245}
	dark := color.NRGBA{20, 35, 18, 240}
	belly := color.NRGBA{100, 120, 80, 230}
	white := color.NRGBA{240, 235, 220, 255}
	gold := color.NRGBA{200, 170, 60, 220}

	fillPolygon(img, [][2]float32{{25, 70}, {5, 50}, {20, 68}, {15, 70}, {20, 72}, {5, 90}}, body)
	fillPolygon(img, [][2]float32{{20, 70}, {50, 52}, {100, 52}, {150, 55}, {190, 60}, {210, 68}, {210, 76}, {190, 82}, {150, 88}, {100, 90}, {50, 88}, {20, 70}}, body)
	fillPolygon(img, [][2]float32{{50, 82}, {100, 88}, {150, 86}, {190, 82}, {195, 80}, {190, 82}, {150, 88}, {100, 90}, {50, 88}, {30, 80}}, belly)

	for i := 0; i < 8; i++ {
		x := float32(55 + i*18)
		fillPolygon(img, [][2]float32{{x, 52}, {x + 4, 42}, {x + 8, 54}}, dark)
	}

	fillPolygon(img, [][2]float32{{70, 84}, {60, 108}, {85, 92}}, body)
	fillPolygon(img, [][2]float32{{130, 84}, {140, 108}, {118, 92}}, body)
	fillPolygon(img, [][2]float32{{150, 66}, {210, 64}, {210, 70}, {150, 70}}, body)
	fillPolygon(img, [][2]float32{{150, 74}, {205, 76}, {205, 82}, {150, 80}}, body)

	for i := 0; i < 6; i++ {
		tx := float32(160 + i*8)
		fillPolygon(img, [][2]float32{{tx, 70}, {tx + 1.5, 66}, {tx + 3, 70}}, white)
		fillPolygon(img, [][2]float32{{tx + 2, 74}, {tx + 3.5, 78}, {tx + 5, 74}}, white)
	}

	vector.FillCircle(img, 175, 58, 5, gold, true)
	vector.FillCircle(img, 175, 58, 2.5, dark, true)
	vector.FillCircle(img, 200, 66, 2, dark, true)
	return img
}

func createMagmaWyrmTexture() *ebiten.Image {
	img := ebiten.NewImage(220, 140)
	body := color.NRGBA{35, 18, 15, 250}
	hot := color.NRGBA{255, 90, 20, 255}
	core := color.NRGBA{255, 220, 100, 255}
	glow := color.NRGBA{255, 60, 10, 80}
	white := color.NRGBA{255, 250, 220, 255}

	pts := [][2]float32{{20, 70}, {55, 45}, {95, 85}, {135, 45}, {170, 80}, {205, 55}}

	for i := 0; i < len(pts)-1; i++ {
		vector.StrokeLine(img, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 40, glow, true)
	}
	for i := 0; i < len(pts)-1; i++ {
		vector.StrokeLine(img, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 30, body, true)
	}

	fillPolygon(img, [][2]float32{{190, 42}, {220, 42}, {215, 60}, {220, 70}, {215, 86}, {185, 82}}, body)

	for i := 0; i < len(pts)-1; i++ {
		mx := (pts[i][0] + pts[i+1][0]) / 2
		my := (pts[i][1] + pts[i+1][1]) / 2
		vector.StrokeLine(img, mx-8, my-6, mx+8, my+6, 3, hot, true)
		vector.FillCircle(img, mx, my, 4, core, true)
	}

	vector.FillCircle(img, 208, 55, 12, hot, true)
	vector.FillCircle(img, 208, 55, 6, core, true)

	for i := 0; i < 4; i++ {
		tx := float32(200 + i*5)
		fillPolygon(img, [][2]float32{{tx, 46}, {tx + 1.5, 40}, {tx + 3, 46}}, white)
	}

	vector.FillCircle(img, 195, 48, 3.5, core, true)
	vector.FillCircle(img, 195, 62, 3.5, core, true)
	vector.FillCircle(img, 15, 70, 12, glow, true)
	vector.FillCircle(img, 12, 70, 6, core, true)
	return img
}
