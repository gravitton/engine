package main

import (
	"image"
	"image/color"
	"log/slog"
	"math"
	"strconv"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/animation"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

const (
	// levelCount is the number of levels of the game.
	levelCount = 3
	// glowSize is the size of the picture of a light, in texels.
	glowSize = 32
)

// The volume of every sound and tune, in decibels.
const (
	jumpVolume  = -14
	shotVolume  = -18
	coinVolume  = -10
	hurtVolume  = -6
	winVolume   = -8
	titleVolume = -8
	caveVolume  = -10
)

// The buses the game plays on, each at the volume of its slider in the settings.
const (
	musicBus   audio.Bus = 1
	effectsBus audio.Bus = 2
)

// game is what every scene shares, loaded once: the fonts, the theme and the services they draw,
// sound and load through; the textures the play draws into, the sprites, the levels, the sounds and
// the tunes, and the tune playing; the debug tools; the scenes kept from one run to the next; and
// the profile, which the setup tracks as state the scenes share, since the ticks of the title and
// the play read and change it.
type game struct {
	font     text.Font
	theme    engine.Asset[*theme]
	audio    *engine.Audio
	assets   *engine.Assets
	window   *engine.Window
	features driver.Features

	canvas  draw.Texture
	lights  draw.Texture
	glow    draw.Texture
	sprites sprites
	levels  [levelCount]engine.Asset[level]
	sounds  struct {
		jump sound
		shot sound
		coin sound
		hurt sound
		win  sound
	}
	tunes struct {
		title sound
		cave  sound
	}
	tune struct {
		clip  audio.Clip
		voice audio.Voice
	}

	tools    *tools
	title    *title
	play     *play
	settings *settings

	profile profile
}

// sound is a clip and the volume it plays at.
type sound struct {
	clip   audio.Clip
	volume float32
}

// newGame returns the game of the services, its files loaded and its profile read from its saves, a
// new one where they hold none it reads, which it logs, and tracked as state the scenes share.
func newGame(services engine.Services) (*game, error) {
	g := &game{
		font:     text.BasicFont(services.Textures),
		audio:    services.Audio,
		assets:   services.Assets,
		window:   services.Window,
		features: services.Features,
		canvas:   services.Textures.CreateTarget(view.Size().Int()),
		lights:   services.Textures.CreateTarget(view.Size().Int()),
		glow:     services.Textures.CreateFromImage(glowPicture()),
		profile:  newProfile(),
	}
	if err := g.profile.load(services.Saves); err != nil {
		slog.Warn("profile not loaded", "err", err)
	}
	services.Shared.Track(g)
	g.applyVolume()

	if err := g.load(services.Textures); err != nil {
		return nil, err
	}
	g.tools = newTools(services, g.font)
	g.play = newPlay(g)
	g.title = newTitle(g)
	g.settings = newSettings(g)

	return g, nil
}

// Snapshot passes the profile, so a replay of a run started from another profile diverges at once
// rather than pressing another button.
//
//engine:simulation
func (g *game) Snapshot(visit func(pointer any)) {
	visit(&g.profile)
}

// load loads the files of the game: the theme of the menus in their font, the sheet, the levels,
// the sounds and the tunes, kept encoded.
func (g *game) load(textures *engine.Textures) error {
	var err error
	if g.theme, err = g.assets.Load("go-regular.ttf", themeOf(textures)); err != nil {
		return err
	}

	sheet, err := g.assets.Texture("sheet.png")
	if err != nil {
		return err
	}
	g.sprites = newSprites(sheet)

	for i := range g.levels {
		if g.levels[i], err = g.assets.Load("level-"+strconv.Itoa(i+1)+".txt", loadLevel); err != nil {
			return err
		}
	}

	files := []struct {
		name   string
		sound  *sound
		volume float32
	}{
		{"jump.wav", &g.sounds.jump, jumpVolume},
		{"shot.wav", &g.sounds.shot, shotVolume},
		{"coin.wav", &g.sounds.coin, coinVolume},
		{"hurt.wav", &g.sounds.hurt, hurtVolume},
		{"win.wav", &g.sounds.win, winVolume},
	}
	for _, file := range files {
		clip, err := g.assets.Clip(file.name)
		if err != nil {
			return err
		}
		*file.sound = sound{clip: clip, volume: file.volume}
	}

	tunes := []struct {
		name   string
		tune   *sound
		volume float32
	}{
		{"title.qoa", &g.tunes.title, titleVolume},
		{"cave.qoa", &g.tunes.cave, caveVolume},
	}
	for _, file := range tunes {
		clip, err := g.assets.EncodedClip(file.name)
		if err != nil {
			return err
		}
		*file.tune = sound{clip: clip, volume: file.volume}
	}

	return nil
}

// level returns the level of the number as its file was last loaded.
//
//engine:simulation
func (g *game) level(number int) level {
	return g.levels[number].Get(g.assets)
}

// sound plays the sound at its volume on the effects bus. Sound is what the player hears of a
// tick, never what a tick reads.
//
//engine:simulation
func (g *game) sound(s sound) {
	g.audio.Play(s.clip, audio.Playback{Volume: s.volume, Bus: effectsBus})
}

// playTune plays the tune looping on the music bus in place of the tune playing, and leaves the
// tune playing as it is where it is the same. The tune playing is read for that alone, so a tick run
// again, which starts the same tune, leaves it playing.
//
//engine:simulation
func (g *game) playTune(tune sound) {
	if g.tune.clip == tune.clip {
		return
	}

	g.audio.Stop(g.tune.voice)
	g.tune.clip = tune.clip
	g.tune.voice = g.audio.Play(tune.clip, audio.Playback{Volume: tune.volume, Loop: true, Bus: musicBus})
}

// applyVolume sets the volumes of the audio from the profile: the music and the effects each at its
// volume in decibels while the sound is on, and the whole mix silent while it is off.
//
//engine:simulation
func (g *game) applyVolume() {
	g.audio.SetBusVolume(musicBus, float32(g.profile.music))
	g.audio.SetBusVolume(effectsBus, float32(g.profile.effects))
	if !g.profile.sound {
		g.audio.SetVolume(float32(math.Inf(-1)))
		return
	}

	g.audio.SetVolume(0)
}

// sprites is the sprites of the sheet: the tiles, and the animations of the hero and the slimes,
// standing on the bottom of their cells, and of the coins, centered in theirs.
type sprites struct {
	animations animation.Animations
	grass      draw.Sprite
	dirt       draw.Sprite
	spike      draw.Sprite
	flag       draw.Sprite
	idle       animation.Animation
	run        animation.Animation
	jump       animation.Animation
	slime      animation.Animation
	coin       animation.Animation
}

// newSprites returns the sprites of the texture, a sheet of cells a tile in size.
func newSprites(texture draw.Texture) sprites {
	sheet := draw.Sheet{Texture: texture, Cell: geom.SzU(tileSize)}
	s := sprites{
		grass: sheet.Sprite(0, 0),
		dirt:  sheet.Sprite(1, 0),
		flag:  sheet.Sprite(6, 0),
		spike: sheet.Sprite(7, 0),
	}
	s.coin = s.animations.Add(strip(sheet, 0, 8, geom.DirectionNone, 2, 3, 4, 5))
	s.idle = s.animations.Add(strip(sheet, 1, 30, geom.Bottom, 0))
	s.run = s.animations.Add(strip(sheet, 1, 5, geom.Bottom, 1, 2, 3, 2))
	s.jump = s.animations.Add(strip(sheet, 1, 30, geom.Bottom, 4))
	s.slime = s.animations.Add(strip(sheet, 2, 12, geom.Bottom, 0, 1))

	return s
}

// strip returns the looping strip of the cells of the row of the sheet at the columns, each shown
// for the ticks and drawn from the point of its cell the anchor names.
func strip(sheet draw.Sheet, row, ticks int, anchor geom.Direction, columns ...int) animation.Strip {
	frames := make([]animation.Frame, len(columns))
	for i, column := range columns {
		frames[i] = animation.Frame{Sprite: sheet.Sprite(column, row).Anchored(anchor), Ticks: ticks}
	}

	return animation.Strip{Frames: frames, Loop: true}
}

// themeOf returns the decoder of the theme of the menus, in the TrueType face of the data baked at
// the size of their font.
func themeOf(textures *engine.Textures) func(*engine.Assets, string, []byte) (*theme, error) {
	return func(_ *engine.Assets, _ string, data []byte) (*theme, error) {
		parsed, err := opentype.Parse(data)
		if err != nil {
			return nil, err
		}
		face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: fontSize, DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			return nil, err
		}

		return newTheme(textures, text.FontFromFace(face, textures, text.ASCII)), nil
	}
}

// glowPicture returns the picture of a light: white, fading from its center, slowly and then
// quickly, to nothing at the edge of the circle it fills.
func glowPicture() image.Image {
	picture := image.NewNRGBA(image.Rect(0, 0, glowSize, glowSize))
	for y := range glowSize {
		for x := range glowSize {
			distance := math.Hypot(float64(x)+0.5-glowSize/2, float64(y)+0.5-glowSize/2) / (glowSize / 2)
			strength := max(1-float64(distance*distance), 0)
			picture.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: uint8(255 * strength)})
		}
	}

	return picture
}
