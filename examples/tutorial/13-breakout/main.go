// Breakout is a game step of the tutorial, every step before it in one game: a wall of bricks to
// clear with a ball off a paddle, three waves of it, each faster, and three lives to do it in.
//
// The window is cleared, and the playfield, 320 by 180, drawn in its middle through one matrix that
// scales it to the largest whole zoom the window holds. The bricks, the paddle and the ball are
// regions of one embedded picture, tinted, moved in ticks and drawn between them. The paddle
// follows the arrows held and the cursor where it moves; Space or a click launches the ball on a
// lean from a source seeded once. A title, the play, a banner over the play that goes on beneath
// it and a pause that freezes it are scenes. The title is set in an embedded TrueType font, the
// score and lives in the basic font. Every hit is a WAV clip panned to where it was, a QOA tune
// loops through each game until it ends, and minus and equals turn the whole mix down and up.
//
// The wall is a grid.Grid of whether each brick stands. In every tick the ball, a circle, is swept
// along its velocity by geom.Sweep against the walls, the paddle and the bricks grid.CoverBox
// finds in the box its sweep passes through, and stops at the first it reaches; it bounces off it
// and sweeps on with what is left of the tick, so it never passes through a brick, however fast it
// goes, and glances off a corner. Where the paddle slides into the ball, geom.Collide pushes the
// ball back out.
package main

import (
	"bytes"
	_ "embed"
	"image/color"
	"image/png"
	"log"
	"math"
	"math/rand/v2"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed sprites.png
var spritesPNG []byte

//go:embed go-regular.ttf
var goRegular []byte

//go:embed paddle.wav
var paddleWAV []byte

//go:embed brick.wav
var brickWAV []byte

//go:embed wall.wav
var wallWAV []byte

//go:embed lose.wav
var loseWAV []byte

//go:embed music.qoa
var musicQOA []byte

const (
	seed         = 2026
	headingSize  = 32
	headingRunes = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	soundVolume  = -6
	musicVolume  = -9
	volumeStep   = 3
	quietest     = -24
	loudest      = 12
)

const (
	orderBricks int32 = iota
	orderPaddle
	orderBall
	orderShade
	orderText
)

var (
	field      = geom.BoxFromSize(geom.Sz(320.0, 180.0))
	background = color.NRGBA{R: 16, G: 18, B: 28, A: 255}
	config     = engine.Config{Title: "Breakout", Size: geom.Sz(960, 540)}
)

func main() {
	if err := engine.Run(config, seeded(seed), window.New()); err != nil {
		log.Fatal(err)
	}
}

func seeded(seed uint64) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		g, err := load(services)
		if err != nil {
			return nil, err
		}
		g.source.Seed(0, seed)

		return &title{game: g}, nil
	}
}

// game is what every scene shares: the sprites, the fonts and the sounds, loaded once, the volume
// of the mix and the source of everything random.
type game struct {
	brick   draw.Sprite
	paddle  draw.Sprite
	ball    draw.Sprite
	heading text.Font
	font    text.Font
	audio   *engine.Audio
	sounds  struct {
		paddle audio.Clip
		brick  audio.Clip
		wall   audio.Clip
		lose   audio.Clip
		music  audio.Clip
	}
	volume float32
	source rand.PCG
}

func load(services engine.Services) (*game, error) {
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

	g := &game{
		brick:   draw.Sprite{Texture: sheet, Region: geom.BoxFromMin(geom.Pt(0, 0), geom.Sz(20, 8))},
		paddle:  draw.Sprite{Texture: sheet, Region: geom.BoxFromMin(geom.Pt(0, 8), geom.Sz(40, 6))},
		ball:    draw.Sprite{Texture: sheet, Region: geom.BoxFromMin(geom.Pt(44, 0), geom.Sz(6, 6))},
		heading: text.FontFromFace(heading, services.Textures, headingRunes),
		font:    text.BasicFont(services.Textures),
		audio:   services.Audio,
	}

	if err := g.loadSounds(); err != nil {
		return nil, err
	}

	return g, nil
}

func (g *game) loadSounds() error {
	sounds := []struct {
		wav  []byte
		clip *audio.Clip
	}{
		{paddleWAV, &g.sounds.paddle},
		{brickWAV, &g.sounds.brick},
		{wallWAV, &g.sounds.wall},
		{loseWAV, &g.sounds.lose},
	}
	for _, sound := range sounds {
		buffer, err := audio.DecodeWAV(bytes.NewReader(sound.wav))
		if err != nil {
			return err
		}
		*sound.clip = g.audio.Load(buffer)
	}

	music, err := audio.DecodeQOA(bytes.NewReader(musicQOA))
	if err != nil {
		return err
	}
	g.sounds.music = g.audio.Load(music)

	return nil
}

// clear clears the screen and returns the matrix of the playfield onto it.
func (g *game) clear(screen *engine.Screen) geom.Matrix[float32] {
	screen.Clear(background)

	return g.fit(screen.Size()).Cast[float32]()
}

// fit returns the matrix that draws the playfield in the middle of a screen of the size, at the
// largest whole zoom that shows it all, so its pixels stay square.
func (g *game) fit(screen geom.Size[int]) geom.Matrix[float64] {
	zoom := max(1, math.Floor(field.Size().FitFactor(screen.Float())))
	corner := screen.Float().Vector().Subtract(field.Size().Vector().Multiply(zoom)).Divide(2).Round()

	return geom.TranslationMatrix(corner.X, corner.Y).Scale(zoom, zoom)
}

// play sounds the clip from where along the playfield x is, from the left speaker to the right.
func (g *game) play(clip audio.Clip, x float64) {
	g.audio.Play(clip, audio.Playback{Volume: soundVolume, Pan: float32(x/field.Width()*2 - 1)})
}

// turnVolume turns the whole mix a step down on minus and up on equals, silent at the bottom.
func (g *game) turnVolume(pressed input.Set[input.Key]) {
	step := float32(0)
	if pressed.Contains(input.KeyMinus) {
		step -= volumeStep
	}
	if pressed.Contains(input.KeyEqual) {
		step += volumeStep
	}
	if step == 0 {
		return
	}

	g.volume = geom.Clamp(g.volume+step, quietest, loudest)
	if g.volume == quietest {
		g.audio.SetVolume(float32(math.Inf(-1)))
		return
	}

	g.audio.SetVolume(g.volume)
}

// centered draws the line in the font centered across the playfield, which the matrix puts on the
// screen, its top at y.
func (g *game) centered(screen *engine.Screen, playfield geom.Matrix[float32], font text.Font, line string, y float32, tint draw.Tint) {
	x := float32(math.Round(float64(float32(field.Width())-font.Measure(line).Width) / 2))
	font.Draw(screen, line, playfield.Translate(x, y), draw.Style{Tint: tint, Order: orderText})
}

// at returns the transform that draws a sprite centered on the point.
func at(point geom.Point[float64]) geom.Matrix[float32] {
	return geom.TranslationMatrix(float32(point.X), float32(point.Y))
}
