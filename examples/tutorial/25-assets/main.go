// Assets is a campfire between a crate and a barrel, loaded from files: the fire an animation of a
// sheet exported from an editor of sprites, the props packed into a picture of their own, and a
// click throwing a log on, which knocks and makes the fire blaze up. Run with -files, it reads them
// from a directory and shows a file changed there while it runs.
package main

import (
	"embed"
	"flag"
	"io/fs"
	"log/slog"
	"os"
	"path"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/animation"
	"github.com/gravitton/engine/atlas"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

const (
	zoom    = 6
	spacing = 160
)

//go:embed assets/fire.json assets/fire.png assets/props.json assets/props.png assets/knock.wav
var embedded embed.FS

var (
	background = draw.RGB(24, 24, 40)
	floor      = draw.RGB(70, 70, 100)
)

func main() {
	directory := flag.String("files", "", "read the files from the directory, showing those that change")
	flag.Parse()

	config := engine.Config{Title: "Assets", Files: files()}
	if *directory != "" {
		config.Files, config.HotReload = os.DirFS(*directory), true
	}

	if err := engine.Run(config, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func files() fs.FS {
	files, err := fs.Sub(embedded, "assets")
	if err != nil {
		panic(err)
	}

	return files
}

func setup(services engine.Services) (engine.Scene, error) {
	fire, err := services.Assets.Load("fire.json", loadFire)
	if err != nil {
		return nil, err
	}
	props, err := services.Assets.Load("props.json", loadProps)
	if err != nil {
		return nil, err
	}
	knock, err := services.Assets.Clip("knock.wav")
	if err != nil {
		return nil, err
	}

	return &scene{assets: services.Assets, audio: services.Audio, fire: fire, props: props, knock: knock}, nil
}

type scene struct {
	assets *engine.Assets
	audio  *engine.Audio
	fire   engine.Asset[fire]
	props  engine.Asset[props]
	knock  audio.Clip
	player animation.Player
}

// Tick burns the fire, and blazes it up for one play of the blaze each time a click throws a log
// on.
//
//engine:simulation
func (s *scene) Tick(context *engine.Context) {
	fire := s.fire.Get(s.assets)
	s.player = s.player.Tick()

	switch {
	case context.Input.Mouse.Pressed.Contains(input.MouseButtonLeft):
		s.audio.Play(s.knock, audio.Playback{})
		s.player = animation.Player{Animation: fire.blaze}
	case s.player.Animation == fire.blaze && !fire.animations.IsDone(s.player):
	default:
		s.player = s.player.Play(fire.burn)
	}
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)

	bounds := screen.Bounds()
	center := bounds.Center()
	ground := center.Y + 8*zoom
	screen.Draw(draw.UnitSprite(), geom.Bx(geom.Pt(bounds.Min.X, ground), bounds.Max).Matrix(), draw.Style{Tint: floor})

	fire, props := s.fire.Get(s.assets), s.props.Get(s.assets)
	screen.Draw(props.crate, geom.TranslationMatrix(center.X-spacing, ground).Scale(zoom, zoom), draw.Style{})
	screen.Draw(fire.animations.Sprite(s.player), geom.TranslationMatrix(center.X, ground).Scale(zoom, zoom), draw.Style{})
	screen.Draw(props.barrel, geom.TranslationMatrix(center.X+spacing, ground).Scale(zoom, zoom), draw.Style{})
}

// fire is the animations of the fire, burning and blazing up.
type fire struct {
	animations  animation.Animations
	burn, blaze animation.Animation
}

// loadFire returns the fire of the atlas in the data, with its picture named from the path, every
// frame standing on its logs.
func loadFire(assets *engine.Assets, file string, data []byte) (fire, error) {
	sheet, texture, err := loadAtlas(assets, file, data)
	if err != nil {
		return fire{}, err
	}

	var f fire
	if f.burn, err = f.add(sheet, texture, "burn"); err != nil {
		return fire{}, err
	}
	if f.blaze, err = f.add(sheet, texture, "blaze"); err != nil {
		return fire{}, err
	}

	return f, nil
}

// add adds the strip of the tag of the sheet to the animations of the fire, and returns its
// animation.
func (f *fire) add(sheet atlas.Atlas, texture draw.Texture, tag string) (animation.Animation, error) {
	strip, ok := sheet.Strip(texture, tag)
	if !ok {
		return animation.Animation{}, errors.New("assets: no tag of the fire").WithField("name", tag)
	}
	for i := range strip.Frames {
		strip.Frames[i].Sprite = feet(strip.Frames[i].Sprite)
	}

	return f.animations.Add(strip), nil
}

// props is the sprites of the props, a crate and a barrel.
type props struct {
	crate, barrel draw.Sprite
}

// loadProps returns the props of the atlas in the data, with their picture named from the path,
// each standing on its bottom.
func loadProps(assets *engine.Assets, file string, data []byte) (props, error) {
	sheet, texture, err := loadAtlas(assets, file, data)
	if err != nil {
		return props{}, err
	}

	var p props
	if p.crate, err = prop(sheet, texture, "crate.png"); err != nil {
		return props{}, err
	}
	if p.barrel, err = prop(sheet, texture, "barrel.png"); err != nil {
		return props{}, err
	}

	return p, nil
}

// prop returns the sprite of the name in the sheet, standing on its bottom.
func prop(sheet atlas.Atlas, texture draw.Texture, name string) (draw.Sprite, error) {
	sprite, ok := sheet.Sprite(texture, name)
	if !ok {
		return draw.Sprite{}, errors.New("assets: no sprite of the props").WithField("name", name)
	}

	return feet(sprite), nil
}

// loadAtlas returns the atlas in the data and the texture of its picture, named beside the file.
func loadAtlas(assets *engine.Assets, file string, data []byte) (atlas.Atlas, draw.Texture, error) {
	sheet, err := atlas.Parse(data)
	if err != nil {
		return atlas.Atlas{}, draw.Texture{}, err
	}
	texture, err := assets.Texture(path.Join(path.Dir(file), sheet.Image()))
	if err != nil {
		return atlas.Atlas{}, draw.Texture{}, err
	}

	return sheet, texture, nil
}

// feet returns the sprite with its origin lowered to the bottom edge of its region, so it is drawn
// standing on the point of its transform, the across of a trimmed frame kept.
func feet(sprite draw.Sprite) draw.Sprite {
	sprite.Origin.Y = float64(sprite.Region.Height()) / 2

	return sprite
}
