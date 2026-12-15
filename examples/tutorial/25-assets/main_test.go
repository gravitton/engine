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

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestScene(t *testing.T) {
	t.Run("plays the walker standing, walking and waving side by side", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Files: files()}, setup)

		g.Step(1)
		assert.Equal(t, cells(g), []geom.Point[int]{geom.Pt(0, 0), geom.Pt(0, 1), geom.Pt(0, 2)})
		g.Step(8)
		assert.Equal(t, cells(g), []geom.Point[int]{geom.Pt(0, 0), geom.Pt(1, 1), geom.Pt(1, 2)})
		g.Step(22)
		assert.Equal(t, cells(g), []geom.Point[int]{geom.Pt(1, 0), geom.Pt(3, 1), geom.Pt(1, 2)})
	})
	t.Run("stands the crate and the barrel between them", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Files: files()}, setup)
		g.Step(1)

		crate, barrel := g.Commands()[4], g.Commands()[5]
		assert.Equal(t, crate.Sprite.Region, geom.BoxFromSize(geom.Sz(16, 16)))
		assert.Equal(t, barrel.Sprite.Region, geom.BoxFromMin(geom.Pt(16, 0), geom.Sz(12, 16)))
		assert.Equal(t, enginetest.Center(crate).Y, enginetest.Center(barrel).Y)
	})
	t.Run("knocks on a click", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Files: files()}, setup)

		g.Step(1)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)

		assert.Equal(t, g.Plays(), []audio.Play{{Clip: 1}})
	})
	t.Run("times the walker anew as its second sheet is copied in while it runs", func(t *testing.T) {
		files := watched()
		g := enginetest.Start(t, engine.Config{Files: files, HotReload: true}, setup)
		g.Step(1)

		touch(files, "walker.json", variant(t, "walker-2.json"))
		g.Input.Elapsed = time.Second / 2
		g.Step(1)
		assert.Equal(t, cells(g)[0], geom.Pt(0, 0))
		g.Input.Elapsed = time.Second / engine.TickRate
		g.Step(4)
		assert.Equal(t, cells(g)[0], geom.Pt(1, 0))
	})
	t.Run("keeps the walker of a sheet that loses a tag", func(t *testing.T) {
		files := watched()
		g := enginetest.Start(t, engine.Config{Files: files, HotReload: true}, setup)
		g.Step(1)

		touch(files, "walker.json", bytes.ReplaceAll(files["walker.json"].Data, []byte(`"wave"`), []byte(`"bow"`)))
		g.Input.Elapsed = time.Second / 2
		g.Step(1)

		assert.Equal(t, cells(g)[2].Y, 2)
	})
	t.Run("draws the second picture as it is copied in while it runs", func(t *testing.T) {
		files := watched()
		g := enginetest.Start(t, engine.Config{Files: files, HotReload: true}, setup)
		g.Step(1)
		crate := enginetest.Center(g.Commands()[4])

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
		assert.Equal(t, variant(t, "walker.json"), variant(t, "walker-1.json"))
	})
	t.Run("fails to start without its files", func(t *testing.T) {
		_, err := engine.New(engine.Config{}, setup, driver.Features{})

		assert.ErrorIs(t, err, engine.ErrLoad)
	})
}

// cells returns the cells of the sheet each walker shows, from the left.
func cells(g *enginetest.Game) []geom.Point[int] {
	var cells []geom.Point[int]
	for _, command := range g.Commands()[1:4] {
		cells = append(cells, command.Sprite.Region.Min.Divide(16))
	}

	return cells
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
