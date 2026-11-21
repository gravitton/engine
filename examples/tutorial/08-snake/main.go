// Snake is a game step of the tutorial, the steps before it in one game: a snake steered round a
// board of cells, growing by every apple it eats, until it runs into a wall or itself.
package main

import (
	"bytes"
	_ "embed"
	"image/png"
	"log"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed sprites.png
var spritesPNG []byte

//go:embed go-regular.ttf
var goRegular []byte

const (
	seed         = 2026
	cellSide     = 20
	spriteSide   = 10
	headingSize  = 32
	headingRunes = " ABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

const (
	orderBoard int32 = iota
	orderApple
	orderSnake
	orderShade
	orderText
)

var (
	field  = geom.BoxFromSize(geom.Sz(320.0, 180.0))
	config = engine.Config{Title: "Snake", Size: geom.Sz(960, 540)}
)

func main() {
	if err := engine.Run(config, seeded(seed), window.New()); err != nil {
		log.Fatal(err)
	}
}

func seeded(seed uint64) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		s, err := load(services)
		if err != nil {
			return nil, err
		}
		s.source.Seed(0, seed)
		s.restart()

		return s, nil
	}
}

func load(services engine.Services) (*scene, error) {
	picture, err := png.Decode(bytes.NewReader(spritesPNG))
	if err != nil {
		return nil, err
	}
	sheet := services.Textures.CreateFromImage(picture)

	parsed, err := opentype.Parse(goRegular)
	if err != nil {
		return nil, err
	}
	heading, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: headingSize, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}

	return &scene{
		sprites: sprites{
			body:  region(sheet, 0),
			head:  region(sheet, 1),
			apple: region(sheet, 2),
		},
		heading: text.FontFromFace(heading, services.Textures, headingRunes),
		font:    text.BasicFont(services.Textures),
	}, nil
}

// region returns the sprite of the cell of the sheet at the position, counted from the left.
func region(sheet draw.Texture, position int) draw.Sprite {
	return draw.Sprite{Texture: sheet, Region: geom.BoxFromMin(geom.Pt(position*spriteSide, 0), geom.SzU(spriteSide))}
}

// sprites are the regions of the sheet the board is drawn with.
type sprites struct {
	body  draw.Sprite
	head  draw.Sprite
	apple draw.Sprite
}
