// Sound is a tune looping quietly in the background and a knock over it where the screen is
// clicked, panned to the side of the click and quieter the lower it is; the arrows turn the tune
// louder and quieter, the knocks as they are, and M stops the tune and starts it again.
package main

import (
	"bytes"
	_ "embed"
	"log/slog"
	"math"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

//go:embed assets/knock.wav
var knockWAV []byte

//go:embed assets/music.qoa
var musicQOA []byte

const (
	musicVolume  float32   = -3
	musicBus     audio.Bus = 1
	bottomVolume float32   = -24
	volumeStep   float32   = 3
	quietest     float32   = -24
	loudest      float32   = 24
	markSide     int       = 12
	barLength    float64   = 200
)

var (
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
	blue       = draw.RGB(90, 170, 250)
)

func main() {
	if err := engine.Run(engine.Config{Title: "Sound"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	knock, err := audio.DecodeWAV(bytes.NewReader(knockWAV))
	if err != nil {
		return nil, err
	}
	music, err := services.Audio.LoadEncoded(musicQOA)
	if err != nil {
		return nil, err
	}

	s := &scene{audio: services.Audio, music: music, knock: services.Audio.Load(knock)}
	s.switchTune()

	return s, nil
}

type scene struct {
	audio  *engine.Audio
	music  audio.Clip
	knock  audio.Clip
	tune   audio.Voice
	volume float32
	marks  []geom.Point[float64]
}

func (s *scene) Tick(context *engine.Context) {
	keys, mouse := context.Input.Keys, context.Input.Mouse
	if keys.Pressed.Contains(input.KeyArrowUp) {
		s.turn(volumeStep)
	}
	if keys.Pressed.Contains(input.KeyArrowDown) {
		s.turn(-volumeStep)
	}
	if keys.Pressed.Contains(input.KeyM) {
		s.switchTune()
	}
	if mouse.Pressed.Contains(input.MouseButtonLeft) {
		s.knockAt(mouse.Cursor, context.Screen)
	}
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)

	mark := draw.SolidSprite(geom.SzU(markSide))
	for _, point := range s.marks {
		screen.Draw(mark, geom.TranslationMatrix(point.XY()), draw.Style{Tint: orange})
	}

	loudness := float64((s.volume - quietest) / (loudest - quietest))
	bar := geom.Bx(geom.Pt(16.0, 16.0), geom.Pt(16+barLength*loudness, 24))
	engine.FillBox(screen, bar, draw.Style{Tint: blue, Order: 1})
}

func (s *scene) switchTune() {
	if s.tune != 0 {
		s.audio.Stop(s.tune)
		s.tune = 0
		return
	}

	s.tune = s.audio.Play(s.music, audio.Playback{Volume: musicVolume, Loop: true, Bus: musicBus})
}

func (s *scene) turn(step float32) {
	s.volume = geom.Clamp(s.volume+step, quietest, loudest)
	if s.volume == quietest {
		s.audio.SetBusVolume(musicBus, float32(math.Inf(-1)))
		return
	}

	s.audio.SetBusVolume(musicBus, s.volume)
}

func (s *scene) knockAt(point geom.Point[float64], screen geom.Size[int]) {
	width, height := float64(screen.Width), float64(screen.Height)
	listener := audio.Listener{At: geom.Pt(width/2, height/2), Spread: width / 2}
	placed, _ := listener.Place(point, audio.Playback{Volume: bottomVolume * float32(point.Y/height)})
	s.audio.Play(s.knock, placed)
	s.marks = append(s.marks, point)
}
