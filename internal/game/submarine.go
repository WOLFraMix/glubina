package game

import (
	"github.com/hajimehoshi/ebiten/v2"
)

func (g *Game) updateSubmarine() {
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
	if texSubmarine == nil {
		return
	}

	op := &ebiten.DrawImageOptions{}

	// ИСПРАВЛЕНО: сначала переносим центр текстуры (70, 76) в (0,0),
	// затем поворачиваем вокруг центра, затем перемещаем в позицию батискафа.
	op.GeoM.Translate(-70, -76)

	// Очень лёгкий крен при боковом движении (строго вокруг центра, не ломает хитбокс)
	tilt := g.subVX * 0.05
	if tilt > 0.10 {
		tilt = 0.10
	} else if tilt < -0.10 {
		tilt = -0.10
	}
	op.GeoM.Rotate(tilt)

	op.GeoM.Translate(g.subX, g.subY)
	screen.DrawImage(texSubmarine, op)
}
