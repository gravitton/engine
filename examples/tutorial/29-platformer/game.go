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
// the tunes, and the tune playing;
// the debug tools; the scenes kept from one run to the next; and the profile and the file it is
// kept in, which the title snapshots, since its ticks read it.
type game struct {
	font     text.Font
	theme    *theme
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

	profileFile string
	profile     profile
}

// sound is a clip and the volume it plays at.
type sound struct {
	clip   audio.Clip
	volume float32
}

// newGame returns the game of the services, its files loaded and its profile read from the file of
// the path, a new one where the file holds none it reads, which it logs.
func newGame(services engine.Services, path string) (*game, error) {
	g := &game{
		font:        text.BasicFont(services.Textures),
		audio:       services.Audio,
		assets:      services.Assets,
		window:      services.Window,
		features:    services.Features,
		canvas:      services.Textures.CreateTarget(view.Size().Int()),
		lights:      services.Textures.CreateTarget(view.Size().Int()),
		glow:        services.Textures.CreateFromImage(glowPicture()),
		profileFile: path,
		profile:     newProfile(),
	}
	if err := g.profile.load(path); err != nil {
		slog.Warn("profile not loaded", "path", path, "err", err)
	}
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

// load loads the files of the game: the font of the menus, the sheet, the levels, the sounds and
// the tunes, kept encoded.
func (g *game) load(textures *engine.Textures) error {
	menu, err := engine.Load(g.assets, "go-regular.ttf", func(_ *engine.Assets, _ string, data []byte) (text.Font, error) {
		return menuFont(textures, data)
	})
	if err != nil {
		return err
	}
	g.theme = newTheme(textures, menu.Get(g.assets))

	sheet, err := g.assets.Texture("sheet.png")
	if err != nil {
		return err
	}
	g.sprites = newSprites(sheet)

	for i := range g.levels {
		if g.levels[i], err = engine.Load(g.assets, "level-"+strconv.Itoa(i+1)+".txt", loadLevel); err != nil {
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

// standing is the origin of a sprite drawn standing on the bottom edge of its cell, from its center.
var standing = geom.Pt(0.0, tileSize/2)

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

// newSprites returns the sprites of the sheet, a cell a tile in size.
func newSprites(sheet draw.Texture) sprites {
	s := sprites{
		grass: cell(sheet, 0, 0),
		dirt:  cell(sheet, 1, 0),
		flag:  cell(sheet, 6, 0),
		spike: cell(sheet, 7, 0),
	}
	s.coin = s.animations.Add(strip(sheet, 0, 8, geom.Point[float64]{}, 2, 3, 4, 5))
	s.idle = s.animations.Add(strip(sheet, 1, 30, standing, 0))
	s.run = s.animations.Add(strip(sheet, 1, 5, standing, 1, 2, 3, 2))
	s.jump = s.animations.Add(strip(sheet, 1, 30, standing, 4))
	s.slime = s.animations.Add(strip(sheet, 2, 12, standing, 0, 1))

	return s
}

// cell returns the sprite of the cell of the sheet at the column and the row.
func cell(sheet draw.Texture, column, row int) draw.Sprite {
	region := geom.BoxFromSize(geom.SzU(tileSize)).Translate(geom.Vec(column*tileSize, row*tileSize))

	return draw.Sprite{Texture: sheet, Region: region}
}

// strip returns the looping strip of the cells of the row of the sheet at the columns, each shown
// for the ticks and drawn from the origin.
func strip(sheet draw.Texture, row, ticks int, origin geom.Point[float64], columns ...int) animation.Strip {
	frames := make([]animation.Frame, len(columns))
	for i, column := range columns {
		sprite := cell(sheet, column, row)
		sprite.Origin = origin
		frames[i] = animation.Frame{Sprite: sprite, Ticks: ticks}
	}

	return animation.Strip{Frames: frames, Loop: true}
}

// menuFont returns the font of the menus, the TrueType face in the data baked at its size.
func menuFont(textures *engine.Textures, data []byte) (text.Font, error) {
	parsed, err := opentype.Parse(data)
	if err != nil {
		return text.Font{}, err
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: fontSize, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return text.Font{}, err
	}

	return text.FontFromFace(face, textures, text.ASCII), nil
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
