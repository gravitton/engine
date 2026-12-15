// UI is the menus of a game: a title of Play, Settings and Quit, a settings screen of the name of the
// player, the volume and the sound, and a popup that asks before quitting, each a scene of its own,
// driven by the mouse, the keys or a gamepad.
package main

import (
	"bytes"
	_ "embed"
	"log/slog"
	"math"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

var (
	//go:embed assets/go-regular.ttf
	goRegular []byte
	//go:embed assets/knock.wav
	knockWAV []byte
)

const (
	fontSize = 20
	spacing  = 10
)

// The actions the screens bind.
const (
	_ input.Action = iota
	// back leaves a screen for the one below it.
	back
)

func main() {
	if err := engine.Run(engine.Config{Title: "UI"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	parsed, err := opentype.Parse(goRegular)
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: fontSize, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}

	knock, err := audio.DecodeWAV(bytes.NewReader(knockWAV))
	if err != nil {
		return nil, err
	}

	theme := newTheme(services.Textures, text.FontFromFace(face, services.Textures, text.ASCII))
	game := &app{theme: theme, audio: services.Audio, window: services.Window, features: services.Features, knock: services.Audio.Load(knock), volume: -10, sound: true}

	return newTitle(game), nil
}

// app is what the screens share: the theme, the audio and the window, what the driver provides,
// the clip, and the settings of the player.
type app struct {
	theme    *theme
	audio    *engine.Audio
	window   *engine.Window
	features driver.Features
	knock    audio.Clip
	name     string
	volume   float64
	sound    bool
}

// applyVolume sets the volume of the audio from the settings: their volume in decibels while the
// sound is on, and silence while it is off.
//
//engine:simulation
func (a *app) applyVolume() {
	if !a.sound {
		a.audio.SetVolume(float32(math.Inf(-1)))
		return
	}

	a.audio.SetVolume(float32(a.volume))
}

// backBindings returns the bindings of a screen left by Escape or the east button of a gamepad.
func backBindings() *input.Bindings {
	var bindings input.Bindings
	bindings.BindKeys(back, input.KeyEscape)
	bindings.BindGamepad(back, input.GamepadButtonEast)

	return &bindings
}
