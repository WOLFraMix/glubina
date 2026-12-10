package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	ScreenWidth  = 480
	ScreenHeight = 640
)

// Game — основная структура, которая реализует интерфейс ebiten.Game.
type Game struct {
	scrollY float64
}

// NewGame создает и возвращает новый экземпляр игры.
func NewGame() *Game {
	return &Game{}
}

// Update вызывается 60 раз в секунду.
func (g *Game) Update() error {
	g.scrollY += 1.5
	return nil
}

// Draw вызывается каждый кадр для отрисовки.
func (g *Game) Draw(screen *ebiten.Image) {
	// ИСПРАВЛЕНО: shade уже имеет тип uint8, поэтому просто передаем его.
	shade := uint8(50 + int(g.scrollY)%30)

	// Фон (толща воды)
	screen.Fill(color.RGBA{R: 10, G: 20, B: shade, A: 255})

	// Частицы/обитатели
	for i := 0; i < 20; i++ {
		x := float64((i * 37) % ScreenWidth)
		y := float64((i*53 - int(g.scrollY)) % ScreenHeight)
		if y < 0 {
			y += ScreenHeight
		}
		ebitenutil.DrawRect(screen, x, y, 2, 2, color.RGBA{R: 100, G: 200, B: 255, A: 100})
	}

	// Батискаф
	submarineX := float64(ScreenWidth/2 - 15)
	submarineY := float64(ScreenHeight - 80)
	ebitenutil.DrawRect(screen, submarineX, submarineY, 30, 50, color.RGBA{R: 200, G: 220, B: 255, A: 255})

	// Отладочная информация
	ebitenutil.DebugPrint(screen, "Glubina: Prototype\nPogruzhenie...")
}

// Layout возвращает логическое разрешение экрана.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
