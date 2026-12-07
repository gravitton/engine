// Assets is a little stage of sprites loaded from files: a walker standing, walking and waving side
// by side, each an animation of a sheet exported from an editor of sprites, between a crate and a
// barrel packed into a picture of their own, and a knock on a click. Run with -files, it reads them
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

//go:embed assets/walker.json assets/walker.png assets/props.json assets/props.png assets/knock.wav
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
	walker, err := engine.Load(services.Assets, "walker.json", loadWalker)
	if err != nil {
		return nil, err
	}
	props, err := engine.Load(services.Assets, "props.json", loadProps)
	if err != nil {
		return nil, err
	}
	knock, err := services.Assets.Clip("knock.wav")
	if err != nil {
		return nil, err
	}

	return &scene{assets: services.Assets, audio: services.Audio, walker: walker, props: props, knock: knock}, nil
}

type scene struct {
	assets *engine.Assets
	audio  *engine.Audio
	walker engine.Asset[walker]
	props  engine.Asset[props]
	knock  audio.Clip

	players [3]animation.Player
}

func (s *scene) Tick(context *engine.Context) {
	walker := s.walker.Get(s.assets)
	for i, played := range []animation.Animation{walker.idle, walker.walk, walker.wave} {
		s.players[i] = s.players[i].Play(played).Tick()
	}

	if context.Input.Mouse.Pressed.Contains(input.MouseButtonLeft) {
		s.audio.Play(s.knock, audio.Playback{})
	}
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)

	bounds := screen.Bounds()
	center := bounds.Center()
	ground := center.Y + 8*zoom
	screen.Draw(draw.UnitSprite(), geom.Bx(geom.Pt(bounds.Min.X, ground), bounds.Max).Matrix(), draw.Style{Tint: floor})

	walker, props := s.walker.Get(s.assets), s.props.Get(s.assets)
	for i, player := range s.players {
		x := center.X + float64(i-1)*spacing
		screen.Draw(walker.animations.Sprite(player), geom.TranslationMatrix(x, ground).Scale(zoom, zoom), draw.Style{})
	}
	screen.Draw(props.crate, geom.TranslationMatrix(center.X-spacing/2, ground).Scale(zoom, zoom), draw.Style{})
	screen.Draw(props.barrel, geom.TranslationMatrix(center.X+spacing/2, ground).Scale(zoom, zoom), draw.Style{})
}

// walker is the animations of the walker, standing, walking and waving.
type walker struct {
	animations       animation.Animations
	idle, walk, wave animation.Animation
}

// loadWalker returns the walker of the atlas in the data, with its picture named from the path,
// every frame standing on its feet.
func loadWalker(assets *engine.Assets, file string, data []byte) (walker, error) {
	sheet, texture, err := loadAtlas(assets, file, data)
	if err != nil {
		return walker{}, err
	}

	var w walker
	for _, tag := range []struct {
		name string
		slot *animation.Animation
	}{{"idle", &w.idle}, {"walk", &w.walk}, {"wave", &w.wave}} {
		strip, ok := sheet.Strip(texture, tag.name)
		if !ok {
			return walker{}, errors.New("assets: no tag of the walker").WithField("name", tag.name)
		}
		for i := range strip.Frames {
			strip.Frames[i].Sprite = feet(strip.Frames[i].Sprite)
		}
		*tag.slot = w.animations.Add(strip)
	}

	return w, nil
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
	for _, sprite := range []struct {
		name   string
		sprite *draw.Sprite
	}{{"crate.png", &p.crate}, {"barrel.png", &p.barrel}} {
		found, ok := sheet.Sprite(texture, sprite.name)
		if !ok {
			return props{}, errors.New("assets: no sprite of the props").WithField("name", sprite.name)
		}
		*sprite.sprite = feet(found)
	}

	return p, nil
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

// feet returns the sprite with its origin at the middle of its bottom edge, so it is drawn standing
// on the point of its transform.
func feet(sprite draw.Sprite) draw.Sprite {
	sprite.Origin = geom.Pt(0, float64(sprite.Region.Height())/2)

	return sprite
}
