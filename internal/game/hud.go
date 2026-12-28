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

	zoneName := "SUNLIGHT ZONE"
	switch g.biome {
	case BiomeSunlight:
		zoneName = "SUNLIGHT ZONE"
	case BiomeTwilight:
		zoneName = "TWILIGHT ZONE"
	case BiomeAbyss:
		zoneName = "THE ABYSS"
	case BiomeHadal:
		zoneName = "HADAL TRENCH"
	case BiomeBoneField:
		zoneName = "BONE FIELD"
	case BiomeSulfurVents:
		zoneName = "SULFUR VENTS"
	case BiomeCrystalCaves:
		zoneName = "CRYSTAL CAVES"
	case BiomeRuins:
		zoneName = "SUNKEN RUINS"
	case BiomeCore:
		zoneName = "THE CORE"
	}

	modeTag := "[EASY]"
	switch g.difficulty {
	case DiffEasy:
		modeTag = "[EASY]"
	case DiffMedium:
		modeTag = "[MEDIUM]"
	case DiffHard:
		modeTag = "[HARD]"
	}

	text := fmt.Sprintf("%s %s\nDepth: %d m\nHP: %d\nO2: %.0f%%", zoneName, modeTag, depthMeters, g.HP, g.O2)

	if g.sonarCooldown == 0 {
		text += "\nSONAR: [E] READY"
	} else {
		text += "\nSONAR: COOLDOWN"
	}

	if n := g.attachedParasiteCount(); n > 0 {
		text += fmt.Sprintf("\nPARASITES: %d !!", n)
	}

	ebitenutil.DebugPrintAt(screen, text, ScreenWidth-190, 20)
}
