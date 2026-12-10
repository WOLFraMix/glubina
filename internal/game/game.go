package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// Разрешение 540x960 (пропорции 9:16, как на смартфоне)
	ScreenWidth  = 540
	ScreenHeight = 960
)

// Particle описывает одну частицу (пузырек или светящуюся точку).
type Particle struct {
	x, y  float64
	speed float64
	size  float32
	alpha uint8
}

// Game — основная структура.
type Game struct {
	scrollY    float64
	submarineY float64
	velocity   float64
	lightOn    bool
	particles  []Particle
	lightImage *ebiten.Image // Заранее отрисованная текстура света
}

// NewGame создает игру.
func NewGame() *Game {
	g := &Game{
		submarineY: ScreenHeight - 200,
		lightImage: createLightImage(), // Генерируем мягкий свет
	}

	// Создаем 40 случайных частиц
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
	thrust := ebiten.IsKeyPressed(ebiten.KeySpace)
	g.lightOn = ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	// Физика движения
	if thrust {
		g.velocity += 0.2
	} else {
		g.velocity -= 0.1
	}

	if g.velocity < 1.0 {
		g.velocity = 1.0
	}
	if g.velocity > 8.0 {
		g.velocity = 8.0
	}

	g.scrollY += g.velocity

	if thrust && g.submarineY > ScreenHeight-280 {
		g.submarineY -= 1.5
	} else if !thrust && g.submarineY < ScreenHeight-200 {
		g.submarineY += 0.5
	}

	// Обновление пузырьков
	for i := range g.particles {
		g.particles[i].y -= g.particles[i].speed + g.velocity*0.3
		// Если пузырек улетел за верхний край, возвращаем его вниз со случайным X
		if g.particles[i].y < -10 {
			g.particles[i].y = ScreenHeight + 10
			g.particles[i].x = rand.Float64() * ScreenWidth
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// 1. Плавно темнеющий фон (больше никакого мигания)
	// Чем больше scrollY, тем ближе цвет к черному.
	depth := g.scrollY / 100.0
	bgB := math.Max(20, 100-depth) // Ограничиваем темноту
	screen.Fill(color.RGBA{R: 5, G: 10, B: uint8(bgB), A: 255})

	// 2. Рисуем частицы
	for _, p := range g.particles {
		c := color.RGBA{R: 150, G: 220, B: 255, A: p.alpha}
		vector.DrawFilledCircle(screen, float32(p.x), float32(p.y), p.size, c, true)
	}

	// 3. Рисуем батискаф
	cx := float32(ScreenWidth) / 2
	cy := float32(g.submarineY)

	// Корпус (круглый)
	vector.DrawFilledCircle(screen, cx, cy, 30, color.RGBA{R: 60, G: 70, B: 90, A: 255}, true)
	// Иллюминатор
	vector.DrawFilledCircle(screen, cx, cy-5, 14, color.RGBA{R: 120, G: 200, B: 255, A: 255}, true)
	// Сопло/двигатель снизу
	vector.FillRect(screen, cx-15, cy+20, 30, 15, color.RGBA{R: 40, G: 50, B: 70, A: 255}, true)

	// 4. Мягкий свет прожектора
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		op.Blend = ebiten.BlendLighter // Режим наложения: свет складывается с тьмой
		// Центрируем свет перед батискафом
		op.GeoM.Translate(float64(cx)-300, float64(cy)-350)
		screen.DrawImage(g.lightImage, op)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

// createLightImage создает радиальный градиент для мягкого свечения.
func createLightImage() *ebiten.Image {
	size := 600
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				alpha := 1.0 - (dist / center)
				// Возводим в степень, чтобы края были максимально мягкими и прозрачными
				alpha = math.Pow(alpha, 3.0)
				img.Set(x, y, color.RGBA{R: 200, G: 255, B: 255, A: uint8(alpha * 255)})
			}
		}
	}
	return img
}
