// Animation is a little walker on a floor, played from the frames of a sheet: standing and
// breathing, walking on the arrows held, and waving once on Space.
package main

import (
	"bytes"
	_ "embed"
	"image/png"
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/animation"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	cell  = 16
	zoom  = 8
	speed = 2
)

//go:embed assets/sheet.png
var sheet []byte

var (
	background = draw.RGB(24, 24, 40)
	floor      = draw.RGB(70, 70, 100)
)

func main() {
	if err := engine.Run(engine.Config{Title: "Animation"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	picture, err := png.Decode(bytes.NewReader(sheet))
	if err != nil {
		return nil, err
	}

	texture := services.Textures.CreateFromImage(picture)
	frame := func(column, row, ticks int) animation.Frame {
		region := geom.BoxFromSize(geom.SzU(cell)).Translate(geom.Vec(column*cell, row*cell))
		return animation.Frame{Sprite: draw.Sprite{Texture: texture, Region: region}, Ticks: ticks}
	}

	s := &scene{}
	s.idle = s.animations.Add(animation.Strip{Frames: []animation.Frame{frame(0, 0, 30), frame(1, 0, 30)}, Loop: true})
	s.walk = s.animations.Add(animation.Strip{Frames: []animation.Frame{frame(0, 1, 8), frame(1, 1, 8), frame(2, 1, 8), frame(3, 1, 8)}, Loop: true})
	s.wave = s.animations.Add(animation.Strip{Frames: []animation.Frame{frame(0, 2, 8), frame(1, 2, 8), frame(0, 2, 8), frame(1, 2, 8), frame(0, 2, 8)}})

	return s, nil
}

type scene struct {
	animations       animation.Animations
	idle, walk, wave animation.Animation

	player animation.Player
	x      engine.Interpolated[float64]
	left   bool
}

func (s *scene) Tick(context *engine.Context) {
	keys := context.Input.Keys
	step := keys.Held.Sign(input.KeyArrowLeft, input.KeyArrowRight)
	x := s.x.Current()

	s.player = s.player.Tick()
	switch {
	case s.player.Animation == s.wave && !s.animations.IsDone(s.player):
	case keys.Pressed.Contains(input.KeySpace):
		s.player = animation.Player{Animation: s.wave}
	case step != 0:
		s.player = s.player.Play(s.walk)
		s.left = step < 0
		half := float64(context.Screen.Width) / 2
		x = geom.Clamp(x+step*speed, -half, half)
	default:
		s.player = s.player.Play(s.idle)
	}
	s.x.Set(x)
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	screen.Clear(background)

	bounds := screen.Bounds()
	center := bounds.Center()
	ground := center.Y + (cell/2-1)*zoom
	screen.Draw(draw.SolidSprite(geom.SzU(1)), geom.Bx(geom.Pt(bounds.Min.X, ground), bounds.Max).Matrix(), draw.Style{Tint: floor})

	facing := 1.0
	if s.left {
		facing = -1
	}
	at := geom.Pt(center.X+s.x.At(alpha, geom.Lerp), center.Y)
	screen.Draw(s.animations.Sprite(s.player), geom.TranslationMatrix(at.XY()).Scale(facing*zoom, zoom), draw.Style{})
}
