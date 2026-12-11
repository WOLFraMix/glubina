package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *Game) drawHUD(screen *ebiten.Image) {
	// 1. Полоска здоровья (слева вверху)
	// Фон полоски
	vector.FillRect(screen, 20, 20, 200, 20, color.RGBA{50, 0, 0, 200}, true)
	// Само здоровье (красное)
	hpWidth := float32(g.HP) * 2.0 // 100 HP = 200px
	if hpWidth < 0 {
		hpWidth = 0
	}
	vector.FillRect(screen, 20, 20, hpWidth, 20, color.RGBA{200, 50, 50, 255}, true)

	// 2. Глубина (справа вверху)
	depthMeters := int(g.scrollY / 10) // Переводим пиксели в условные метры
	text := fmt.Sprintf("Depth: %d m\nHP: %d", depthMeters, g.HP)
	ebitenutil.DebugPrintAt(screen, text, ScreenWidth-150, 20)
}
