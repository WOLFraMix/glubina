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
	if texSubmarine != nil {
		op := &ebiten.DrawImageOptions{}
		// Центр корпуса в текстуре (70, 76)
		op.GeoM.Translate(g.subX-70, g.subY-76)
		// Легкий наклон при движении вбок
		if g.subVX < -0.4 {
			op.GeoM.Rotate(-0.12)
			op.GeoM.Translate(-15, 12)
		} else if g.subVX > 0.4 {
			op.GeoM.Rotate(0.12)
			op.GeoM.Translate(15, -12)
		}
		screen.DrawImage(texSubmarine, op)
	}
}
