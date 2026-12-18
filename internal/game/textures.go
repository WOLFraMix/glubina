package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	texFishLureCircle *ebiten.Image
	texFishDarkCircle *ebiten.Image
	texFishLureEel    *ebiten.Image
	texFishDarkEel    *ebiten.Image
	texAngler         *ebiten.Image
)

func InitTextures() {
	texFishLureCircle = createCircleFishTexture(true)
	texFishDarkCircle = createCircleFishTexture(false)
	texFishLureEel = createEelTexture(true)
	texFishDarkEel = createEelTexture(false)
	texAngler = createAnglerTexture()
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
	img := ebiten.NewImage(96, 96)

	var bodyClr, finClr, accentClr color.NRGBA
	if isLure {
		bodyClr = color.NRGBA{18, 72, 58, 245}
		finClr = color.NRGBA{30, 110, 90, 150}
		accentClr = color.NRGBA{120, 255, 185, 255}
	} else {
		bodyClr = color.NRGBA{78, 18, 24, 245}
		finClr = color.NRGBA{50, 10, 14, 170}
		accentClr = color.NRGBA{220, 55, 55, 255}
	}

	// Плавники
	fillPolygon(img, [][2]float32{{40, 68}, {48, 90}, {56, 68}}, finClr)
	fillPolygon(img, [][2]float32{{40, 28}, {48, 10}, {56, 28}}, finClr)
	fillPolygon(img, [][2]float32{{26, 46}, {8, 34}, {24, 58}}, finClr)
	fillPolygon(img, [][2]float32{{70, 46}, {88, 34}, {72, 58}}, finClr)

	// Тело
	vector.FillCircle(img, 48, 48, 25, bodyClr, true)
	if isLure {
		vector.FillCircle(img, 48, 52, 17, color.NRGBA{30, 115, 90, 180}, true)
		vector.FillCircle(img, 48, 41, 19, color.NRGBA{10, 44, 36, 150}, true)
	} else {
		vector.FillCircle(img, 48, 52, 17, color.NRGBA{45, 10, 14, 190}, true)
		// Шипы по контуру
		for i := 0; i < 8; i++ {
			ang := float64(i) * math.Pi / 4
			x1 := float32(48 + math.Cos(ang)*22)
			y1 := float32(48 + math.Sin(ang)*22)
			x2 := float32(48 + math.Cos(ang)*31)
			y2 := float32(48 + math.Sin(ang)*31)
			vector.StrokeLine(img, x1, y1, x2, y2, 2.5, color.NRGBA{95, 22, 28, 230}, true)
		}
	}

	if isLure {
		// Светящиеся пятна на теле
		spots := [][3]float32{
			{38, 54, 2.5}, {48, 58, 3}, {58, 54, 2.5}, {56, 44, 2},
		}
		for _, sp := range spots {
			vector.FillCircle(img, sp[0], sp[1], sp[2]+2.5, color.NRGBA{70, 220, 150, 70}, true)
			vector.FillCircle(img, sp[0], sp[1], sp[2], accentClr, true)
		}
		// Стебелёк с приманкой сверху
		vector.StrokeLine(img, 48, 26, 56, 12, 2.2, color.NRGBA{90, 150, 130, 220}, true)
		vector.FillCircle(img, 57, 11, 8, color.NRGBA{80, 255, 170, 60}, true)
		vector.FillCircle(img, 57, 11, 4.5, accentClr, true)
		vector.FillCircle(img, 56, 10, 2, color.NRGBA{230, 255, 240, 255}, true)
	}

	// Глаз
	if isLure {
		vector.FillCircle(img, 36, 42, 4.5, color.NRGBA{5, 15, 15, 255}, true)
		vector.FillCircle(img, 35, 41, 1.8, color.NRGBA{160, 255, 210, 255}, true)
	} else {
		vector.FillCircle(img, 36, 42, 5, accentClr, true)
		vector.FillCircle(img, 35, 42, 2.2, color.NRGBA{20, 0, 0, 255}, true)
	}

	// Рот / зубы
	vector.StrokeLine(img, 31, 54, 44, 56, 1.6, color.NRGBA{10, 10, 12, 220}, true)
	if !isLure {
		fillPolygon(img, [][2]float32{{32, 54}, {35, 61}, {37, 55}}, color.NRGBA{220, 220, 210, 230})
		fillPolygon(img, [][2]float32{{39, 56}, {41, 62}, {43, 56}}, color.NRGBA{220, 220, 210, 230})
	}

	return img
}

func createEelTexture(isLure bool) *ebiten.Image {
	img := ebiten.NewImage(80, 150)

	var bodyClr color.NRGBA
	if isLure {
		bodyClr = color.NRGBA{16, 64, 52, 245}
	} else {
		bodyClr = color.NRGBA{68, 14, 18, 245}
	}

	// Хвостовой плавник
	fillPolygon(img, [][2]float32{{34, 132}, {40, 148}, {46, 132}}, bodyClr)

	// Извилистое тело
	pts := [][2]float32{
		{40, 136}, {35, 116}, {45, 96}, {35, 76}, {45, 56}, {40, 38},
	}

	for i := 0; i < len(pts)-1; i++ {
		vector.StrokeLine(img, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 12, bodyClr, true)
	}
	for _, pt := range pts {
		vector.FillCircle(img, pt[0], pt[1], 6, bodyClr, true)
	}

	// Голова
	vector.FillCircle(img, 40, 36, 9.5, bodyClr, true)

	if isLure {
		bright := color.NRGBA{120, 255, 185, 255}
		for i := 0; i < len(pts)-1; i++ {
			// Светящиеся бока
			vector.FillCircle(img, pts[i][0]-5, pts[i][1], 2.2, bright, true)
			vector.FillCircle(img, pts[i][0]+5, pts[i][1], 2.2, bright, true)
		}
		// Приманка на голове
		vector.StrokeLine(img, 40, 27, 46, 16, 2, color.NRGBA{90, 150, 130, 220}, true)
		vector.FillCircle(img, 47, 15, 6, color.NRGBA{80, 255, 170, 70}, true)
		vector.FillCircle(img, 47, 15, 3.5, bright, true)
		// Глаз
		vector.FillCircle(img, 36, 34, 2.8, color.NRGBA{180, 255, 215, 255}, true)
		vector.FillCircle(img, 36, 34, 1.2, color.NRGBA{5, 15, 15, 255}, true)
	} else {
		// Тёмные дорсальные шипы
		for i := 0; i < len(pts)-1; i++ {
			mx := (pts[i][0] + pts[i+1][0]) / 2
			my := (pts[i][1] + pts[i+1][1]) / 2
			fillPolygon(img, [][2]float32{{mx - 5, my}, {mx, my - 9}, {mx + 5, my}}, color.NRGBA{45, 8, 12, 230})
		}
		// Красные глаза
		vector.FillCircle(img, 36, 34, 3.2, color.NRGBA{220, 50, 50, 255}, true)
		// Клыки
		fillPolygon(img, [][2]float32{{33, 28}, {35, 20}, {37, 28}}, color.NRGBA{220, 220, 215, 235})
		fillPolygon(img, [][2]float32{{39, 27}, {41, 19}, {43, 27}}, color.NRGBA{220, 220, 215, 235})
		fillPolygon(img, [][2]float32{{45, 29}, {47, 22}, {48, 30}}, color.NRGBA{220, 220, 215, 235})
	}

	return img
}

func createAnglerTexture() *ebiten.Image {
	img := ebiten.NewImage(200, 200)

	// Фоновое свечение приманки
	vector.FillCircle(img, 152, 44, 24, color.NRGBA{70, 255, 150, 35}, true)
	vector.FillCircle(img, 152, 44, 14, color.NRGBA{90, 255, 165, 85}, true)
	vector.FillCircle(img, 152, 44, 7.5, color.NRGBA{150, 255, 195, 180}, true)
	vector.FillCircle(img, 152, 44, 3.8, color.NRGBA{235, 255, 245, 255}, true)

	// Стебель приманки
	vector.StrokeLine(img, 105, 76, 122, 52, 3.6, color.NRGBA{60, 85, 85, 255}, true)
	vector.StrokeLine(img, 122, 52, 142, 44, 3.0, color.NRGBA{75, 105, 105, 255}, true)
	vector.StrokeLine(img, 142, 44, 152, 44, 2.5, color.NRGBA{90, 130, 120, 255}, true)

	// Хвостовой и спинной плавники
	fillPolygon(img, [][2]float32{
		{135, 115}, {192, 95}, {178, 122}, {194, 155}, {130, 140},
	}, color.NRGBA{22, 12, 16, 230})

	fillPolygon(img, [][2]float32{
		{80, 70}, {105, 52}, {125, 72},
	}, color.NRGBA{26, 12, 16, 220})

	// Тело
	vector.FillCircle(img, 102, 118, 54, color.NRGBA{32, 14, 18, 255}, true)
	vector.FillCircle(img, 108, 130, 45, color.NRGBA{20, 8, 12, 200}, true)

	// Шероховатости/пятна на коже
	bumps := [][3]float32{
		{120, 95, 6}, {135, 115, 8}, {118, 140, 7}, {140, 138, 5}, {95, 85, 5},
	}
	for _, b := range bumps {
		vector.FillCircle(img, b[0], b[1], b[2], color.NRGBA{48, 22, 26, 150}, true)
	}

	// Пасть (тёмная полость)
	vector.FillCircle(img, 76, 142, 30, color.NRGBA{8, 0, 2, 255}, true)
	vector.FillCircle(img, 72, 146, 22, color.NRGBA{2, 0, 0, 255}, true)

	// Зубы по дуге верхней челюсти
	for i := 0; i < 7; i++ {
		ang := math.Pi*0.85 + float64(i)*(math.Pi*0.55/6.0)
		baseX := float32(76 + math.Cos(ang)*34)
		baseY := float32(142 + math.Sin(ang)*34)
		tipX := float32(76 + math.Cos(ang)*21)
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

	// Зубы нижней челюсти
	for i := 0; i < 6; i++ {
		ang := math.Pi*0.35 - float64(i)*(math.Pi*0.45/5.0)
		baseX := float32(76 + math.Cos(ang)*32)
		baseY := float32(142 + math.Sin(ang)*32)
		tipX := float32(76 + math.Cos(ang)*20)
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

	// Глаз (бледный светящийся)
	vector.FillCircle(img, 68, 98, 7, color.NRGBA{160, 255, 205, 140}, true)
	vector.FillCircle(img, 68, 98, 4.5, color.NRGBA{190, 255, 220, 255}, true)
	vector.FillCircle(img, 67, 98, 2.2, color.NRGBA{10, 25, 20, 255}, true)

	return img
}
