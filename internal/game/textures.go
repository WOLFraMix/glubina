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
	texAngler         *ebiten.Image
	texSubmarine      *ebiten.Image
	texRock           *ebiten.Image
)

func InitTextures() {
	texFishLureCircle = createCircleFishTexture(true)
	texFishDarkCircle = createCircleFishTexture(false)
	texFishLureEel = createEelTexture(true)
	texFishDarkEel = createEelTexture(false)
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

// Круглая рыба: 128x128, тело радиусом 36 в центре (64,64)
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

	// Плавники
	fillPolygon(img, [][2]float32{{52, 94}, {64, 124}, {76, 94}}, finClr)
	fillPolygon(img, [][2]float32{{52, 34}, {64, 4}, {76, 34}}, finClr)
	fillPolygon(img, [][2]float32{{34, 64}, {4, 46}, {30, 78}}, finClr)
	fillPolygon(img, [][2]float32{{94, 64}, {124, 46}, {98, 78}}, finClr)

	// Тело (радиус 36, вписывается в сонар)
	vector.FillCircle(img, 64, 64, 36, bodyClr, true)
	vector.FillCircle(img, 64, 72, 25, bellyClr, true)

	if isLure {
		// Светящиеся пятна
		spots := [][3]float32{
			{50, 72, 3}, {64, 78, 3.5}, {78, 72, 3}, {74, 58, 2.5}, {54, 58, 2.5},
		}
		for _, sp := range spots {
			vector.FillCircle(img, sp[0], sp[1], sp[2]+3, color.NRGBA{70, 230, 155, 75}, true)
			vector.FillCircle(img, sp[0], sp[1], sp[2], accentClr, true)
		}
		// Приманка на стебельке
		vector.StrokeLine(img, 64, 30, 76, 12, 2.5, color.NRGBA{95, 160, 140, 230}, true)
		vector.FillCircle(img, 77, 11, 10, color.NRGBA{80, 255, 170, 65}, true)
		vector.FillCircle(img, 77, 11, 5.5, accentClr, true)
		vector.FillCircle(img, 76, 10, 2.5, color.NRGBA{235, 255, 245, 255}, true)
	} else {
		// Шипы по контуру (не выходят далеко за радиус 36)
		for i := 0; i < 10; i++ {
			ang := float64(i) * math.Pi / 5
			x1 := float32(64 + math.Cos(ang)*33)
			y1 := float32(64 + math.Sin(ang)*33)
			x2 := float32(64 + math.Cos(ang)*44)
			y2 := float32(64 + math.Sin(ang)*44)
			vector.StrokeLine(img, x1, y1, x2, y2, 3, color.NRGBA{105, 24, 30, 235}, true)
		}
	}

	// Глаз
	if isLure {
		vector.FillCircle(img, 46, 54, 6, color.NRGBA{5, 15, 15, 255}, true)
		vector.FillCircle(img, 44.5, 52.5, 2.2, color.NRGBA{170, 255, 215, 255}, true)
	} else {
		vector.FillCircle(img, 46, 54, 6.5, accentClr, true)
		vector.FillCircle(img, 45, 54, 2.8, color.NRGBA{20, 0, 0, 255}, true)
	}

	// Рот
	vector.StrokeLine(img, 40, 72, 58, 75, 2, color.NRGBA{10, 10, 12, 230}, true)
	if !isLure {
		fillPolygon(img, [][2]float32{{42, 72}, {46, 84}, {49, 73}}, color.NRGBA{225, 225, 215, 235})
		fillPolygon(img, [][2]float32{{52, 74}, {55, 85}, {58, 75}}, color.NRGBA{225, 225, 215, 235})
	}

	return img
}

// Угорь: 80x240, голова сверху (40,30), хвост снизу (40,210), длина тела ~180, ширина ~32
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

	// Точки изгиба тела (голова -> хвост)
	pts := [][2]float32{
		{40, 34}, {34, 62}, {46, 92}, {34, 122}, {46, 152}, {36, 182}, {40, 210},
	}

	// Хвостовой плавник
	fillPolygon(img, [][2]float32{{34, 204}, {40, 234}, {46, 204}}, bodyClr)

	// Тело (ширина 30, вписывается в сонар-рамку)
	for i := 0; i < len(pts)-1; i++ {
		vector.StrokeLine(img, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 28, bodyClr, true)
	}
	for _, pt := range pts {
		vector.FillCircle(img, pt[0], pt[1], 14, bodyClr, true)
	}
	// Тёмная полоса вдоль спины
	for i := 0; i < len(pts)-1; i++ {
		vector.StrokeLine(img, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 10, darkClr, true)
	}

	// Голова
	vector.FillCircle(img, 40, 34, 18, bodyClr, true)
	vector.FillCircle(img, 40, 34, 11, darkClr, true)

	if isLure {
		// Биолюминесцентные бока
		for i := 0; i < len(pts); i++ {
			vector.FillCircle(img, pts[i][0]-9, pts[i][1], 3, accentClr, true)
			vector.FillCircle(img, pts[i][0]+9, pts[i][1], 3, accentClr, true)
		}
		// Приманка
		vector.StrokeLine(img, 40, 18, 48, 6, 2.2, color.NRGBA{95, 160, 140, 230}, true)
		vector.FillCircle(img, 49, 5, 7, color.NRGBA{80, 255, 170, 70}, true)
		vector.FillCircle(img, 49, 5, 4, accentClr, true)
		// Глаз
		vector.FillCircle(img, 35, 32, 3.2, color.NRGBA{185, 255, 220, 255}, true)
		vector.FillCircle(img, 35, 32, 1.4, color.NRGBA{5, 15, 15, 255}, true)
	} else {
		// Дорсальные шипы
		for i := 1; i < len(pts)-1; i++ {
			mx := (pts[i][0] + pts[i+1][0]) / 2
			my := (pts[i][1] + pts[i+1][1]) / 2
			fillPolygon(img, [][2]float32{
				{mx - 7, my}, {mx, my - 14}, {mx + 7, my},
			}, color.NRGBA{48, 8, 12, 235})
		}
		// Красные глаза
		vector.FillCircle(img, 35, 32, 4, accentClr, true)
		vector.FillCircle(img, 34.5, 32, 1.8, color.NRGBA{20, 0, 0, 255}, true)
		// Клыки
		fillPolygon(img, [][2]float32{{32, 24}, {34, 12}, {37, 24}}, color.NRGBA{225, 225, 215, 240})
		fillPolygon(img, [][2]float32{{39, 23}, {42, 11}, {44, 23}}, color.NRGBA{225, 225, 215, 240})
		fillPolygon(img, [][2]float32{{46, 25}, {49, 15}, {50, 26}}, color.NRGBA{225, 225, 215, 240})
	}

	return img
}

// Удильщик: 200x200, тело в центре (100,118), радиус тела 52
func createAnglerTexture() *ebiten.Image {
	img := ebiten.NewImage(200, 200)

	// Свечение приманки
	vector.FillCircle(img, 152, 44, 24, color.NRGBA{70, 255, 150, 35}, true)
	vector.FillCircle(img, 152, 44, 14, color.NRGBA{90, 255, 165, 85}, true)
	vector.FillCircle(img, 152, 44, 7.5, color.NRGBA{150, 255, 195, 180}, true)
	vector.FillCircle(img, 152, 44, 3.8, color.NRGBA{235, 255, 245, 255}, true)

	// Стебель приманки
	vector.StrokeLine(img, 105, 76, 122, 52, 3.6, color.NRGBA{60, 85, 85, 255}, true)
	vector.StrokeLine(img, 122, 52, 142, 44, 3.0, color.NRGBA{75, 105, 105, 255}, true)
	vector.StrokeLine(img, 142, 44, 152, 44, 2.5, color.NRGBA{90, 130, 120, 255}, true)

	// Плавники
	fillPolygon(img, [][2]float32{
		{135, 115}, {192, 95}, {178, 122}, {194, 155}, {130, 140},
	}, color.NRGBA{22, 12, 16, 230})
	fillPolygon(img, [][2]float32{
		{80, 70}, {105, 52}, {125, 72},
	}, color.NRGBA{26, 12, 16, 220})

	// Тело
	vector.FillCircle(img, 100, 118, 52, color.NRGBA{32, 14, 18, 255}, true)
	vector.FillCircle(img, 106, 130, 43, color.NRGBA{20, 8, 12, 200}, true)

	bumps := [][3]float32{
		{118, 95, 6}, {132, 115, 8}, {115, 140, 7}, {138, 138, 5}, {94, 85, 5},
	}
	for _, b := range bumps {
		vector.FillCircle(img, b[0], b[1], b[2], color.NRGBA{48, 22, 26, 150}, true)
	}

	// Пасть
	vector.FillCircle(img, 74, 142, 30, color.NRGBA{8, 0, 2, 255}, true)
	vector.FillCircle(img, 70, 146, 22, color.NRGBA{2, 0, 0, 255}, true)

	// Зубы верхней челюсти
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

	// Зубы нижней челюсти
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

	// Глаз
	vector.FillCircle(img, 68, 98, 7, color.NRGBA{160, 255, 205, 140}, true)
	vector.FillCircle(img, 68, 98, 4.5, color.NRGBA{190, 255, 220, 255}, true)
	vector.FillCircle(img, 67, 98, 2.2, color.NRGBA{10, 25, 20, 255}, true)

	return img
}

// Батискаф: 140x160, центр корпуса (70,76), радиус корпуса 36
func createSubmarineTexture() *ebiten.Image {
	img := ebiten.NewImage(140, 160)

	// Задние стабилизаторы
	fillPolygon(img, [][2]float32{{28, 78}, {4, 66}, {20, 96}}, color.NRGBA{38, 46, 62, 255})
	fillPolygon(img, [][2]float32{{112, 78}, {136, 66}, {120, 96}}, color.NRGBA{38, 46, 62, 255})

	// Сопло двигателя снизу
	vector.FillRect(img, 52, 110, 36, 18, color.NRGBA{32, 38, 52, 255}, true)
	vector.FillRect(img, 58, 124, 24, 12, color.NRGBA{22, 26, 36, 255}, true)
	vector.FillCircle(img, 70, 136, 9, color.NRGBA{70, 160, 220, 120}, true)
	vector.FillCircle(img, 70, 136, 5, color.NRGBA{160, 230, 255, 220}, true)

	// Основной корпус
	vector.FillCircle(img, 70, 76, 38, color.NRGBA{22, 28, 40, 255}, true)
	vector.FillCircle(img, 70, 76, 35, color.NRGBA{46, 58, 80, 255}, true)
	vector.FillCircle(img, 68, 72, 31, color.NRGBA{62, 78, 104, 220}, true)

	// Металлические панели
	fillPolygon(img, [][2]float32{
		{40, 68}, {70, 44}, {100, 68}, {94, 86}, {46, 86},
	}, color.NRGBA{52, 66, 92, 190})

	// Заклёпки по периметру
	for i := 0; i < 12; i++ {
		ang := float64(i) * math.Pi * 2 / 12
		rx := float32(70 + math.Cos(ang)*32)
		ry := float32(76 + math.Sin(ang)*32)
		vector.FillCircle(img, rx, ry, 2.2, color.NRGBA{110, 135, 170, 230}, true)
	}

	// Иллюминатор (светящийся)
	vector.FillCircle(img, 70, 72, 19, color.NRGBA{20, 35, 55, 255}, true)
	vector.FillCircle(img, 70, 72, 15.5, color.NRGBA{110, 205, 255, 255}, true)
	vector.FillCircle(img, 70, 72, 11, color.NRGBA{185, 240, 255, 255}, true)
	// Блик на стекле
	vector.FillCircle(img, 65, 67, 4, color.NRGBA{255, 255, 255, 210}, true)

	// Царапины на корпусе
	vector.StrokeLine(img, 42, 86, 54, 82, 1.4, color.NRGBA{20, 25, 35, 200}, true)
	vector.StrokeLine(img, 86, 54, 98, 62, 1.4, color.NRGBA{20, 25, 35, 200}, true)
	vector.StrokeLine(img, 52, 98, 64, 96, 1.2, color.NRGBA{120, 150, 185, 150}, true)

	return img
}

// Каменная текстура для скал (квадратный тайл с прожилками и шумом)
func createRockTexture() *ebiten.Image {
	img := ebiten.NewImage(128, 128)
	r := rand.New(rand.NewSource(123))

	img.Fill(color.RGBA{16, 19, 28, 255})

	// Пятна породы
	for i := 0; i < 90; i++ {
		x := float32(r.Intn(128))
		y := float32(r.Intn(128))
		rad := float32(6 + r.Intn(14))
		shade := uint8(18 + r.Intn(18))
		vector.FillCircle(img, x, y, rad, color.RGBA{shade, shade + 3, shade + 10, 180}, true)
	}

	// Трещины и слои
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
