package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var texParasite *ebiten.Image

type Parasite struct {
	x, y        float64
	vx, vy      float64
	radius      float32
	attached    bool
	offsetX     float64
	offsetY     float64
	wriggle     float64
	detachTimer int
}

func createParasiteTexture() *ebiten.Image {
	img := ebiten.NewImage(96, 96)

	// Фиолетовые шипы по кругу
	for i := 0; i < 10; i++ {
		ang := float64(i) * 2 * math.Pi / 10
		x1 := float32(48 + math.Cos(ang)*22)
		y1 := float32(48 + math.Sin(ang)*22)
		x2 := float32(48 + math.Cos(ang)*36)
		y2 := float32(48 + math.Sin(ang)*36)
		perp := ang + math.Pi/2
		dx := float32(math.Cos(perp) * 4)
		dy := float32(math.Sin(perp) * 4)
		fillPolygon(img, [][2]float32{
			{x1 - dx, y1 - dy},
			{x1 + dx, y1 + dy},
			{x2, y2},
		}, color.NRGBA{105, 35, 120, 240})
	}

	// Тело — токсично-оранжевое
	vector.FillCircle(img, 48, 48, 24, color.NRGBA{235, 115, 25, 255}, true)
	vector.FillCircle(img, 48, 54, 16, color.NRGBA{255, 170, 70, 230}, true)

	// Тёмно-фиолетовые сегменты поперёк тела
	for i := -2; i <= 2; i++ {
		ai := i
		if ai < 0 {
			ai = -ai
		}
		y := float32(48 + i*7)
		hw := float32(20 - ai*3)
		vector.StrokeLine(img, 48-hw, y, 48+hw, y, 2.5, color.NRGBA{70, 20, 85, 220}, true)
	}

	// Жёлтый глаз с щелевидным зрачком
	vector.FillCircle(img, 37, 42, 5.5, color.NRGBA{255, 250, 130, 255}, true)
	vector.FillCircle(img, 36, 42, 2.5, color.NRGBA{25, 0, 25, 255}, true)

	// Челюсти-жвала слева
	fillPolygon(img, [][2]float32{{22, 44}, {12, 40}, {20, 50}}, color.NRGBA{230, 230, 220, 240})
	fillPolygon(img, [][2]float32{{22, 52}, {12, 58}, {20, 56}}, color.NRGBA{230, 230, 220, 240})

	// Маленькие щупальца снизу/справа
	for i := 0; i < 3; i++ {
		ang := math.Pi/2 + float64(i-1)*0.4
		x1 := float32(48 + math.Cos(ang)*20)
		y1 := float32(48 + math.Sin(ang)*20)
		x2 := float32(48 + math.Cos(ang)*32)
		y2 := float32(48 + math.Sin(ang)*32)
		vector.StrokeLine(img, x1, y1, x2, y2, 2.5, color.NRGBA{200, 80, 40, 230}, true)
	}

	return img
}

func (g *Game) SpawnParasite() {
	x := rand.Float64() * float64(ScreenWidth)
	y := float64(ScreenHeight + 60)
	if rand.Float64() < 0.3 {
		if rand.Float64() < 0.5 {
			x = -60
		} else {
			x = float64(ScreenWidth) + 60
		}
		y = rand.Float64() * float64(ScreenHeight)
	}
	g.parasites = append(g.parasites, Parasite{
		x:       x,
		y:       y,
		radius:  float32(10 + rand.Float64()*5),
		wriggle: rand.Float64() * math.Pi * 2,
	})
}

func (g *Game) attachedParasiteCount() int {
	n := 0
	for i := range g.parasites {
		if g.parasites[i].attached {
			n++
		}
	}
	return n
}

func (g *Game) detachParasite(p *Parasite, impulse bool) {
	p.attached = false
	p.detachTimer = 120
	if impulse {
		ang := math.Atan2(p.y-g.subY, p.x-g.subX)
		p.vx = math.Cos(ang) * 3.2
		p.vy = math.Sin(ang)*3.2 - 1.2
	}
}

func (g *Game) updateParasites() {
	for i := 0; i < len(g.parasites); i++ {
		p := &g.parasites[i]
		p.wriggle += 0.15
		if p.detachTimer > 0 {
			p.detachTimer--
		}

		if p.attached {
			p.x = g.subX + p.offsetX
			p.y = g.subY + p.offsetY

			// Стряхивание резким рывком (WASD)
			spd := math.Hypot(g.subVX, g.subVY)
			if spd > 1.25 && p.detachTimer == 0 {
				g.detachParasite(p, true)
				continue
			}
		} else if p.detachTimer > 0 {
			// Отлетает после стряхивания
			p.x += p.vx
			p.y += p.vy - g.descentSpeed*0.4
			p.vx *= 0.98
			p.vy *= 0.98
		} else {
			// Преследует батискаф
			dx := g.subX - p.x
			dy := g.subY - p.y
			dist := math.Hypot(dx, dy)
			if dist > 1 {
				speed := 0.55 + g.descentSpeed*0.3
				p.vx += (dx / dist) * 0.03
				p.vy += (dy / dist) * 0.03
				v := math.Hypot(p.vx, p.vy)
				if v > speed {
					p.vx = p.vx / v * speed
					p.vy = p.vy / v * speed
				}
			}
			p.x += p.vx
			p.y += p.vy - g.descentSpeed*0.9

			// Прилипание
			if dist < float64(40+p.radius) {
				p.attached = true
				ang := rand.Float64() * 2 * math.Pi
				offR := 48 + rand.Float64()*10
				p.offsetX = math.Cos(ang) * offR
				p.offsetY = math.Sin(ang) * offR
				p.detachTimer = 45 // защита от мгновенного отрыва
				// Небольшая встряска
				g.subVX += (rand.Float64() - 0.5) * 0.6
				g.subVY += (rand.Float64() - 0.5) * 0.6
			}
		}

		// Удаление улетевших/уплывших
		if p.y < -150 || p.y > float64(ScreenHeight)+200 || p.x < -150 || p.x > float64(ScreenWidth)+150 {
			if !p.attached {
				g.parasites = append(g.parasites[:i], g.parasites[i+1:]...)
				i--
			}
		}
	}
}

func (g *Game) drawParasites(screen *ebiten.Image) {
	if texParasite == nil {
		return
	}
	for _, p := range g.parasites {
		scale := float64(p.radius) / 12.0
		ang := math.Sin(p.wriggle) * 0.25

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-48, -48)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Rotate(ang)
		op.GeoM.Translate(p.x, p.y)
		if p.attached {
			// Лёгкое красноватое свечение прилипшего паразита
			op.ColorScale.Scale(1.15, 0.85, 0.85, 1.0)
		}
		screen.DrawImage(texParasite, op)
	}
}
