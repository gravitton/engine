package main

import (
	"bytes"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestScene(t *testing.T) {
	t.Run("burns the fire frame by frame", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Files: files()}, setup)

		g.Step(1)
		assert.Equal(t, flame(g), geom.Pt(0, 0))
		g.Step(9)
		assert.Equal(t, flame(g), geom.Pt(1, 0))
		assert.Equal(t, ticksPerFrame(g), 9)
	})
	t.Run("stands the crate, the fire and the barrel on one ground", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Files: files()}, setup)
		g.Step(1)

		crate, fire, barrel := g.Commands()[1], g.Commands()[2], g.Commands()[3]
		assert.Equal(t, crate.Sprite.Region, geom.BoxFromSize(geom.Sz(16, 16)))
		assert.Equal(t, barrel.Sprite.Region, geom.BoxFromMin(geom.Pt(16, 0), geom.Sz(12, 16)))
		assert.Equal(t, enginetest.Center(crate).Y, enginetest.Center(barrel).Y)
		assert.Equal(t, enginetest.Center(fire).Y, enginetest.Center(crate).Y-4*zoom)
	})
	t.Run("knocks and blazes up on a click, and burns again once the blaze has played through", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Files: files()}, setup)

		g.Step(1)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		g.Input.MouseButtons = input.Set[input.MouseButton]{}
		assert.Equal(t, g.Plays(), []audio.Play{{Clip: 1}})
		assert.Equal(t, flame(g), geom.Pt(0, 1))
		g.Step(23)
		assert.Equal(t, flame(g), geom.Pt(3, 1))
		g.Step(1)
		assert.Equal(t, flame(g), geom.Pt(0, 0))
	})
	t.Run("blazes up anew on a click during a blaze", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Files: files()}, setup)

		g.Step(1)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		g.Input.MouseButtons = input.Set[input.MouseButton]{}
		g.Step(18)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		g.Input.MouseButtons = input.Set[input.MouseButton]{}
		assert.Equal(t, g.Plays(), []audio.Play{{Clip: 1}})
		assert.Equal(t, flame(g), geom.Pt(0, 1))
		g.Step(12)
		assert.Equal(t, flame(g), geom.Pt(2, 1))
	})
	t.Run("slows the fire as its second sheet is copied in while it runs", func(t *testing.T) {
		files := watched()
		g := enginetest.Start(t, engine.Config{Files: files, HotReload: true}, setup)
		g.Step(1)

		touch(files, "fire.json", variant(t, "fire-2.json"))
		g.Input.Elapsed = time.Second / 2
		g.Step(1)
		g.Input.Elapsed = time.Second / clock.TickRate
		assert.Equal(t, ticksPerFrame(g), 24)
	})
	t.Run("keeps the fire of a sheet that loses a tag", func(t *testing.T) {
		files := watched()
		g := enginetest.Start(t, engine.Config{Files: files, HotReload: true}, setup)
		g.Step(1)

		broken := bytes.ReplaceAll(variant(t, "fire-2.json"), []byte(`"blaze"`), []byte(`"flare"`))
		touch(files, "fire.json", broken)
		g.Input.Elapsed = time.Second / 2
		g.Step(1)
		g.Input.Elapsed = time.Second / clock.TickRate
		assert.Equal(t, ticksPerFrame(g), 9)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		assert.Equal(t, flame(g).Y, 1)
	})
	t.Run("draws the second picture as it is copied in while it runs", func(t *testing.T) {
		files := watched()
		g := enginetest.Start(t, engine.Config{Files: files, HotReload: true}, setup)
		g.Step(1)
		crate := enginetest.Center(g.Commands()[1])

		data := variant(t, "props-2.png")
		touch(files, "props.png", data)
		g.Input.Elapsed = time.Second / 2
		g.Step(1)

		picture, err := png.Decode(bytes.NewReader(data))
		assert.NoError(t, err)
		assert.Equal(t, g.Capture().RGBAAt(int(crate.X), int(crate.Y)), color.RGBAModel.Convert(picture.At(8, 8)).(color.RGBA))
	})
	t.Run("loads the first of each pair of variants", func(t *testing.T) {
		assert.Equal(t, variant(t, "props.png"), variant(t, "props-1.png"))
		assert.Equal(t, variant(t, "fire.json"), variant(t, "fire-1.json"))
	})
	t.Run("fails to start without its files", func(t *testing.T) {
		_, err := engine.New(engine.Config{}, setup, driver.Features{})

		assert.ErrorIs(t, err, engine.ErrAssetNotLoaded)
	})
}

// flame returns the cell of the sheet the fire shows: its frame across, and its tag down.
func flame(g *enginetest.Game) geom.Point[int] {
	return g.Commands()[2].Sprite.Region.Min.DivideXY(16, 24)
}

// ticksPerFrame steps the game to the next frame of the fire, and returns the ticks it then shows
// that frame for, or none where the fire stays on one frame for a second.
func ticksPerFrame(g *enginetest.Game) int {
	shown := flame(g)
	for range clock.TickRate {
		g.Step(1)
		if flame(g) != shown {
			break
		}
	}
	shown = flame(g)
	for ticks := range clock.TickRate {
		g.Step(1)
		if flame(g) != shown {
			return ticks + 1
		}
	}

	return 0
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

// variant returns the file of the name in the assets, one the README copies over a file the game
// loads while it runs.
func variant(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("assets/" + name)
	assert.NoError(t, err)

	return data
}
