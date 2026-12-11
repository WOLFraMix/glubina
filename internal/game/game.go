package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	ScreenWidth  = 540
	ScreenHeight = 960
)

type Particle struct {
	x, y  float64
	speed float64
	size  float32
	alpha uint8
}

type Game struct {
	scrollY    float64
	submarineY float64
	velocity   float64
	lightOn    bool
	particles  []Particle
	lightImage *ebiten.Image
}

func NewGame() *Game {
	g := &Game{
		// Батискаф теперь в верхней трети экрана (примерно 320px от верха)
		submarineY: ScreenHeight / 3,
		lightImage: createLightImage(),
	}

	for i := 0; i < 40; i++ {
		g.particles = append(g.particles, Particle{
			x:     rand.Float64() * ScreenWidth,
			y:     rand.Float64() * ScreenHeight,
			speed: 0.5 + rand.Float64()*2.0,
			size:  float32(1 + rand.Float64()*3),
			alpha: uint8(50 + rand.Intn(150)),
		})
	}
	return g
}

func (g *Game) Update() error {
	// Управление
	thrust := ebiten.IsKeyPressed(ebiten.KeySpace)                                   // Газ (вниз)
	brake := ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyDown) // Тормоз (вверх/замедление)
	g.lightOn = ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	// Физика скорости
	if thrust {
		g.velocity += 0.2 // Разгон
	} else if brake {
		g.velocity -= 0.4 // Резкое торможение (даже в минус, чтобы всплыть)
	} else {
		// Плавное возвращение к базовой скорости, если ничего не нажато
		if g.velocity > 2.0 {
			g.velocity -= 0.05
		} else if g.velocity < 2.0 {
			g.velocity += 0.05
		}
	}

	// Ограничиваем скорость (от легкого всплытия до максимального погружения)
	if g.velocity < -2.0 {
		g.velocity = -2.0
	}
	if g.velocity > 10.0 {
		g.velocity = 10.0
	}

	g.scrollY += g.velocity

	// Визуальное движение батискафа на экране
	// При разгоне он "проваливается" вниз, при торможении — поднимается вверх
	targetY := float64(ScreenHeight / 3) // Базовая позиция
	if thrust {
		targetY = float64(ScreenHeight / 2) // Опускается при разгоне
	} else if brake {
		targetY = float64(ScreenHeight / 6) // Поднимается при торможении
	}

	// Плавно интерполируем позицию к целевой
	g.submarineY += (targetY - g.submarineY) * 0.1

	// Обновление пузырьков
	for i := range g.particles {
		g.particles[i].y -= g.particles[i].speed + g.velocity*0.5
		if g.particles[i].y < -10 {
			g.particles[i].y = ScreenHeight + 10
			g.particles[i].x = rand.Float64() * ScreenWidth
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// 1. Фон
	depth := g.scrollY / 100.0
	bgB := math.Max(15, 80-depth) // Темнеет с глубиной
	screen.Fill(color.RGBA{R: 5, G: 10, B: uint8(bgB), A: 255})

	// 2. Пузырьки
	for _, p := range g.particles {
		c := color.RGBA{R: 150, G: 220, B: 255, A: p.alpha}
		vector.DrawFilledCircle(screen, float32(p.x), float32(p.y), p.size, c, true)
	}

	// 3. Батискаф
	cx := float32(ScreenWidth) / 2
	cy := float32(g.submarineY)

	// Корпус
	vector.DrawFilledCircle(screen, cx, cy, 30, color.RGBA{R: 60, G: 70, B: 90, A: 255}, true)
	// Иллюминатор
	vector.DrawFilledCircle(screen, cx, cy-5, 14, color.RGBA{R: 120, G: 200, B: 255, A: 255}, true)
	// Двигатель
	vector.FillRect(screen, cx-15, cy+20, 30, 15, color.RGBA{R: 40, G: 50, B: 70, A: 255}, true)

	// 4. Мягкий прожектор
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		// ИСПОЛЬЗУЕМ АДДИТИВНОЕ СМЕШИВАНИЕ (свет складывается с тьмой)
		op.Blend = ebiten.BlendLighter
		op.ColorScale.ScaleAlpha(0.6) // Делаем свет полупрозрачным (60% от яркости)

		// Позиционируем свет так, чтобы он светил вперед и немного вниз
		op.GeoM.Translate(float64(cx)-250, float64(cy)-150)
		screen.DrawImage(g.lightImage, op)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

// createLightImage создает мягкий радиальный градиент.
func createLightImage() *ebiten.Image {
	size := 500
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				// Чем дальше от центра, тем прозрачнее
				alpha := 1.0 - (dist / center)
				alpha = math.Pow(alpha, 2.5) // Степень делает края еще более мягкими

				// Цвет: холодный, слегка зеленовато-голубой (как у галогеновой лампы)
				// Мы задаем белый цвет, но с разной прозрачностью, чтобы BlendLighter работал корректно
				img.Set(x, y, color.RGBA{R: 200, G: 255, B: 255, A: uint8(alpha * 255)})
			}
		}
	}
	return img
}
