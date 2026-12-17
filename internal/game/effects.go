package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type CrackSeg struct {
	x1, y1, x2, y2 float32
	thickness      float32
}

var vignetteImage *ebiten.Image
var crackSegs []CrackSeg
var crackNodes [][2]float32

func CreateVignette() *ebiten.Image {
	img := ebiten.NewImage(ScreenWidth, ScreenHeight)
	for y := 0; y < ScreenHeight; y++ {
		for x := 0; x < ScreenWidth; x++ {
			dx := (float64(x) - ScreenWidth/2) / (ScreenWidth / 2)
			dy := (float64(y) - ScreenHeight/2) / (ScreenHeight / 2)
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist > 0.62 {
				alpha := (dist - 0.62) / 0.38
				if alpha > 1 {
					alpha = 1
				}
				alpha = math.Pow(alpha, 2.2)
				img.Set(x, y, color.RGBA{0, 0, 0, uint8(alpha * 150)})
			}
		}
	}
	return img
}

// Генерируем разветвлённую сеть трещин (как на стекле иллюминатора)
func CreateCracks() {
	r := rand.New(rand.NewSource(77))
	crackSegs = nil
	crackNodes = nil

	// 6 точек удара по периметру экрана
	origins := [][2]float32{
		{20, 40}, {ScreenWidth - 20, 60},
		{15, ScreenHeight / 2}, {ScreenWidth - 15, ScreenHeight/2 - 40},
		{30, ScreenHeight - 50}, {ScreenWidth - 30, ScreenHeight - 30},
	}

	var growBranch func(x, y, angle float32, steps int, thick float32)
	growBranch = func(x, y, angle float32, steps int, thick float32) {
		cx, cy := x, y
		for i := 0; i < steps; i++ {
			length := float32(18 + r.Intn(26))
			angle += float32((r.Float64() - 0.5) * 0.9) // Рваные изломы
			nx := cx + float32(math.Cos(float64(angle)))*length
			ny := cy + float32(math.Sin(float64(angle)))*length

			crackSegs = append(crackSegs, CrackSeg{
				x1: cx, y1: cy, x2: nx, y2: ny, thickness: thick,
			})
			crackNodes = append(crackNodes, [2]float32{nx, ny})

			// Ответвление (паутинка)
			if i > 0 && i < steps-1 && r.Float64() < 0.45 {
				subAngle := angle + float32((r.Float64()-0.5)*1.6)
				growBranch(nx, ny, subAngle, steps-i-1, thick*0.65)
			}
			cx, cy = nx, ny
		}
	}

	for _, o := range origins {
		ox, oy := o[0], o[1]
		// Вектор от края к центру экрана
		baseAngle := float32(math.Atan2(
			float64(ScreenHeight/2)-float64(oy),
			float64(ScreenWidth/2)-float64(ox),
		))
		branches := 2 + r.Intn(2)
		for b := 0; b < branches; b++ {
			ang := baseAngle + float32((r.Float64()-0.5)*1.1)
			growBranch(ox, oy, ang, 4+r.Intn(3), 2.2)
		}
	}
}

func (g *Game) drawEffects(screen *ebiten.Image) {
	if vignetteImage != nil {
		screen.DrawImage(vignetteImage, &ebiten.DrawImageOptions{})
	}

	if g.HP < 30 {
		severity := float64(30-g.HP) / 30.0
		if severity < 0.25 {
			severity = 0.25
		}

		// 1. Пульсирующая красная рамка опасности по краям
		pulse := 0.5 + 0.5*math.Sin(float64(g.tick)*0.18)
		borderAlpha := uint8((35 + 45*pulse) * severity)
		borderColor := color.NRGBA{R: 200, G: 20, B: 20, A: borderAlpha}
		bw := float32(14)
		vector.FillRect(screen, 0, 0, ScreenWidth, bw, borderColor, true)
		vector.FillRect(screen, 0, ScreenHeight-bw, ScreenWidth, bw, borderColor, true)
		vector.FillRect(screen, 0, 0, bw, ScreenHeight, borderColor, true)
		vector.FillRect(screen, ScreenWidth-bw, 0, bw, ScreenHeight, borderColor, true)

		// 2. Тени трещин (тёмная рефракция стекла)
		shadowColor := color.NRGBA{R: 0, G: 8, B: 20, A: uint8(160 * severity)}
		for _, s := range crackSegs {
			vector.StrokeLine(screen, s.x1+1.5, s.y1+1.5, s.x2+1.5, s.y2+1.5, s.thickness+1.5, shadowColor, true)
		}

		// 3. Светлые блики сколов
		coreColor := color.NRGBA{R: 170, G: 235, B: 255, A: uint8(200 * severity)}
		for _, s := range crackSegs {
			vector.StrokeLine(screen, s.x1, s.y1, s.x2, s.y2, s.thickness*0.7, coreColor, true)
		}

		// 4. Точечные сколы в узлах
		nodeColor := color.NRGBA{R: 220, G: 250, B: 255, A: uint8(220 * severity)}
		for _, n := range crackNodes {
			vector.FillCircle(screen, n[0], n[1], 2.2, nodeColor, true)
		}
	}
}
