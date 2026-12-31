package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	ScreenWidth  = 540
	ScreenHeight = 960
)

const (
	StateMenu = iota
	StatePlaying
	StateGameOver
)

const (
	DiffEasy = iota
	DiffMedium
	DiffHard
)

type SpeedLine struct {
	x, y, length, speed float64
}

type Game struct {
	state        int
	difficulty   int
	biome        int
	tick         int
	scrollY      float64
	descentSpeed float64
	subX, subY   float64
	subVX, subVY float64
	lightOn      bool
	lightOnTimer int
	HP           int
	O2           float64
	iFrames      int

	sonarTimer    int
	sonarCooldown int
	sonarRadius   float64
	subSonarTimer int

	wallCooldown int
	itemTimer    int
	fogTimer     int

	particles    []Particle
	monsters     []Monster
	parasites    []Parasite
	items        []Item
	schools      []School
	fogs         []DarkFog
	walls        []Wall
	medusas      []Medusa
	fallingRocks []FallingRock
	leviathan    *Leviathan
	speedLines   []SpeedLine

	boss      *Boss
	bossShown [9]bool

	bones       []BoneSkeleton
	sulfurVents []SulfurVent
	crystals    []CrystalCluster
	ruins       []RuinPillar
	lavaCracks  []LavaCrack

	scores     []ScoreEntry
	lastResult ScoreEntry
	newRecord  bool

	shakeTimer  int
	shakeAmp    float64
	frameBuffer *ebiten.Image

	lightImage *ebiten.Image
}

func NewGame() *Game {
	vignetteImage = CreateVignette()
	CreateCracks()
	InitTextures()
	InitBossTextures()
	texGodRay = CreateGodRayTexture()
	texParasite = createParasiteTexture()

	g := &Game{
		state:       StateMenu,
		difficulty:  DiffEasy,
		lightImage:  CreateLightImage(),
		frameBuffer: ebiten.NewImage(ScreenWidth, ScreenHeight),
	}
	InitAudio()
	g.loadScores()
	g.Reset()
	return g
}

func (g *Game) Reset() {
	g.scrollY = 0
	g.descentSpeed = 0.45
	g.subX = float64(ScreenWidth / 2)
	g.subY = float64(ScreenHeight / 3)
	g.subVX = 0
	g.subVY = 0
	g.HP = 100
	g.O2 = 100
	g.iFrames = 0
	g.lightOnTimer = 0
	g.sonarTimer = 0
	g.sonarCooldown = 0
	g.sonarRadius = 0
	g.subSonarTimer = 0
	g.wallCooldown = 0
	g.itemTimer = 180
	g.fogTimer = 240
	g.shakeTimer = 0
	g.shakeAmp = 0
	g.biome = BiomeSunlight
	g.monsters = nil
	g.parasites = nil
	g.items = nil
	g.schools = nil
	g.fogs = nil
	g.walls = nil
	g.medusas = nil
	g.fallingRocks = nil
	g.leviathan = nil
	g.speedLines = nil
	g.boss = nil
	for i := range g.bossShown {
		g.bossShown[i] = false
	}
	g.bones = nil
	g.sulfurVents = nil
	g.crystals = nil
	g.ruins = nil
	g.lavaCracks = nil
	g.newRecord = false

	g.particles = nil
	for i := 0; i < 45; i++ {
		g.particles = append(g.particles, NewParticle())
	}
}

func (g *Game) Update() error {
	g.tick++
	g.updateParticles()

	switch g.state {
	case StateMenu:
		if inpututil.IsKeyJustPressed(ebiten.KeyW) || inpututil.IsKeyJustPressed(ebiten.KeyUp) ||
			inpututil.IsKeyJustPressed(ebiten.KeyS) || inpututil.IsKeyJustPressed(ebiten.KeyDown) ||
			inpututil.IsKeyJustPressed(ebiten.KeyA) || inpututil.IsKeyJustPressed(ebiten.KeyD) ||
			inpututil.IsKeyJustPressed(ebiten.KeyLeft) || inpututil.IsKeyJustPressed(ebiten.KeyRight) {
			g.difficulty = (g.difficulty + 1) % 3
		}
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.Reset()
			g.state = StatePlaying
		}
	case StatePlaying:
		g.updatePlaying()
	case StateGameOver:
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.state = StateMenu
		}
	}
	return nil
}

func (g *Game) updatePlaying() {
	if g.iFrames > 0 {
		g.iFrames--
	}
	if g.sonarCooldown > 0 {
		g.sonarCooldown--
	}
	if g.subSonarTimer > 0 {
		g.subSonarTimer--
	}
	if g.wallCooldown > 0 {
		g.wallCooldown--
	}
	if g.shakeTimer > 0 {
		g.shakeTimer--
	}

	g.lightOn = ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if g.lightOn {
		g.lightOnTimer++
		hasAngler := false
		for _, m := range g.monsters {
			if m.isAngler {
				hasAngler = true
				break
			}
		}
		if !hasAngler && g.lightOnTimer >= 60 {
			vx := 1.0
			x := -100.0
			if rand.Float64() < 0.5 {
				vx = -1.0
				x = float64(ScreenWidth) + 100
			}
			g.monsters = append(g.monsters, Monster{
				x: x, y: 120 + rand.Float64()*350, vx: vx, vy: 0,
				radius: 50, isLure: true, shape: 2, isAngler: true,
			})
		}
	} else {
		g.lightOnTimer = 0
	}

	if g.sonarTimer > 0 {
		g.sonarTimer--
		g.sonarRadius += 10.0

		for i := range g.monsters {
			m := &g.monsters[i]
			dist := math.Hypot(m.x-g.subX, m.y-g.subY)
			hitRange := 40.0
			if m.shape != 0 && !m.isAngler {
				hitRange = 70.0
			}
			if math.Abs(dist-g.sonarRadius) < hitRange {
				m.sonarHitTimer = 120
			}
		}

		for i := range g.fallingRocks {
			r := &g.fallingRocks[i]
			dist := math.Hypot(r.x-g.subX, r.y-g.subY)
			if math.Abs(dist-g.sonarRadius) < 50 {
				r.sonarHitTimer = 120
			}
		}

		for i := range g.parasites {
			p := &g.parasites[i]
			dist := math.Hypot(p.x-g.subX, p.y-g.subY)
			if math.Abs(dist-g.sonarRadius) < 60 {
				if p.attached {
					g.detachParasite(p, true)
				} else if p.detachTimer <= 0 {
					ang := math.Atan2(p.y-g.subY, p.x-g.subX)
					p.vx = math.Cos(ang) * 3.2
					p.vy = math.Sin(ang)*3.2 - 0.8
					p.detachTimer = 70
				}
			}
		}

		if g.boss != nil {
			dist := math.Hypot(g.boss.x-g.subX, g.boss.y-g.subY)
			if math.Abs(dist-g.sonarRadius) < 90 {
				g.boss.sonarHitTimer = 120
			}
		}
	}

	if ebiten.IsKeyPressed(ebiten.KeyE) && g.sonarCooldown == 0 {
		g.sonarTimer = 60
		g.sonarRadius = 40
		g.sonarCooldown = 240
		g.subSonarTimer = 120

		for i := range g.parasites {
			if g.parasites[i].attached {
				g.detachParasite(&g.parasites[i], true)
			}
		}
	}

	depth := g.scrollY / 10
	o2Rate := 0.025 + (depth/1000.0)*0.045
	if n := g.attachedParasiteCount(); n > 0 {
		o2Rate *= 1.0 + 0.65*float64(n)
	}
	g.O2 -= o2Rate
	if g.O2 <= 0 {
		g.HP = 0
	}

	descentSpeed := 0.45
	switch g.difficulty {
	case DiffEasy:
		descentSpeed = 0.45
	case DiffMedium:
		descentSpeed = 0.90
	case DiffHard:
		descentSpeed = 1.50
	}
	g.descentSpeed = descentSpeed
	g.scrollY += descentSpeed

	g.updateSpeedLines()
	g.updateSubmarine()
	g.updateMonsters()
	g.updateParasites()
	g.updateItems()
	g.updateSchools()
	g.updateFogs()
	g.updateWalls()
	g.updateBiome()

	monsterRate := 0.006
	if depth > 200 && depth < 500 {
		monsterRate = 0.010
	} else if depth >= 500 {
		monsterRate = 0.014
	}
	if g.difficulty == DiffHard {
		monsterRate *= 1.25
	}

	if rand.Float64() < monsterRate {
		g.SpawnMonster()
	}
	if rand.Float64() < 0.004 {
		g.SpawnSchool()
	}

	if depth > 150 && len(g.parasites) < 4 {
		pRate := 0.0022
		if depth > 500 {
			pRate = 0.0032
		}
		if rand.Float64() < pRate {
			g.SpawnParasite()
		}
	}

	g.itemTimer--
	if g.itemTimer <= 0 {
		if len(g.items) < 5 {
			g.SpawnItem()
		}
		if g.O2 < 40 {
			g.itemTimer = 85 + rand.Intn(45)
		} else {
			g.itemTimer = 230 + rand.Intn(140)
		}
	}

	if depth > 120 {
		g.fogTimer--
		if g.fogTimer <= 0 {
			maxFogs := 4
			if depth > 700 {
				maxFogs = 5
			}
			if len(g.fogs) < maxFogs {
				g.SpawnFog()
			}
			if depth > 700 {
				g.fogTimer = 240 + rand.Intn(180)
			} else {
				g.fogTimer = 360 + rand.Intn(240)
			}
		}
	}

	if depth > 500 && g.wallCooldown == 0 {
		lastWallFar := true
		if len(g.walls) > 0 {
			last := g.walls[len(g.walls)-1]
			if last.y > float64(ScreenHeight)-320 {
				lastWallFar = false
			}
		}
		if lastWallFar {
			g.SpawnWall()
			g.wallCooldown = 160
		}
	}

	if g.HP <= 0 {
		g.recordDiveResult()
		g.state = StateGameOver
	}
}

func (g *Game) updateSpeedLines() {
	factor := g.descentSpeed / 0.45
	if factor > 1.25 && len(g.speedLines) < 18 {
		spawnChance := 0.015 * (factor - 1.0)
		if rand.Float64() < spawnChance {
			g.speedLines = append(g.speedLines, SpeedLine{
				x:      rand.Float64() * float64(ScreenWidth),
				y:      float64(ScreenHeight) + 20,
				length: 25 + rand.Float64()*45*factor,
				speed:  (2.5 + rand.Float64()*2.0) * factor,
			})
		}
	}
	for i := 0; i < len(g.speedLines); i++ {
		l := &g.speedLines[i]
		l.y -= l.speed
		if l.y+l.length < -20 {
			g.speedLines = append(g.speedLines[:i], g.speedLines[i+1:]...)
			i--
		}
	}
}

func (g *Game) drawSpeedLines(screen *ebiten.Image) {
	if len(g.speedLines) == 0 {
		return
	}
	factor := g.descentSpeed / 0.45
	alpha := uint8(math.Min(75, 15+(factor-1.0)*25))
	c := color.NRGBA{140, 200, 255, alpha}
	for _, l := range g.speedLines {
		vector.StrokeLine(screen, float32(l.x), float32(l.y), float32(l.x), float32(l.y+l.length), 1.5, c, true)
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	switch g.state {
	case StateMenu:
		screen.Fill(color.RGBA{5, 10, 20, 255})
		g.drawParticles(screen)

		if texSubmarine != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(ScreenWidth/2-70, 150)
			screen.DrawImage(texSubmarine, op)
		}

		ebitenutil.DebugPrintAt(screen, "=== THE DEPTH ===", ScreenWidth/2-60, 90)
		ebitenutil.DebugPrintAt(screen, "WASD - Move\nSHIFT - Light\nE - Sonar", 40, 360)
		ebitenutil.DebugPrintAt(screen, "DIFFICULTY (W/S):", 40, 450)

		modes := []string{"Easy Mode", "Medium Mode", "Hard Mode"}
		for idx, name := range modes {
			prefix := "  "
			if idx == g.difficulty {
				prefix = "> "
			}
			ebitenutil.DebugPrintAt(screen, prefix+name, 55, 475+idx*22)
		}

		ebitenutil.DebugPrintAt(screen, "Press SPACE to Start", 40, 580)
		g.drawLeaderboard(screen, 300, 350, false)

	case StatePlaying:
		g.drawPlaying(screen)

	case StateGameOver:
		screen.Fill(color.RGBA{20, 0, 0, 255})
		g.drawParticles(screen)
		depth := g.lastResult.Depth
		ebitenutil.DebugPrintAt(screen, "GAME OVER", ScreenWidth/2-35, 90)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("DIVE RESULT: %d m", depth), ScreenWidth/2-85, 130)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Mode: %s   Zone: %s", g.lastResult.Mode, g.lastResult.Zone), ScreenWidth/2-120, 150)
		if g.newRecord {
			ebitenutil.DebugPrintAt(screen, "*** NEW RECORD! ***", ScreenWidth/2-85, 180)
		}
		g.drawLeaderboard(screen, ScreenWidth/2-100, 230, true)
		ebitenutil.DebugPrintAt(screen, "Press SPACE to return to menu", ScreenWidth/2-110, 450)
	}
}

func (g *Game) drawPlaying(screen *ebiten.Image) {
	useBuffer := g.shakeTimer > 0 && g.frameBuffer != nil
	var target *ebiten.Image = screen
	if useBuffer {
		target = g.frameBuffer
	}
	g.drawScene(target)
	if useBuffer {
		amp := g.shakeAmp * (float64(g.shakeTimer) / 18.0)
		if amp < 0.3 {
			amp = 0.3
		}
		shakeX := (rand.Float64() - 0.5) * amp * 2
		shakeY := (rand.Float64() - 0.5) * amp * 2
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(shakeX, shakeY)
		screen.DrawImage(g.frameBuffer, op)
	}
}

func (g *Game) drawScene(screen *ebiten.Image) {
	switch g.biome {
	case BiomeSunlight:
		screen.Fill(color.RGBA{10, 25, 50, 255})
		g.drawGodRays(screen)
		g.drawSeaweed(screen)
	case BiomeTwilight:
		screen.Fill(color.RGBA{5, 10, 25, 255})
	case BiomeAbyss:
		screen.Fill(color.RGBA{2, 0, 5, 255})
	case BiomeHadal:
		screen.Fill(color.RGBA{0, 0, 0, 255})
	case BiomeBoneField:
		screen.Fill(color.RGBA{4, 14, 10, 255})
	case BiomeSulfurVents:
		screen.Fill(color.RGBA{20, 8, 4, 255})
	case BiomeCrystalCaves:
		screen.Fill(color.RGBA{8, 4, 18, 255})
	case BiomeRuins:
		screen.Fill(color.RGBA{6, 10, 8, 255})
	case BiomeCore:
		screen.Fill(color.RGBA{25, 4, 2, 255})
	}

	switch g.biome {
	case BiomeBoneField:
		g.drawBones(screen)
	case BiomeSulfurVents:
		g.drawSulfurVents(screen)
	case BiomeCrystalCaves:
		g.drawCrystals(screen)
	case BiomeRuins:
		g.drawRuins(screen)
	case BiomeCore:
		g.drawLavaCracks(screen)
	}

	g.drawSpeedLines(screen)
	if g.biome == BiomeHadal {
		g.drawLeviathan(screen)
	}

	g.drawParticles(screen)
	g.drawSchools(screen)
	g.drawWalls(screen)
	g.drawItems(screen)
	g.drawMonsters(screen)
	g.drawMedusas(screen)
	g.drawFallingRocks(screen)

	// Босс рисуется после мелкой фауны, перед батискафом
	g.drawBoss(screen)

	g.drawSubmarine(screen)
	g.drawParasites(screen)
	g.drawFogs(screen)
	g.drawLight(screen)
	g.drawSonarOverlays(screen)

	g.drawEffects(screen)
	g.drawHUD(screen)
}

func (g *Game) drawSonarOverlays(screen *ebiten.Image) {
	if g.sonarTimer > 0 {
		vector.StrokeCircle(screen, float32(g.subX), float32(g.subY), float32(g.sonarRadius), 2, color.RGBA{0, 255, 255, 100}, true)
	}
	if g.subSonarTimer > 0 {
		vector.StrokeCircle(screen, float32(g.subX), float32(g.subY), 40, 2, color.RGBA{0, 255, 255, 255}, true)
	}

	if g.sonarTimer > 0 || g.subSonarTimer > 0 {
		sonarColor := color.RGBA{0, 255, 255, 140}
		for _, w := range g.walls {
			yBase := float32(w.y)
			for i := 0; i < len(w.points)-1; i++ {
				pt1 := w.points[i]
				pt2 := w.points[i+1]
				var x1, x2 float32
				if w.isLeft {
					x1, x2 = pt1.depth, pt2.depth
				} else {
					x1, x2 = float32(ScreenWidth)-pt1.depth, float32(ScreenWidth)-pt2.depth
				}
				vector.StrokeLine(screen, x1, yBase+pt1.dy, x2, yBase+pt2.dy, 2, sonarColor, true)
			}
			if w.hasVent {
				var vx float32
				if w.isLeft {
					vx = w.ventPos[0]
				} else {
					vx = float32(ScreenWidth) - w.ventPos[0]
				}
				vy := yBase + w.ventPos[1]
				vector.StrokeCircle(screen, vx, vy, 14, 2, color.RGBA{0, 255, 255, 220}, true)
			}
			if w.hasThermal {
				var tx float32
				if w.isLeft {
					tx = w.thermalPos[0]
				} else {
					tx = float32(ScreenWidth) - w.thermalPos[0]
				}
				ty := yBase + w.thermalPos[1]
				vector.StrokeCircle(screen, tx, ty, 16, 2, color.RGBA{0, 255, 255, 240}, true)
				vector.StrokeCircle(screen, tx, ty, 26, 1.5, color.RGBA{0, 255, 255, 120}, true)
			}
		}
	}

	for _, m := range g.monsters {
		if m.sonarHitTimer > 0 {
			x := float32(m.x)
			y := float32(m.y)
			r := m.radius
			sonarColor := color.RGBA{0, 255, 255, 255}
			if m.isAngler {
				vector.StrokeCircle(screen, x, y, r, 3, sonarColor, true)
				scale := r / 52.0
				lureX := x + 52*scale
				lureY := y - 74*scale
				vector.StrokeLine(screen, x, y-r*0.72, lureX, lureY, 2, sonarColor, true)
				vector.StrokeCircle(screen, lureX, lureY, 8*scale+2, 2, sonarColor, true)
			} else {
				switch m.shape {
				case 0:
					vector.StrokeCircle(screen, x, y, r, 2, sonarColor, true)
				case 1:
					vector.StrokeRect(screen, x-r*0.35, y-r*1.8, r*0.7, r*3.6, 2, sonarColor, true)
					vector.StrokeCircle(screen, x, y-r*1.4, r*0.35, 2, sonarColor, true)
					vector.StrokeCircle(screen, x, y+r*1.5, r*0.25, 2, sonarColor, true)
				case 2:
					rx := r * 1.4
					ry := r * 0.85
					vector.StrokeLine(screen, x, y-ry, x+rx, y, 2, sonarColor, true)
					vector.StrokeLine(screen, x+rx, y, x, y+ry, 2, sonarColor, true)
					vector.StrokeLine(screen, x, y+ry, x-rx, y, 2, sonarColor, true)
					vector.StrokeLine(screen, x-rx, y, x, y-ry, 2, sonarColor, true)
					vector.StrokeLine(screen, x, y+ry, x, y+r*1.4, 2, sonarColor, true)
				case 3:
					cy := y - r*0.3
					vector.StrokeLine(screen, x, cy-r*1.1, x+r*0.65, cy-r*0.1, 2, sonarColor, true)
					vector.StrokeLine(screen, x+r*0.65, cy-r*0.1, x+r*0.4, cy+r*0.6, 2, sonarColor, true)
					vector.StrokeLine(screen, x+r*0.4, cy+r*0.6, x-r*0.4, cy+r*0.6, 2, sonarColor, true)
					vector.StrokeLine(screen, x-r*0.4, cy+r*0.6, x-r*0.65, cy-r*0.1, 2, sonarColor, true)
					vector.StrokeLine(screen, x-r*0.65, cy-r*0.1, x, cy-r*1.1, 2, sonarColor, true)
					for t := -1; t <= 1; t++ {
						vector.StrokeLine(screen, x+float32(t)*r*0.25, cy+r*0.6, x+float32(t)*r*0.3, cy+r*1.4, 2, sonarColor, true)
					}
				}
			}
		}
	}

	for _, r := range g.fallingRocks {
		if r.sonarHitTimer > 0 {
			vector.StrokeCircle(screen, float32(r.x), float32(r.y), r.radius, 2, color.RGBA{0, 255, 255, 220}, true)
		}
	}
	if g.sonarTimer > 0 || g.subSonarTimer > 0 {
		for _, p := range g.parasites {
			vector.StrokeCircle(screen, float32(p.x), float32(p.y), p.radius+3, 2, color.RGBA{255, 150, 50, 220}, true)
		}
	}

	// Контур босса от сонара
	g.drawBossSonar(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
