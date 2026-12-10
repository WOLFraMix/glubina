package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	screenWidth  = 480
	screenHeight = 640
)

// Game — основная структура, которая реализует интерфейс ebiten.Game.
type Game struct {
	// scrollY хранит текущее смещение фона для эффекта бесконечного скролла.
	scrollY float64
}

// Update вызывается 60 раз в секунду. Здесь мы обновляем логику игры.
func (g *Game) Update() error {
	// Увеличиваем смещение, чтобы фон "плыл" вверх. Это создаёт иллюзию погружения.
	g.scrollY += 1.5
	return nil
}

// Draw вызывается каждый кадр для отрисовки.
func (g *Game) Draw(screen *ebiten.Image) {
	// 1. Рисуем фон, имитирующий толщу воды.
	// Используем градиент из полос, чтобы смена цвета ощущалась плавной.
	bgColor := ebiten.ColorScale{}
	// Чем больше scrollY, тем темнее будет следующий цвет. Пока просто играем с оттенками синего.
	shade := uint8(50 + int(g.scrollY)%30) // Диапазон от 50 до 79
	bgColor.Scale(0, 0, float32(shade)/255.0, 1)
	screen.Fill(color.RGBA{R: 10, G: 20, B: int(shade), A: 255})

	// 2. Рисуем простые "частицы" или "светящиеся точки", которые движутся вверх.
	// Это будут наши первые "обитатели" или просто блики.
	// Пока рисуем их как точки через ebitenutil.
	for i := 0; i < 20; i++ {
		// Псевдослучайное расположение на основе индекса и scrollY.
		x := float64((i * 37) % int(screenWidth))
		y := float64((i*53 - int(g.scrollY)) % int(screenHeight))
		if y < 0 {
			y += screenHeight
		}
		ebitenutil.DrawRect(screen, x, y, 2, 2, color.RGBA{R: 100, G: 200, B: 255, A: 100})
	}

	// 3. Рисуем батискаф. Пока это прямоугольник, но в будущем заменим на спрайт.
	// Он находится в нижней части экрана и не двигается по вертикали.
	submarineX := float64(screenWidth/2 - 15)
	submarineY := float64(screenHeight - 80)
	ebitenutil.DrawRect(screen, submarineX, submarineY, 30, 50, color.RGBA{R: 200, G: 220, B: 255, A: 255})

	// 4. Выводим отладочную информацию.
	ebitenutil.DebugPrint(screen, "Glubina: Prototype\nPogruzhenie...")
}

// Layout возвращает логическое разрешение экрана.
func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Глубина (Прототип)")

	game := &Game{}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
