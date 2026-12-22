package main

import (
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
)

func TestSetup(t *testing.T) {
	t.Run("opens on the title, the new game focused", func(t *testing.T) {
		g, opened := titled(t)

		assert.True(t, shows(g, opened.game, "PLATFORMER"))
		assert.Equal[ui.Widget](t, opened.root.Focused(), &opened.start)
	})
	t.Run("fails to start without its files", func(t *testing.T) {
		bare := config
		bare.Files, bare.Saves = nil, t.TempDir()

		_, err := engine.New(bare, setup, driver.Features{})
		assert.ErrorIs(t, err, engine.ErrAssetNotLoaded)
	})
}

func TestReplay(t *testing.T) {
	t.Run("plays a run back as it was recorded, its menus and its console among it", func(t *testing.T) {
		enginetest.CheckReplay(t, config, setup, visit)
	})
}

// visit starts a game from the title and plays a little of every part of it: running, jumping and
// firing through the first level, the console beginning the second, and a pause.
func visit(g *enginetest.Game) {
	g.Press(input.KeyEnter)
	g.Step(2)
	run(g, 150)
	typed(g, "level 2")
	run(g, 60)
	g.Press(input.KeyEscape)
	g.Press(input.KeyEnter)
	run(g, 30)
}

// run plays the level for the given number of frames: running right, firing, and jumping in turns.
func run(g *enginetest.Game, frames int) {
	for frame := range frames {
		keys := input.SetOf(input.KeyArrowRight, input.KeyX)
		if frame%40 < 20 {
			keys = keys.Add(input.KeySpace)
		}
		g.Input.Keys = keys
		g.Step(1)
	}
	g.Input.Keys = input.Set[input.Key]{}
}

// typed shows the console, types the line into it, runs it and hides the console again.
func typed(g *enginetest.Game, line string) {
	g.Press(input.KeyBackquote)
	g.Type(line)
	g.Press(input.KeyEnter)
	g.Press(input.KeyBackquote)
	g.Step(1)
}

// titled returns the game of the setup, two frames into it, and the title it opened on.
func titled(t *testing.T) (*enginetest.Game, *title) {
	t.Helper()

	return titledIn(t, t.TempDir())
}

// titledIn returns the game keeping its profile in the directory, two frames into it, and the title
// it opened on.
func titledIn(t *testing.T, directory string) (*enginetest.Game, *title) {
	t.Helper()

	return titledWith(t, keptIn(directory))
}

// titledWith returns the game of the config, two frames into it, and the title it opened on.
func titledWith(t *testing.T, config engine.Config) (*enginetest.Game, *title) {
	t.Helper()

	var opened *title
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		services.Features.Audio, services.Features.Fullscreen = true, true
		s, err := setup(services)
		opened, _ = s.(*title)

		return s, err
	})
	g.Step(2)

	return g, opened
}

// profileIn returns the profile a game keeping its saves in the directory starts with.
func profileIn(t *testing.T, directory string) profile {
	t.Helper()
	_, opened := titledIn(t, directory)

	return opened.game.profile
}

// keptIn returns the config of the game keeping its saves in the directory.
func keptIn(directory string) engine.Config {
	kept := config
	kept.Saves = directory

	return kept
}

// playing returns a game started on the play of the level of the number, a frame into it, and the
// play.
func playing(t *testing.T, number int) (*enginetest.Game, *play) {
	t.Helper()

	return playingWith(t, config, number)
}

// playingWith returns a game of the config started on the play of the level of the number, a
// frame into it, and the play.
func playingWith(t *testing.T, config engine.Config, number int) (*enginetest.Game, *play) {
	t.Helper()

	var p *play
	g := enginetest.Start(t, config, setupPlaying(number, &p))
	g.Step(1)

	return g, p
}

// setupPlaying returns the setup of the game opening on the play of the level of the number, which
// it keeps in the play given unless it is nil.
func setupPlaying(number int, kept **play) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		shared, err := newGame(services)
		if err != nil {
			return nil, err
		}
		p := shared.play.from(number)
		if kept != nil {
			*kept = p
		}

		return p, nil
	}
}

// shows reports whether the last frame of the game drew the text, in the font of the menus or
// that of the play.
func shows(g *enginetest.Game, shared *game, text string) bool {
	menus := shared.theme.Get(shared.assets).Label.Font.Texts(g.Annotations(), g.Commands())
	status := shared.font.Texts(g.Annotations(), g.Commands())

	return slices.Contains(slices.Collect(menus), text) || slices.Contains(slices.Collect(status), text)
}

// watched returns the files of the game in a file system a test changes, each modified at the
// start of time.
func watched() fstest.MapFS {
	watched := fstest.MapFS{}
	err := fs.WalkDir(files(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files(), name)
		watched[name] = &fstest.MapFile{Data: data, ModTime: time.Unix(0, 0)}

		return err
	})
	if err != nil {
		panic(err)
	}

	return watched
}

// touch writes the data to the file at the path, modified a second after it was last.
func touch(files fstest.MapFS, path string, data []byte) {
	files[path] = &fstest.MapFile{Data: data, ModTime: files[path].ModTime.Add(time.Second)}
}

// click clicks the left mouse button on the middle of the widget of the root.
func click(t *testing.T, g *enginetest.Game, root *ui.Root, widget ui.Widget) {
	t.Helper()
	bounds, ok := root.Bounds(widget)
	assert.True(t, ok, "the widget is laid out: ")
	g.Click(input.MouseButtonLeft, bounds.Center())
	g.Step(1)
}
