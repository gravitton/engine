// Sound is a tune looping quietly in the background and a knock over it where the screen is
// clicked: from the left speaker or the right as the click is on the left or the right of the
// screen, and quieter the lower it is. The knock is a WAV file and the tune a QOA file, a fifth of
// its size, both embedded in the program, each decoded into a buffer and loaded once in the setup
// as a clip of the engine's audio. The setup starts the tune looping and a tick plays the knock;
// the engine mixes every clip playing, the tune and as many knocks as overlap, into the one sound
// the driver pulls on a thread of its own. The arrows up and down turn all of it louder and quieter
// at once from the middle, where the mix is as it is, silent at the bottom, a bar at the top
// showing how loud. M stops the tune by the voice its play returned, and starts it again. A mark is
// left where each click was.
package main

import (
	"bytes"
	_ "embed"
	"image/color"
	"log"
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

//go:embed knock.wav
var knockWAV []byte

//go:embed music.qoa
var musicQOA []byte

const (
	musicVolume float32 = -3
	quietest    float32 = -24
	volumeStep  float32 = 3
	lowest      float32 = -24
	highest     float32 = 24
	markSide    int     = 12
	barLength   float64 = 200
)

func main() {
	if err := engine.Run(engine.Config{Title: "Sound"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	knock, err := audio.DecodeWAV(bytes.NewReader(knockWAV))
	if err != nil {
		return nil, err
	}
	music, err := audio.DecodeQOA(bytes.NewReader(musicQOA))
	if err != nil {
		return nil, err
	}

	b := &board{audio: services.Audio, music: services.Audio.Load(music), knock: services.Audio.Load(knock)}
	b.switchTune()

	return b, nil
}

type board struct {
	audio  *engine.Audio
	music  audio.Clip
	knock  audio.Clip
	tune   audio.Voice
	volume float32
	marks  []geom.Point[float64]
}

func (b *board) Tick(context *engine.Context) {
	keys, mouse := context.Input.Keys, context.Input.Mouse
	if keys.Pressed.Contains(input.KeyArrowUp) {
		b.turn(volumeStep)
	}
	if keys.Pressed.Contains(input.KeyArrowDown) {
		b.turn(-volumeStep)
	}
	if keys.Pressed.Contains(input.KeyM) {
		b.switchTune()
	}
	if mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		b.knockAt(mouse.Cursor, context.Screen)
	}
}

func (b *board) switchTune() {
	if b.tune != 0 {
		b.audio.Stop(b.tune)
		b.tune = 0
		return
	}

	b.tune = b.audio.Play(b.music, audio.Playback{Volume: musicVolume, Loop: true})
}

func (b *board) turn(step float32) {
	b.volume = geom.Clamp(b.volume+step, lowest, highest)
	if b.volume == lowest {
		b.audio.SetVolume(float32(math.Inf(-1)))
		return
	}

	b.audio.SetVolume(b.volume)
}

func (b *board) knockAt(point geom.Point[float64], screen geom.Size[int]) {
	width, height := float64(screen.Width), float64(screen.Height)
	b.audio.Play(b.knock, audio.Playback{
		Volume: quietest * float32(point.Y/height),
		Pan:    float32(point.X/width*2 - 1),
	})
	b.marks = append(b.marks, point)
}

func (b *board) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})

	mark := draw.SolidSprite(geom.SzU(markSide))
	for _, point := range b.marks {
		transform := geom.TranslationMatrix(float32(point.X), float32(point.Y))
		screen.Sprite(mark, transform, draw.Style{Tint: draw.RGB(240, 130, 60)})
	}

	loudness := float64((b.volume - lowest) / (highest - lowest))
	bar := geom.Bx(geom.Pt(16.0, 16.0), geom.Pt(16+barLength*loudness, 24))
	screen.Sprite(draw.SolidSprite(geom.SzU(1)), bar.Matrix().Cast[float32](), draw.Style{Tint: draw.RGB(90, 170, 250), Order: 1})
}
