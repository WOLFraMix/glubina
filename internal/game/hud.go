package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *Game) drawHUD(screen *ebiten.Image) {
	vector.FillRect(screen, 20, 20, 200, 15, color.RGBA{50, 0, 0, 200}, true)
	hpWidth := float32(g.HP) * 2.0
	vector.FillRect(screen, 20, 20, hpWidth, 15, color.RGBA{200, 50, 50, 255}, true)

	vector.FillRect(screen, 20, 45, 200, 15, color.RGBA{0, 30, 50, 200}, true)
	o2Width := float32(g.O2) * 2.0
	vector.FillRect(screen, 20, 45, o2Width, 15, color.RGBA{50, 150, 255, 255}, true)

	depthMeters := int(g.scrollY / 10)

	// Определяем название зоны
	zoneName := "Sunlight Zone"
	if depthMeters >= 200 && depthMeters < 500 {
		zoneName = "Twilight Zone"
	} else if depthMeters >= 500 {
		zoneName = "THE ABYSS"
	}

	text := fmt.Sprintf("%s\nDepth: %d m\nHP: %d\nO2: %.0f%%", zoneName, depthMeters, g.HP, g.O2)

	if g.sonarCooldown == 0 {
		text += "\nSONAR: [E] READY"
	} else {
		text += "\nSONAR: COOLDOWN"
	}

	ebitenutil.DebugPrintAt(screen, text, ScreenWidth-150, 20)
}
