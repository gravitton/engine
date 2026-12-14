// UI is a tour of the widgets of ui: a panel of pages, switched by a row of tabs and restyled by a
// row of palettes, over a field that keeps ticking beneath it, where a click beside the panel makes
// a spark and a click on it does not, since the interface claims the mouse it is over.
package main

import (
	_ "embed"
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed assets/go-regular.ttf
var goRegular []byte

// fontSize is the size of the text, in points.
const fontSize = 16

var config = engine.Config{Title: "UI", Size: geom.Sz(960, 540), Files: files()}

func main() {
	if err := engine.Run(config, setup, window.New()); err != nil {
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

	sheet, err := engine.Load(services.Assets, "kenney.json", loadSprites)
	if err != nil {
		return nil, err
	}
	loaded := sheet.Get(services.Assets)

	typeface := text.FontFromFace(face, services.Textures, text.ASCII)
	themes := make([]*theme, len(palettes))
	for i, palette := range palettes {
		themes[i] = newTheme(services.Textures, typeface, palette, loaded)
	}

	return newField(newShowcase(themes, newSamples(services.Textures), loaded)), nil
}
