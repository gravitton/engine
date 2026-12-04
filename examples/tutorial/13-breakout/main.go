// Breakout is a game step of the tutorial, every step before it in one game: a wall of bricks to
// clear with a ball off a paddle, three waves of it, each faster, and three lives to do it in.
package main

import (
	"bytes"
	_ "embed"
	"image/png"
	"log/slog"
	"math"
	"os"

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

//go:embed assets/sprites.png
var spritesPNG []byte

//go:embed assets/go-regular.ttf
var goRegular []byte

//go:embed assets/paddle.wav
var paddleWAV []byte

//go:embed assets/brick.wav
var brickWAV []byte

//go:embed assets/wall.wav
var wallWAV []byte

//go:embed assets/lose.wav
var loseWAV []byte

//go:embed assets/music.qoa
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
	pauseLower   = 12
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
	background = draw.RGB(16, 18, 28)
	white      = draw.RGB(255, 255, 255)
	gold       = draw.RGB(255, 208, 96)
	muted      = draw.RGB(160, 170, 200)
	shade      = draw.NRGBA(0, 0, 0, 160)
	unit       = draw.SolidSprite(geom.SzU(1))
	config     = engine.Config{Title: "Breakout", Size: geom.Sz(960, 540), Seed: seed}
)

func main() {
	if err := engine.Run(config, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	g, err := load(services)
	if err != nil {
		return nil, err
	}

	return &title{game: g}, nil
}

// game is what every scene shares: the sprites, the fonts and the sounds, loaded once, the volume
// of the mix the player turned, and how far below it the scene shown lowers it.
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
	volume  float32
	lowered float32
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

// fit returns the matrix that draws the playfield in the middle of a screen of the size, at the
// largest whole zoom that shows it all, so its pixels stay square.
func (g *game) fit(screen geom.Size[int]) geom.Matrix[float64] {
	zoom := max(1, math.Floor(field.Size().FitFactor(screen.Float())))
	corner := screen.Float().Vector().Subtract(field.Size().Vector().Multiply(zoom)).Divide(2).Round()

	return geom.TranslationMatrix(corner.XY()).Scale(zoom, zoom)
}

// sound plays the clip from where along the playfield x is, from the left speaker to the right.
func (g *game) sound(clip audio.Clip, x float64) {
	g.audio.Play(clip, audio.Playback{Volume: soundVolume, Pan: float32(x/field.Width()*2 - 1)})
}

// turnVolume turns the whole mix a step down on minus and up on equals, silent at the bottom.
func (g *game) turnVolume(pressed input.Set[input.Key]) {
	step := float32(pressed.Sign(input.KeyMinus, input.KeyEqual)) * volumeStep
	if step == 0 {
		return
	}

	g.volume = geom.Clamp(g.volume+step, quietest, loudest)
	g.mix()
}

// lower lowers the mix the decibels given below the volume the player turned, none for zero.
func (g *game) lower(decibels float32) {
	g.lowered = decibels
	g.mix()
}

// mix sets the volume of the mix: the player's lowered by the scene shown, silent at the quietest.
func (g *game) mix() {
	if g.volume == quietest {
		g.audio.SetVolume(float32(math.Inf(-1)))
		return
	}

	g.audio.SetVolume(g.volume - g.lowered)
}

// centered draws the line in the font centered across the playfield, which the matrix puts on the
// screen, its top at y.
func (g *game) centered(screen *engine.Screen, playfield geom.Matrix[float64], font text.Font, line string, y float64, tint draw.Color) {
	x := math.Round((field.Width() - font.Measure(line).Width) / 2)
	font.Draw(screen, line, playfield.Translate(x, y), draw.Style{Tint: tint, Order: orderText})
}
