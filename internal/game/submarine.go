package game

import (
	"github.com/hajimehoshi/ebiten/v2"
)

func (g *Game) updateSubmarine() {
	accel := 0.15
	if g.attachedParasiteCount() > 0 {
		accel *= 0.55
	}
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
	op.GeoM.Translate(-70, -76)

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
