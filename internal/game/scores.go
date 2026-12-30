package game

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const scoresFile = "scores.json"
const maxScores = 7

type ScoreEntry struct {
	Depth int    `json:"depth"`
	Mode  string `json:"mode"`
	Zone  string `json:"zone"`
	Date  string `json:"date"`
}

func (g *Game) loadScores() {
	data, err := os.ReadFile(scoresFile)
	if err != nil {
		g.scores = nil
		return
	}
	var list []ScoreEntry
	if err := json.Unmarshal(data, &list); err == nil {
		g.scores = list
	}
}

func (g *Game) saveScores() {
	data, err := json.MarshalIndent(g.scores, "", "  ")
	if err == nil {
		_ = os.WriteFile(scoresFile, data, 0644)
	}
}

func (g *Game) modeName() string {
	switch g.difficulty {
	case DiffEasy:
		return "EASY"
	case DiffMedium:
		return "MEDIUM"
	default:
		return "HARD"
	}
}

func (g *Game) zoneName() string {
	switch g.biome {
	case BiomeSunlight:
		return "SUNLIGHT"
	case BiomeTwilight:
		return "TWILIGHT"
	case BiomeAbyss:
		return "ABYSS"
	case BiomeHadal:
		return "HADAL"
	case BiomeBoneField:
		return "BONE FIELD"
	case BiomeSulfurVents:
		return "SULFUR"
	case BiomeCrystalCaves:
		return "CRYSTALS"
	case BiomeRuins:
		return "RUINS"
	case BiomeCore:
		return "THE CORE"
	default:
		return "UNKNOWN"
	}
}

// Вызывается при смерти батискафа
func (g *Game) recordDiveResult() {
	depth := int(g.scrollY / 10)
	entry := ScoreEntry{
		Depth: depth,
		Mode:  g.modeName(),
		Zone:  g.zoneName(),
		Date:  time.Now().Format("02.01 15:04"),
	}
	g.lastResult = entry

	// Проверяем, попал ли в топ
	g.newRecord = false
	if len(g.scores) < maxScores || depth > g.scores[len(g.scores)-1].Depth {
		g.newRecord = true
	}

	g.scores = append(g.scores, entry)
	sort.Slice(g.scores, func(i, j int) bool {
		return g.scores[i].Depth > g.scores[j].Depth
	})
	if len(g.scores) > maxScores {
		g.scores = g.scores[:maxScores]
	}
	g.saveScores()
}

// Отрисовка таблицы рекордов (используется в меню и Game Over)
func (g *Game) drawLeaderboard(screen *ebiten.Image, x, y int, showLast bool) {
	vector.FillRect(screen, float32(x-8), float32(y-8), 220, 170, color.NRGBA{5, 12, 22, 210}, true)
	vector.StrokeRect(screen, float32(x-8), float32(y-8), 220, 170, 1.5, color.NRGBA{60, 130, 170, 180}, true)

	ebitenutil.DebugPrintAt(screen, "=== TOP RECORDS ===", x, y)
	y += 18

	if len(g.scores) == 0 {
		ebitenutil.DebugPrintAt(screen, "No dives yet...", x, y+10)
		return
	}

	for i, s := range g.scores {
		line := fmt.Sprintf("%d. %4d m [%s] %s", i+1, s.Depth, s.Mode, s.Zone)
		ebitenutil.DebugPrintAt(screen, line, x, y)
		y += 15
		if i >= maxScores-1 {
			break
		}
	}

	if showLast && g.lastResult.Depth > 0 {
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Last dive: %d m (%s)", g.lastResult.Depth, g.lastResult.Mode), x, y+6)
	}
}
