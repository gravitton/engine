// Snake is a game step of the tutorial, the steps before it in one game: a snake steered round a
// board of cells, growing by every apple it eats, until it runs into a wall or itself.
//
// The window is cleared, and the playfield, 320 by 180, drawn in its middle through one matrix that
// scales it to the largest whole zoom the window holds: a black board in a white frame. The snake
// and the apples are regions of one embedded picture, drawn at twice their size so their pixels
// show. The snake jumps a whole cell every few ticks and is drawn where it is. The arrows pressed
// turn it; a crash freezes the board until Space starts another, and Escape quits. An apple lands
// on a free cell drawn from a source seeded once. The title is set in an embedded TrueType font,
// the score in the basic font. It is one scene: the board waits, plays and stands frozen by its own
// state.
//
// The board is a grid.Grid of what lies on each cell. A step asks the grid of the cell ahead:
// outside it, or under the snake, it crashes; with an apple on it, the snake grows.
package main

import (
	"bytes"
	_ "embed"
	"image/color"
	"image/png"
	"log"
	"math"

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
	field      = geom.BoxFromSize(geom.Sz(320.0, 180.0))
	background = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	config     = engine.Config{Title: "Snake", Size: geom.Sz(960, 540)}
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

func load(services engine.Services) (*snake, error) {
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

	return &snake{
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

// fit returns the matrix that draws the playfield in the middle of a screen of the size, at the
// largest whole zoom that shows it all, so its pixels stay square.
func fit(screen geom.Size[int]) geom.Matrix[float32] {
	zoom := max(1, math.Floor(field.Size().FitFactor(screen.Float())))
	corner := screen.Float().Vector().Subtract(field.Size().Vector().Multiply(zoom)).Divide(2).Round()

	return geom.TranslationMatrix(corner.X, corner.Y).Scale(zoom, zoom).Cast[float32]()
}

// centered draws the line in the font centered across the playfield, which the matrix puts on the
// screen, its top at y.
func centered(screen *engine.Screen, playfield geom.Matrix[float32], font text.Font, line string, y float32, tint draw.Tint) {
	x := float32(math.Round(float64(float32(field.Width())-font.Measure(line).Width) / 2))
	font.Draw(screen, line, playfield.Translate(x, y), draw.Style{Tint: tint, Order: orderText})
}

// at returns the transform that draws a sprite centered on the point, at twice its size so it
// fills a cell.
func at(point geom.Point[float64]) geom.Matrix[float32] {
	return geom.TranslationMatrix(float32(point.X), float32(point.Y)).Scale(cellSide/spriteSide, cellSide/spriteSide)
}
