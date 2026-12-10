package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	ScreenWidth  = 480
	ScreenHeight = 640
)

// Game — основная структура.
type Game struct {
	scrollY    float64
	submarineY float64
	velocity   float64
	lightOn    bool
}

// NewGame создает игру.
func NewGame() *Game {
	return &Game{
		submarineY: ScreenHeight - 120, // Начальная позиция батискафа
	}
}

func (g *Game) Update() error {
	// 1. Управление газом (Пробел).
	// Если зажат пробел — ускоряемся (фон движется быстрее, батискаф "трясется" от скорости).
	thrust := ebiten.IsKeyPressed(ebiten.KeySpace)

	// 2. Управление прожектором (Левый Shift или Левая Кнопка Мыши).
	g.lightOn = ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	// Физика скорости
	if thrust {
		g.velocity += 0.2 // Ускорение
	} else {
		g.velocity -= 0.1 // Затухание (сопротивление воды)
	}

	// Ограничиваем скорость
	if g.velocity < 1.0 {
		g.velocity = 1.0
	}
	if g.velocity > 8.0 {
		g.velocity = 8.0
	}

	// Двигаем фон
	g.scrollY += g.velocity

	// Батискаф немного смещается вверх, если мы жмем газ
	if thrust && g.submarineY > ScreenHeight-150 {
		g.submarineY -= 1.0
	} else if !thrust && g.submarineY < ScreenHeight-120 {
		g.submarineY += 0.5 // Возвращается обратно вниз
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// ИСПРАВЛЕНО: shade имеет тип uint8
	shade := uint8(50 + int(g.scrollY)%30)

	// Фон (толща воды)
	screen.Fill(color.RGBA{R: 10, G: 20, B: shade, A: 255})

	// Частицы/обитатели (используем vector.DrawFilledCircle вместо устаревшего DrawRect)
	for i := 0; i < 20; i++ {
		x := float32((i * 37) % ScreenWidth)
		y := float32((i*53 - int(g.scrollY)) % ScreenHeight)
		if y < 0 {
			y += ScreenHeight
		}
		// Рисуем круглые частицы
		vector.DrawFilledCircle(screen, x, y, 2, color.RGBA{R: 100, G: 200, B: 255, A: 100}, true)
	}

	// Батискаф (корпус)
	submarineX := float32(ScreenWidth/2 - 15)
	subY := float32(g.submarineY)
	vector.FillRect(screen, submarineX, subY, 30, 50, color.RGBA{R: 200, G: 220, B: 255, A: 255}, true)

	// Прожектор (если включен)
	if g.lightOn {
		// Рисуем светящийся круг перед батискафом
		lightColor := color.RGBA{R: 255, G: 255, B: 200, A: 50} // Полупрозрачный желтоватый свет
		vector.DrawFilledCircle(screen, submarineX+15, subY-30, 100, lightColor, true)
	} else {
		// Если прожектор выключен, над батискафом темно
		darkness := color.RGBA{R: 0, G: 0, B: 0, A: 150}
		vector.FillRect(screen, submarineX-50, subY-150, 130, 150, darkness, true)
	}

	// Отладочная информация
	status := "Pogruzhenie..."
	if g.lightOn {
		status = "Prozhektor: ON"
	}
	if ebiten.IsKeyPressed(ebiten.KeySpace) {
		status = "GAS!"
	}
	ebitenutil.DebugPrint(screen, "Glubina: Prototype\n"+status)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
