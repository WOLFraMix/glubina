package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *Game) updateSubmarine() {
	// ОЧЕНЬ ПЛАВНОЕ УПРАВЛЕНИЕ
	const accel = 0.15    // Меньше ускорение
	const friction = 0.95 // Больше сопротивление воды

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

	// Ограничения экрана (чтобы не улететь)
	if g.subX < 40 {
		g.subX = 40
		g.subVX = 0
	}
	if g.subX > ScreenWidth-40 {
		g.subX = ScreenWidth - 40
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

	vector.DrawFilledCircle(screen, cx, cy, 30, color.RGBA{60, 70, 90, 255}, true)
	vector.DrawFilledCircle(screen, cx, cy-5, 14, color.RGBA{120, 200, 255, 255}, true)
	vector.FillRect(screen, cx-15, cy+20, 30, 15, color.RGBA{40, 50, 70, 255}, true)
}
