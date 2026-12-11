package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *Game) updateSubmarine() {
	// ОЧЕНЬ ПЛАВНОЕ УПРАВЛЕНИЕ
	const accel = 0.15
	const friction = 0.95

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

	g.subVX *= friction
	g.subVY *= friction

	g.subX += g.subVX
	g.subY += g.subVY

	// Ограничения экрана
	if g.subX < 50 {
		g.subX = 50
		g.subVX = 0
	}
	if g.subX > ScreenWidth-50 {
		g.subX = ScreenWidth - 50
		g.subVX = 0
	}
	if g.subY < 50 {
		g.subY = 50
		g.subVY = 0
	}
	if g.subY > ScreenHeight-100 {
		g.subY = ScreenHeight - 100
		g.subVY = 0
	}
}

func (g *Game) drawSubmarine(screen *ebiten.Image) {
	cx := float32(g.subX)
	cy := float32(g.subY)

	// УВЕЛИЧИЛИ РАЗМЕРЫ
	// Корпус
	vector.FillCircle(screen, cx, cy, 40, color.RGBA{60, 70, 90, 255}, true)
	// Иллюминатор
	vector.FillCircle(screen, cx, cy-8, 18, color.RGBA{120, 200, 255, 255}, true)
	// Двигатель
	vector.FillRect(screen, cx-20, cy+25, 40, 20, color.RGBA{40, 50, 70, 255}, true)
}
