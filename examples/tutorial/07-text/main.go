// Text is a heading centered on the screen, a line of Czech and a count of left clicks under it, in
// a TrueType font embedded in the program, and two lines of help in its corner in the basic font,
// which needs no file.
package main

import (
	_ "embed"
	"log/slog"
	"os"
	"strconv"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

//go:embed assets/go-regular.ttf
var goRegular []byte

const (
	alphabet  = text.ASCII + "áčďéěíňóřšťúůýžÁČĎÉĚÍŇÓŘŠŤÚŮÝŽ"
	heading   = "Hello, text"
	czech     = "Příliš žluťoučký kůň úpěl ďábelské ódy"
	help      = "Click to count\nClose the window to quit"
	titleSize = 48
	bodySize  = 18
	lineGap   = 36
	margin    = 12
)

var (
	background = draw.RGB(24, 24, 40)
	orange     = draw.RGB(240, 130, 60)
	light      = draw.RGB(230, 230, 240)
	muted      = draw.RGB(130, 130, 150)
)

func main() {
	if err := engine.Run(engine.Config{Title: "Text"}, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	typeface, err := text.TypefaceFromBytes(goRegular)
	if err != nil {
		return nil, err
	}

	s := &scene{typeface: typeface, textures: services.Textures, basic: text.BasicFont(services.Textures)}
	s.bake(1)

	return s, nil
}

type scene struct {
	typeface text.Typeface
	textures *engine.Textures
	scale    float64
	title    text.Font
	body     text.Font
	basic    text.Font
	clicks   int
}

func (s *scene) Tick(context *engine.Context) {
	if context.Input.Mouse.Pressed.Contains(input.MouseButtonLeft) {
		s.clicks++
	}
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	if screen.Scale() != s.scale {
		s.bake(screen.Scale())
	}
	screen.Clear(background)

	middle := screen.Bounds().Center()
	s.centered(screen, s.title, heading, middle.AddXY(0, -lineGap), orange)
	s.centered(screen, s.body, czech, middle.AddXY(0, lineGap), light)
	s.centered(screen, s.body, "Clicks: "+strconv.Itoa(s.clicks), middle.AddXY(0, 2*lineGap), light)
	s.basic.Draw(screen, help, geom.TopLeft, geom.TranslationMatrix[float64](margin, margin), draw.Style{Tint: muted})
}

// bake bakes the heading and the body at the scale of the display, a texel a pixel, so they stay
// sharp on a display of any density.
func (s *scene) bake(scale float64) {
	s.title = s.typeface.Font(titleSize, scale, s.textures, alphabet)
	s.body = s.typeface.Font(bodySize, scale, s.textures, alphabet)
	s.scale = scale
}

func (s *scene) centered(screen *engine.Screen, font text.Font, line string, center geom.Point[float64], tint draw.Color) {
	font.Draw(screen, line, geom.DirectionNone, geom.TranslationMatrix(center.XY()), draw.Style{Tint: tint})
}
