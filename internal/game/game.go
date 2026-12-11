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

// Monster описывает подводное существо.
type Monster struct {
	x, y   float64
	vx, vy float64
	radius float32
	isLure bool // имеет ли приманку (светится)
}

type Game struct {
	scrollY      float64
	subX, subY   float64
	subVX, subVY float64
	lightOn      bool
	particles    []Particle
	monsters     []Monster
	lightImage   *ebiten.Image
}

func NewGame() *Game {
	g := &Game{
		// Батискаф стартует по центру
		subX:       float64(ScreenWidth / 2),
		subY:       float64(ScreenHeight / 2),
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
	// Плавное управление (WASD)
	const accel = 0.5
	const friction = 0.92

	if ebiten.IsKeyPressed(ebiten.KeyW) {
		g.subVY -= accel
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		g.subVY += accel
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.subVX -= accel
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		g.subVX += accel
	}

	// Сопротивление воды (затухание скорости)
	g.subVX *= friction
	g.subVY *= friction

	// Обновление позиции
	g.subX += g.subVX
	g.subY += g.subVY

	// Ограничиваем движение рамками экрана (чтобы не улететь)
	if g.subX < 40 {
		g.subX = 40
		g.subVX = 0
	}
	if g.subX > ScreenWidth-40 {
		g.subX = ScreenWidth - 40
		g.subVX = 0
	}
	if g.subY < 100 {
		g.subY = 100
		g.subVY = 0
	}
	if g.subY > ScreenHeight-150 {
		g.subY = ScreenHeight - 150
		g.subVY = 0
	}

	// Прожектор
	g.lightOn = ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	// Фон всегда медленно плывет вниз (мы погружаемся)
	g.scrollY += 2.0

	// Обновление пузырьков
	for i := range g.particles {
		g.particles[i].y -= g.particles[i].speed + 2.0
		if g.particles[i].y < -10 {
			g.particles[i].y = ScreenHeight + 10
			g.particles[i].x = rand.Float64() * ScreenWidth
		}
	}

	// --- СПАВН И ЛОГИКА МОНСТРОВ ---
	// Шанс спавна нового монстра каждый кадр
	if rand.Float64() < 0.02 {
		g.monsters = append(g.monsters, Monster{
			x:      rand.Float64() * ScreenWidth,
			y:      -100,                       // Появляется над экраном
			vx:     (rand.Float64() - 0.5) * 2, // Случайное горизонтальное движение
			vy:     2.0 + rand.Float64()*2.0,
			radius: 15 + rand.Float32()*15,
			isLure: rand.Float64() < 0.5, // 50% шанс, что монстр светится
		})
	}

	// Обновление монстров
	for i := 0; i < len(g.monsters); i++ {
		m := &g.monsters[i]
		m.y += m.vy
		m.x += m.vx

		// Механика страха перед светом
		if m.isLure && g.lightOn {
			// Расстояние от батискафа до монстра
			dist := math.Hypot(m.x-g.subX, m.y-g.subY)
			if dist < 150 { // Если монстр в радиусе света
				// Он пугается и уплывает (в сторону и вверх)
				if m.x < g.subX {
					m.vx -= 0.5
				} else {
					m.vx += 0.5
				}
				m.vy += 0.5
			}
		}

		// Удаляем, если улетел далеко за экран
		if m.y > ScreenHeight+150 || m.x < -150 || m.x > ScreenWidth+150 {
			g.monsters = append(g.monsters[:i], g.monsters[i+1:]...)
			i--
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// 1. Фон
	screen.Fill(color.RGBA{R: 5, G: 10, B: 25, A: 255})

	// 2. Пузырьки
	for _, p := range g.particles {
		c := color.RGBA{R: 150, G: 220, B: 255, A: p.alpha}
		vector.DrawFilledCircle(screen, float32(p.x), float32(p.y), p.size, c, true)
	}

	// 3. Монстры
	for _, m := range g.monsters {
		if m.isLure {
			// Светящийся монстр (принимает нас за своего/боится)
			vector.DrawFilledCircle(screen, float32(m.x), float32(m.y), m.radius, color.RGBA{20, 60, 40, 200}, true)
			// Светящаяся приманка
			vector.DrawFilledCircle(screen, float32(m.x), float32(m.y)-m.radius, 6, color.RGBA{100, 255, 150, 255}, true)
		} else {
			// Темный монстр (опасен, не боится света)
			vector.DrawFilledCircle(screen, float32(m.x), float32(m.y), m.radius, color.RGBA{80, 20, 20, 220}, true)
		}
	}

	// 4. Батискаф (теперь рисуется на основе g.subX и g.subY)
	cx := float32(g.subX)
	cy := float32(g.subY)

	vector.DrawFilledCircle(screen, cx, cy, 30, color.RGBA{R: 60, G: 70, B: 90, A: 255}, true)
	vector.DrawFilledCircle(screen, cx, cy-5, 14, color.RGBA{R: 120, G: 200, B: 255, A: 255}, true)
	vector.FillRect(screen, cx-15, cy+20, 30, 15, color.RGBA{R: 40, G: 50, B: 70, A: 255}, true)

	// 5. Мягкий прожектор вокруг батискафа
	if g.lightOn {
		op := &ebiten.DrawImageOptions{}
		op.Blend = ebiten.BlendLighter
		// Центрируем свет ровно на батискафе (размер картинки 250x250)
		op.GeoM.Translate(float64(cx)-125, float64(cy)-125)
		screen.DrawImage(g.lightImage, op)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

// createLightImage создает мягкий радиальный градиент.
func createLightImage() *ebiten.Image {
	size := 250 // Уменьшили размер
	img := ebiten.NewImage(size, size)
	center := float64(size / 2)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < center {
				alpha := 1.0 - (dist / center)
				// Возводим в 4-ю степень для максимального рассеивания (мягкие края)
				alpha = math.Pow(alpha, 4.0)

				// Голубоватый оттенок, яркость снижена для атмосферности
				img.Set(x, y, color.RGBA{R: 150, G: 230, B: 255, A: uint8(alpha * 150)})
			}
		}
	}
	return img
}
