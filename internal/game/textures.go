package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	texFishLureCircle *ebiten.Image
	texFishDarkCircle *ebiten.Image
	texFishLureEel    *ebiten.Image
	texFishDarkEel    *ebiten.Image
	texFishLureRay    *ebiten.Image
	texFishDarkRay    *ebiten.Image
	texFishLureSquid  *ebiten.Image
	texFishDarkSquid  *ebiten.Image
	texAngler         *ebiten.Image
	texSubmarine      *ebiten.Image
	texRock           *ebiten.Image
)

func InitTextures() {
	texFishLureCircle = createCircleFishTexture(true)
	texFishDarkCircle = createCircleFishTexture(false)
	texFishLureEel = createEelTexture(true)
	texFishDarkEel = createEelTexture(false)
	texFishLureRay = createRayTexture(true)
	texFishDarkRay = createRayTexture(false)
	texFishLureSquid = createSquidTexture(true)
	texFishDarkSquid = createSquidTexture(false)
	texAngler = createAnglerTexture()
	texSubmarine = createSubmarineTexture()
	texRock = createRockTexture()
}

func fillPolygon(img *ebiten.Image, pts [][2]float32, clr color.Color) {
	if len(pts) < 3 {
		return
	}
	var p vector.Path
	p.MoveTo(pts[0][0], pts[0][1])
	for i := 1; i < len(pts); i++ {
		p.LineTo(pts[i][0], pts[i][1])
	}
	p.Close()

	op := &vector.DrawPathOptions{}
	op.AntiAlias = true
	op.ColorScale.ScaleWithColor(clr)
	vector.FillPath(img, &p, nil, op)
}

func createCircleFishTexture(isLure bool) *ebiten.Image {
	img := ebiten.NewImage(128, 128)

	var bodyClr, bellyClr, finClr, accentClr color.NRGBA
	if isLure {
		bodyClr = color.NRGBA{16, 70, 56, 245}
		bellyClr = color.NRGBA{30, 118, 92, 200}
		finClr = color.NRGBA{32, 112, 90, 165}
		accentClr = color.NRGBA{125, 255, 185, 255}
	} else {
		bodyClr = color.NRGBA{82, 18, 24, 245}
		bellyClr = color.NRGBA{52, 10, 14, 190}
		finClr = color.NRGBA{58, 12, 16, 185}
		accentClr = color.NRGBA{235, 65, 65, 255}
	}

	fillPolygon(img, [][2]float32{{52, 94}, {64, 124}, {76, 94}}, finClr)
	fillPolygon(img, [][2]float32{{52, 34}, {64, 4}, {76, 34}}, finClr)
	fillPolygon(img, [][2]float32{{34, 64}, {4, 46}, {30, 78}}, finClr)
	fillPolygon(img, [][2]float32{{94, 64}, {124, 46}, {98, 78}}, finClr)

	vector.FillCircle(img, 64, 64, 36, bodyClr, true)
	vector.FillCircle(img, 64, 72, 25, bellyClr, true)

	if isLure {
		spots := [][3]float32{
			{50, 72, 3}, {64, 78, 3.5}, {78, 72, 3}, {74, 58, 2.5}, {54, 58, 2.5},
		}
		for _, sp := range spots {
			vector.FillCircle(img, sp[0], sp[1], sp[2]+3, color.NRGBA{70, 230, 155, 75}, true)
			vector.FillCircle(img, sp[0], sp[1], sp[2], accentClr, true)
		}
		vector.StrokeLine(img, 64, 30, 76, 12, 2.5, color.NRGBA{95, 160, 140, 230}, true)
		vector.FillCircle(img, 77, 11, 10, color.NRGBA{80, 255, 170, 65}, true)
		vector.FillCircle(img, 77, 11, 5.5, accentClr, true)
		vector.FillCircle(img, 76, 10, 2.5, color.NRGBA{235, 255, 245, 255}, true)
	} else {
		for i := 0; i < 10; i++ {
			ang := float64(i) * math.Pi / 5
			x1 := float32(64 + math.Cos(ang)*33)
			y1 := float32(64 + math.Sin(ang)*33)
			x2 := float32(64 + math.Cos(ang)*44)
			y2 := float32(64 + math.Sin(ang)*44)
			vector.StrokeLine(img, x1, y1, x2, y2, 3, color.NRGBA{105, 24, 30, 235}, true)
		}
	}

	if isLure {
		vector.FillCircle(img, 46, 54, 6, color.NRGBA{5, 15, 15, 255}, true)
		vector.FillCircle(img, 44.5, 52.5, 2.2, color.NRGBA{170, 255, 215, 255}, true)
	} else {
		vector.FillCircle(img, 46, 54, 6.5, accentClr, true)
		vector.FillCircle(img, 45, 54, 2.8, color.NRGBA{20, 0, 0, 255}, true)
	}

	vector.StrokeLine(img, 40, 72, 58, 75, 2, color.NRGBA{10, 10, 12, 230}, true)
	if !isLure {
		fillPolygon(img, [][2]float32{{42, 72}, {46, 84}, {49, 73}}, color.NRGBA{225, 225, 215, 235})
		fillPolygon(img, [][2]float32{{52, 74}, {55, 85}, {58, 75}}, color.NRGBA{225, 225, 215, 235})
	}

	return img
}

func createEelTexture(isLure bool) *ebiten.Image {
	img := ebiten.NewImage(80, 240)

	var bodyClr, darkClr, accentClr color.NRGBA
	if isLure {
		bodyClr = color.NRGBA{16, 68, 54, 245}
		darkClr = color.NRGBA{8, 36, 28, 220}
		accentClr = color.NRGBA{125, 255, 185, 255}
	} else {
		bodyClr = color.NRGBA{74, 14, 20, 245}
		darkClr = color.NRGBA{42, 8, 12, 230}
		accentClr = color.NRGBA{230, 55, 55, 255}
	}

	pts := [][2]float32{
		{40, 34}, {34, 62}, {46, 92}, {34, 122}, {46, 152}, {36, 182}, {40, 210},
	}

	fillPolygon(img, [][2]float32{{34, 204}, {40, 234}, {46, 204}}, bodyClr)

	for i := 0; i < len(pts)-1; i++ {
		vector.StrokeLine(img, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 28, bodyClr, true)
	}
	for _, pt := range pts {
		vector.FillCircle(img, pt[0], pt[1], 14, bodyClr, true)
	}
	for i := 0; i < len(pts)-1; i++ {
		vector.StrokeLine(img, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 10, darkClr, true)
	}

	vector.FillCircle(img, 40, 34, 18, bodyClr, true)
	vector.FillCircle(img, 40, 34, 11, darkClr, true)

	if isLure {
		for i := 0; i < len(pts); i++ {
			vector.FillCircle(img, pts[i][0]-9, pts[i][1], 3, accentClr, true)
			vector.FillCircle(img, pts[i][0]+9, pts[i][1], 3, accentClr, true)
		}
		vector.StrokeLine(img, 40, 18, 48, 6, 2.2, color.NRGBA{95, 160, 140, 230}, true)
		vector.FillCircle(img, 49, 5, 7, color.NRGBA{80, 255, 170, 70}, true)
		vector.FillCircle(img, 49, 5, 4, accentClr, true)
		vector.FillCircle(img, 35, 32, 3.2, color.NRGBA{185, 255, 220, 255}, true)
		vector.FillCircle(img, 35, 32, 1.4, color.NRGBA{5, 15, 15, 255}, true)
	} else {
		for i := 1; i < len(pts)-1; i++ {
			mx := (pts[i][0] + pts[i+1][0]) / 2
			my := (pts[i][1] + pts[i+1][1]) / 2
			fillPolygon(img, [][2]float32{
				{mx - 7, my}, {mx, my - 14}, {mx + 7, my},
			}, color.NRGBA{48, 8, 12, 235})
		}
		vector.FillCircle(img, 35, 32, 4, accentClr, true)
		vector.FillCircle(img, 34.5, 32, 1.8, color.NRGBA{20, 0, 0, 255}, true)
		fillPolygon(img, [][2]float32{{32, 24}, {34, 12}, {37, 24}}, color.NRGBA{225, 225, 215, 240})
		fillPolygon(img, [][2]float32{{39, 23}, {42, 11}, {44, 23}}, color.NRGBA{225, 225, 215, 240})
		fillPolygon(img, [][2]float32{{46, 25}, {49, 15}, {50, 26}}, color.NRGBA{225, 225, 215, 240})
	}

	return img
}

// Скат: 160x120, центр (80,52), размах крыльев ~140
func createRayTexture(isLure bool) *ebiten.Image {
	img := ebiten.NewImage(160, 120)

	var bodyClr, bellyClr, edgeClr, accentClr color.NRGBA
	if isLure {
		bodyClr = color.NRGBA{16, 70, 56, 235}
		bellyClr = color.NRGBA{30, 118, 92, 190}
		edgeClr = color.NRGBA{32, 112, 90, 165}
		accentClr = color.NRGBA{125, 255, 185, 255}
	} else {
		bodyClr = color.NRGBA{82, 18, 24, 235}
		bellyClr = color.NRGBA{52, 10, 14, 185}
		edgeClr = color.NRGBA{58, 12, 16, 180}
		accentClr = color.NRGBA{235, 65, 65, 255}
	}

	// Хвост
	vector.StrokeLine(img, 80, 88, 80, 116, 4, bodyClr, true)

	// Крылья-ромб
	fillPolygon(img, [][2]float32{
		{80, 10}, {150, 52}, {120, 80}, {80, 88}, {40, 80}, {10, 52},
	}, bodyClr)

	// Светлая центральная часть
	fillPolygon(img, [][2]float32{
		{80, 22}, {122, 52}, {102, 70}, {80, 78}, {58, 70}, {38, 52},
	}, bellyClr)

	// Кончики крыльев
	fillPolygon(img, [][2]float32{{80, 10}, {150, 52}, {130, 52}, {80, 22}}, edgeClr)
	fillPolygon(img, [][2]float32{{80, 10}, {10, 52}, {30, 52}, {80, 22}}, edgeClr)

	if isLure {
		vector.FillCircle(img, 68, 36, 5.5, color.NRGBA{5, 15, 15, 255}, true)
		vector.FillCircle(img, 92, 36, 5.5, color.NRGBA{5, 15, 15, 255}, true)
		vector.FillCircle(img, 66, 34.5, 2, color.NRGBA{170, 255, 215, 255}, true)
		vector.FillCircle(img, 90, 34.5, 2, color.NRGBA{170, 255, 215, 255}, true)

		spots := [][3]float32{{60, 55, 3}, {80, 62, 3.5}, {100, 55, 3}, {80, 45, 2.5}}
		for _, sp := range spots {
			vector.FillCircle(img, sp[0], sp[1], sp[2]+3, color.NRGBA{70, 230, 155, 70}, true)
			vector.FillCircle(img, sp[0], sp[1], sp[2], accentClr, true)
		}

		vector.StrokeLine(img, 80, 12, 90, 2, 2.2, color.NRGBA{95, 160, 140, 220}, true)
		vector.FillCircle(img, 91, 1, 8, color.NRGBA{80, 255, 170, 65}, true)
		vector.FillCircle(img, 91, 1, 4.5, accentClr, true)
	} else {
		// Шипы по краям крыльев
		for i := 0; i < 6; i++ {
			t := float32(i) / 5
			x1 := float32(80 + 70*t)
			y1 := float32(10 + 42*t)
			vector.StrokeLine(img, x1, y1, x1+5, y1-6, 2, color.NRGBA{105, 24, 30, 220}, true)

			x2 := float32(80 - 70*t)
			y2 := float32(10 + 42*t)
			vector.StrokeLine(img, x2, y2, x2-5, y2-6, 2, color.NRGBA{105, 24, 30, 220}, true)
		}
		vector.FillCircle(img, 68, 36, 6, accentClr, true)
		vector.FillCircle(img, 92, 36, 6, accentClr, true)
		vector.FillCircle(img, 67, 36, 2.5, color.NRGBA{20, 0, 0, 255}, true)
		vector.FillCircle(img, 91, 36, 2.5, color.NRGBA{20, 0, 0, 255}, true)
	}

	return img
}

// Кальмар: 80x160, центр (40,78), мантия сверху, щупальца снизу
func createSquidTexture(isLure bool) *ebiten.Image {
	img := ebiten.NewImage(80, 160)

	var bodyClr, darkClr, accentClr color.NRGBA
	if isLure {
		bodyClr = color.NRGBA{16, 70, 56, 240}
		darkClr = color.NRGBA{8, 36, 28, 220}
		accentClr = color.NRGBA{125, 255, 185, 255}
	} else {
		bodyClr = color.NRGBA{78, 16, 22, 240}
		darkClr = color.NRGBA{42, 8, 12, 230}
		accentClr = color.NRGBA{230, 55, 55, 255}
	}

	// Мантия
	fillPolygon(img, [][2]float32{
		{40, 6}, {58, 42}, {56, 78}, {44, 96}, {36, 96}, {24, 78}, {22, 42},
	}, bodyClr)

	// Тёмная центральная полоса
	fillPolygon(img, [][2]float32{
		{40, 14}, {50, 44}, {48, 74}, {40, 88}, {32, 74}, {30, 44},
	}, darkClr)

	// Плавники-ушки
	fillPolygon(img, [][2]float32{{22, 42}, {6, 34}, {20, 56}}, bodyClr)
	fillPolygon(img, [][2]float32{{58, 42}, {74, 34}, {60, 56}}, bodyClr)

	if isLure {
		vector.FillCircle(img, 32, 82, 5, color.NRGBA{5, 15, 15, 255}, true)
		vector.FillCircle(img, 48, 82, 5, color.NRGBA{5, 15, 15, 255}, true)
		vector.FillCircle(img, 31, 81, 1.8, color.NRGBA{170, 255, 215, 255}, true)
		vector.FillCircle(img, 47, 81, 1.8, color.NRGBA{170, 255, 215, 255}, true)

		spots := [][3]float32{{40, 30, 2.5}, {34, 50, 2.2}, {46, 50, 2.2}, {40, 68, 2.5}}
		for _, sp := range spots {
			vector.FillCircle(img, sp[0], sp[1], sp[2]+2.5, color.NRGBA{70, 230, 155, 70}, true)
			vector.FillCircle(img, sp[0], sp[1], sp[2], accentClr, true)
		}

		vector.StrokeLine(img, 40, 8, 48, -2, 2, color.NRGBA{95, 160, 140, 220}, true)
		vector.FillCircle(img, 49, -3, 6, color.NRGBA{80, 255, 170, 65}, true)
		vector.FillCircle(img, 49, -3, 3.5, accentClr, true)
	} else {
		vector.FillCircle(img, 32, 82, 5.5, accentClr, true)
		vector.FillCircle(img, 48, 82, 5.5, accentClr, true)
		vector.FillCircle(img, 31, 82, 2.2, color.NRGBA{20, 0, 0, 255}, true)
		vector.FillCircle(img, 47, 82, 2.2, color.NRGBA{20, 0, 0, 255}, true)

		for i := 0; i < 3; i++ {
			y := float32(34 + i*14)
			vector.StrokeLine(img, 24, y, 14, y-4, 2.5, color.NRGBA{105, 24, 30, 220}, true)
			vector.StrokeLine(img, 56, y, 66, y-4, 2.5, color.NRGBA{105, 24, 30, 220}, true)
		}
	}

	// Щупальца
	tentacleClr := color.NRGBA{16, 70, 56, 220}
	if !isLure {
		tentacleClr = color.NRGBA{70, 14, 20, 220}
	}
	for i := -2; i <= 2; i++ {
		ai := i
		if ai < 0 {
			ai = -ai
		}
		xBase := float32(40 + i*5)
		xTip := xBase + float32(i)*3
		yTip := float32(150 - ai*8)
		vector.StrokeLine(img, xBase, 96, xTip, yTip, 3.2, tentacleClr, true)
		if isLure {
			vector.FillCircle(img, xTip, yTip, 2.5, accentClr, true)
		}
	}

	return img
}

func createAnglerTexture() *ebiten.Image {
	img := ebiten.NewImage(200, 200)

	vector.FillCircle(img, 152, 44, 24, color.NRGBA{70, 255, 150, 35}, true)
	vector.FillCircle(img, 152, 44, 14, color.NRGBA{90, 255, 165, 85}, true)
	vector.FillCircle(img, 152, 44, 7.5, color.NRGBA{150, 255, 195, 180}, true)
	vector.FillCircle(img, 152, 44, 3.8, color.NRGBA{235, 255, 245, 255}, true)

	vector.StrokeLine(img, 105, 76, 122, 52, 3.6, color.NRGBA{60, 85, 85, 255}, true)
	vector.StrokeLine(img, 122, 52, 142, 44, 3.0, color.NRGBA{75, 105, 105, 255}, true)
	vector.StrokeLine(img, 142, 44, 152, 44, 2.5, color.NRGBA{90, 130, 120, 255}, true)

	fillPolygon(img, [][2]float32{
		{135, 115}, {192, 95}, {178, 122}, {194, 155}, {130, 140},
	}, color.NRGBA{22, 12, 16, 230})
	fillPolygon(img, [][2]float32{
		{80, 70}, {105, 52}, {125, 72},
	}, color.NRGBA{26, 12, 16, 220})

	vector.FillCircle(img, 100, 118, 52, color.NRGBA{32, 14, 18, 255}, true)
	vector.FillCircle(img, 106, 130, 43, color.NRGBA{20, 8, 12, 200}, true)

	bumps := [][3]float32{
		{118, 95, 6}, {132, 115, 8}, {115, 140, 7}, {138, 138, 5}, {94, 85, 5},
	}
	for _, b := range bumps {
		vector.FillCircle(img, b[0], b[1], b[2], color.NRGBA{48, 22, 26, 150}, true)
	}

	vector.FillCircle(img, 74, 142, 30, color.NRGBA{8, 0, 2, 255}, true)
	vector.FillCircle(img, 70, 146, 22, color.NRGBA{2, 0, 0, 255}, true)

	for i := 0; i < 7; i++ {
		ang := math.Pi*0.85 + float64(i)*(math.Pi*0.55/6.0)
		baseX := float32(74 + math.Cos(ang)*34)
		baseY := float32(142 + math.Sin(ang)*34)
		tipX := float32(74 + math.Cos(ang)*21)
		tipY := float32(142 + math.Sin(ang)*21)
		perp := ang + math.Pi/2
		dx := float32(math.Cos(perp) * 4.5)
		dy := float32(math.Sin(perp) * 4.5)
		fillPolygon(img, [][2]float32{
			{baseX - dx, baseY - dy},
			{baseX + dx, baseY + dy},
			{tipX, tipY},
		}, color.NRGBA{215, 225, 215, 245})
	}

	for i := 0; i < 6; i++ {
		ang := math.Pi*0.35 - float64(i)*(math.Pi*0.45/5.0)
		baseX := float32(74 + math.Cos(ang)*32)
		baseY := float32(142 + math.Sin(ang)*32)
		tipX := float32(74 + math.Cos(ang)*20)
		tipY := float32(142 + math.Sin(ang)*20)
		perp := ang + math.Pi/2
		dx := float32(math.Cos(perp) * 4.0)
		dy := float32(math.Sin(perp) * 4.0)
		fillPolygon(img, [][2]float32{
			{baseX - dx, baseY - dy},
			{baseX + dx, baseY + dy},
			{tipX, tipY},
		}, color.NRGBA{200, 210, 200, 240})
	}

	vector.FillCircle(img, 68, 98, 7, color.NRGBA{160, 255, 205, 140}, true)
	vector.FillCircle(img, 68, 98, 4.5, color.NRGBA{190, 255, 220, 255}, true)
	vector.FillCircle(img, 67, 98, 2.2, color.NRGBA{10, 25, 20, 255}, true)

	return img
}

func createSubmarineTexture() *ebiten.Image {
	img := ebiten.NewImage(140, 160)

	vector.FillRect(img, 32, 114, 76, 8, color.NRGBA{26, 32, 44, 255}, true)
	vector.FillRect(img, 38, 128, 64, 7, color.NRGBA{22, 28, 38, 255}, true)

	vector.FillRect(img, 34, 98, 8, 48, color.NRGBA{34, 42, 58, 255}, true)
	vector.FillRect(img, 98, 98, 8, 48, color.NRGBA{34, 42, 58, 255}, true)

	vector.FillRect(img, 35, 104, 6, 14, color.NRGBA{150, 112, 62, 220}, true)
	vector.FillRect(img, 99, 104, 6, 14, color.NRGBA{150, 112, 62, 220}, true)
	vector.FillRect(img, 35, 128, 6, 14, color.NRGBA{150, 112, 62, 220}, true)
	vector.FillRect(img, 99, 128, 6, 14, color.NRGBA{150, 112, 62, 220}, true)

	vector.StrokeLine(img, 48, 102, 38, 116, 5, color.NRGBA{40, 50, 68, 255}, true)
	vector.StrokeLine(img, 92, 102, 102, 116, 5, color.NRGBA{40, 50, 68, 255}, true)

	vector.FillRect(img, 58, 118, 24, 16, color.NRGBA{30, 38, 52, 255}, true)
	vector.FillRect(img, 62, 122, 16, 8, color.NRGBA{120, 90, 50, 255}, true)
	vector.FillCircle(img, 70, 138, 7, color.NRGBA{80, 190, 240, 70}, true)
	vector.FillCircle(img, 70, 138, 3.5, color.NRGBA{170, 235, 255, 220}, true)

	vector.FillRect(img, 18, 78, 14, 18, color.NRGBA{32, 40, 54, 255}, true)
	vector.FillCircle(img, 25, 87, 6, color.NRGBA{20, 26, 36, 255}, true)
	vector.FillCircle(img, 25, 87, 3, color.NRGBA{100, 190, 235, 180}, true)

	vector.FillRect(img, 108, 78, 14, 18, color.NRGBA{32, 40, 54, 255}, true)
	vector.FillCircle(img, 115, 87, 6, color.NRGBA{20, 26, 36, 255}, true)
	vector.FillCircle(img, 115, 87, 3, color.NRGBA{100, 190, 235, 180}, true)

	vector.FillRect(img, 58, 34, 24, 14, color.NRGBA{44, 56, 76, 255}, true)
	vector.FillCircle(img, 70, 34, 12, color.NRGBA{52, 66, 88, 255}, true)
	vector.FillCircle(img, 70, 30, 7, color.NRGBA{30, 38, 52, 255}, true)
	vector.FillCircle(img, 70, 30, 5, color.NRGBA{70, 90, 118, 255}, true)

	vector.StrokeCircle(img, 70, 18, 5, 3, color.NRGBA{150, 120, 70, 255}, true)
	vector.StrokeLine(img, 70, 23, 70, 28, 3, color.NRGBA{150, 120, 70, 255}, true)

	vector.FillCircle(img, 72, 79, 36, color.NRGBA{14, 18, 28, 230}, true)
	vector.FillCircle(img, 70, 76, 35, color.NRGBA{38, 50, 70, 255}, true)
	vector.FillCircle(img, 67, 72, 31, color.NRGBA{62, 80, 108, 255}, true)
	vector.FillCircle(img, 63, 67, 24, color.NRGBA{84, 106, 138, 210}, true)

	fillPolygon(img, [][2]float32{
		{40, 82}, {100, 82}, {92, 104}, {48, 104},
	}, color.NRGBA{22, 28, 42, 120})

	vector.StrokeCircle(img, 70, 76, 29, 1.5, color.NRGBA{24, 32, 46, 180}, true)
	vector.StrokeLine(img, 42, 66, 98, 66, 1.4, color.NRGBA{24, 32, 46, 160}, true)
	vector.StrokeLine(img, 42, 86, 98, 86, 1.4, color.NRGBA{24, 32, 46, 160}, true)

	for i := 0; i < 12; i++ {
		ang := float64(i) * math.Pi * 2 / 12
		rx := float32(70 + math.Cos(ang)*31)
		ry := float32(76 + math.Sin(ang)*31)
		vector.FillCircle(img, rx, ry, 1.8, color.NRGBA{125, 150, 185, 220}, true)
	}

	vector.FillCircle(img, 70, 76, 20, color.NRGBA{22, 28, 40, 255}, true)
	vector.StrokeCircle(img, 70, 76, 20, 3, color.NRGBA{150, 115, 65, 255}, true)

	for i := 0; i < 8; i++ {
		ang := float64(i)*math.Pi/4 + 0.2
		bx := float32(70 + math.Cos(ang)*16.5)
		by := float32(76 + math.Sin(ang)*16.5)
		vector.FillCircle(img, bx, by, 1.4, color.NRGBA{110, 130, 160, 230}, true)
	}

	vector.FillCircle(img, 70, 76, 14.5, color.NRGBA{60, 135, 185, 255}, true)
	vector.FillCircle(img, 70, 76, 11.5, color.NRGBA{125, 210, 250, 255}, true)
	vector.FillCircle(img, 70, 76, 8, color.NRGBA{200, 245, 255, 255}, true)
	vector.FillCircle(img, 65, 71, 3.8, color.NRGBA{255, 255, 255, 220}, true)

	vector.FillCircle(img, 40, 76, 7.5, color.NRGBA{22, 28, 40, 255}, true)
	vector.FillCircle(img, 40, 76, 5, color.NRGBA{95, 185, 235, 255}, true)
	vector.FillCircle(img, 38.5, 74.5, 1.8, color.NRGBA{230, 250, 255, 220}, true)

	vector.FillCircle(img, 100, 76, 7.5, color.NRGBA{22, 28, 40, 255}, true)
	vector.FillCircle(img, 100, 76, 5, color.NRGBA{95, 185, 235, 255}, true)
	vector.FillCircle(img, 98.5, 74.5, 1.8, color.NRGBA{230, 250, 255, 220}, true)

	vector.FillRect(img, 44, 44, 10, 8, color.NRGBA{36, 44, 60, 255}, true)
	vector.FillCircle(img, 49, 48, 4.5, color.NRGBA{255, 230, 150, 235}, true)

	vector.FillRect(img, 86, 44, 10, 8, color.NRGBA{36, 44, 60, 255}, true)
	vector.FillCircle(img, 91, 48, 4.5, color.NRGBA{255, 230, 150, 235}, true)

	return img
}

func createRockTexture() *ebiten.Image {
	img := ebiten.NewImage(128, 128)
	r := rand.New(rand.NewSource(123))

	img.Fill(color.RGBA{16, 19, 28, 255})

	for i := 0; i < 90; i++ {
		x := float32(r.Intn(128))
		y := float32(r.Intn(128))
		rad := float32(6 + r.Intn(14))
		shade := uint8(18 + r.Intn(18))
		vector.FillCircle(img, x, y, rad, color.RGBA{shade, shade + 3, shade + 10, 180}, true)
	}

	for i := 0; i < 16; i++ {
		x1 := float32(r.Intn(128))
		y1 := float32(r.Intn(128))
		x2 := x1 + float32(r.Intn(50)-25)
		y2 := y1 + float32(r.Intn(50)-25)
		vector.StrokeLine(img, x1, y1, x2, y2, 1.5, color.RGBA{8, 10, 15, 220}, true)
		vector.StrokeLine(img, x1+1, y1+1, x2+1, y2+1, 1.0, color.RGBA{45, 52, 68, 120}, true)
	}

	return img
}
