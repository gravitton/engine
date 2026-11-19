// Text is a heading centered on the screen, a line of Czech and a count of left clicks under it, in
// a TrueType font embedded in the program, and two lines of help in its corner in the basic font,
// which needs no file. The TrueType font is parsed once and given a face of each size, and each
// face is baked in the setup with the runes it will draw: their glyphs rasterized once into a
// texture and drawn as sprites. Measure gives the size of a line, so it is centered before it is
// drawn.
package main

import (
	_ "embed"
	"image/color"
	"log"
	"strconv"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed go-regular.ttf
var goRegular []byte

const (
	alphabet  = " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~áčďéěíňóřšťúůýžÁČĎÉĚÍŇÓŘŠŤÚŮÝŽ"
	heading   = "Hello, text"
	czech     = "Příliš žluťoučký kůň úpěl ďábelské ódy"
	help      = "Click to count\nClose the window to quit"
	titleSize = 48
	bodySize  = 18
	lineGap   = 36
	margin    = 12
)

func main() {
	if err := engine.Run(engine.Config{Title: "Text"}, setup, window.New()); err != nil {
		log.Fatal(err)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	parsed, err := opentype.Parse(goRegular)
	if err != nil {
		return nil, err
	}
	title, err := face(parsed, titleSize)
	if err != nil {
		return nil, err
	}
	body, err := face(parsed, bodySize)
	if err != nil {
		return nil, err
	}

	return &sign{
		title: text.FontFromFace(title, services.Textures, alphabet),
		body:  text.FontFromFace(body, services.Textures, alphabet),
		basic: text.BasicFont(services.Textures),
	}, nil
}

func face(parsed *opentype.Font, size float64) (font.Face, error) {
	return opentype.NewFace(parsed, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
}

type sign struct {
	title  text.Font
	body   text.Font
	basic  text.Font
	clicks int
}

func (s *sign) Tick(context *engine.Context) {
	if context.Input.Mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) {
		s.clicks++
	}
}

func (s *sign) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})

	middle := geom.BoxFromSize(screen.Size()).Cast[float32]().Center()
	s.centered(screen, s.title, heading, middle.AddXY(0, -lineGap), draw.RGB(240, 130, 60))
	s.centered(screen, s.body, czech, middle.AddXY(0, lineGap), draw.RGB(230, 230, 240))
	s.centered(screen, s.body, "Clicks: "+strconv.Itoa(s.clicks), middle.AddXY(0, 2*lineGap), draw.RGB(230, 230, 240))
	s.basic.Draw(screen, help, geom.TranslationMatrix[float32](margin, margin), draw.Style{Tint: draw.RGB(130, 130, 150)})
}

func (s *sign) centered(screen *engine.Screen, font text.Font, line string, center geom.Point[float32], tint draw.Tint) {
	corner := geom.BoxFromSize(font.Measure(line)).MoveTo(center).Min.Round()
	font.Draw(screen, line, geom.TranslationMatrix(corner.X, corner.Y), draw.Style{Tint: tint})
}
