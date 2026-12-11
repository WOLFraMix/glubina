package game

import (
	"encoding/binary"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

var audioContext *audio.Context
var hitPlayer *audio.Player

func InitAudio() {
	audioContext = audio.NewContext(44100)

	// Генерируем короткий глухой удар (шум + низкий бас)
	length := 44100 / 4 // 0.25 секунды
	buf := make([]byte, length*2)

	for i := 0; i < length; i++ {
		// Затухающий синус (бас) + немного шума
		t := float64(i) / 44100.0
		val := math.Sin(2*math.Pi*60*t) * math.Exp(-t*15) * 0.5

		sample := int16(val * 32767)
		binary.LittleEndian.PutUint16(buf[i*2:], uint16(sample))
	}

	// ИСПРАВЛЕНО: убрали второй возвращаемый параметр
	hitPlayer = audioContext.NewPlayerFromBytes(buf)
}

func PlayHitSound() {
	if hitPlayer != nil {
		hitPlayer.Rewind()
		hitPlayer.Play()
	}
}
