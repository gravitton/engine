package main

import (
	"bytes"
	"embed"
	"log/slog"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

// The volume of every sound, in decibels, the loudest close to the ship.
const (
	shotVolume    = -16
	rockVolume    = -4
	crashVolume   = -2
	crystalVolume = -8
	waveVolume    = -10
	thrustVolume  = -20
)

//go:embed assets/*.wav
var wavs embed.FS

// game is what every scene shares, loaded once: the font and the sounds, and the audio they play
// through; and the best score and the file it is kept in between runs, which is no scene's state,
// so neither a replay nor a restore takes it back.
type game struct {
	font     text.Font
	audio    *engine.Audio
	bestFile string
	best     int
	sounds   struct {
		shot      sound
		rocks     [len(tiers)]sound
		crash     sound
		crystal   sound
		wave      sound
		thrust    sound
		thrustEnd sound
	}
}

// sound is a clip and the volume it plays at.
type sound struct {
	clip   audio.Clip
	volume float32
}

// newGame returns the game of the services, its best score read from the file of the path, zero
// where the file holds none it reads, which it logs.
func newGame(services engine.Services, path string) (*game, error) {
	g := &game{font: text.BasicFont(services.Textures), audio: services.Audio, bestFile: path}
	if err := g.loadBest(); err != nil {
		slog.Warn("best score not loaded", "path", path, "err", err)
	}

	files := []struct {
		name   string
		sound  *sound
		volume float32
	}{
		{"shot.wav", &g.sounds.shot, shotVolume},
		{"rock-large.wav", &g.sounds.rocks[tierLarge], rockVolume},
		{"rock-medium.wav", &g.sounds.rocks[tierMedium], rockVolume},
		{"rock-small.wav", &g.sounds.rocks[tierSmall], rockVolume},
		{"crash.wav", &g.sounds.crash, crashVolume},
		{"crystal.wav", &g.sounds.crystal, crystalVolume},
		{"wave.wav", &g.sounds.wave, waveVolume},
		{"thrust.wav", &g.sounds.thrust, thrustVolume},
		{"thrust-end.wav", &g.sounds.thrustEnd, thrustVolume},
	}
	for _, file := range files {
		wav, err := wavs.ReadFile("assets/" + file.name)
		if err != nil {
			return nil, err
		}
		buffer, err := audio.DecodeWAV(bytes.NewReader(wav))
		if err != nil {
			return nil, err
		}
		*file.sound = sound{clip: g.audio.Load(buffer), volume: file.volume}
	}

	return g, nil
}

// centered draws the line in the basic font at the scale, centered on the point and its corner on
// a whole pixel.
func (g *game) centered(screen *engine.Screen, line string, at geom.Point[float64], scale float64, tint draw.Color) {
	corner := at.Add(g.font.Measure(line).Scale(scale).Vector().Divide(-2)).Round()
	transform := geom.TranslationMatrix(corner.XY()).Scale(scale, scale)
	g.font.Draw(screen, line, transform, draw.Style{Order: orderText, Tint: tint})
}
