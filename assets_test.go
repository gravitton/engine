package engine_test

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"log/slog"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/errors"
	"github.com/gravitton/errors/errorstest"
	geom "github.com/gravitton/geometry"
)

func TestAssets_Texture(t *testing.T) {
	t.Run("creates the texture of the picture", func(t *testing.T) {
		g := loading(t, files(), false)
		texture, err := g.assets.Texture("red.png")
		g.step(1)

		assert.NoError(t, err)
		assert.Equal(t, texture.Size, geom.Sz(1, 1))
		assert.Equal(t, g.Frame.Creates, []driver.Create{{Texture: texture.ID, Size: texture.Size}})
		assert.Equal(t, g.Frame.Uploads, []driver.Upload{{Texture: texture.ID, Pixels: []byte{255, 0, 0, 255}}})
	})
	t.Run("returns the same texture for the path asked again", func(t *testing.T) {
		g := loading(t, files(), false)
		first, _ := g.assets.Texture("red.png")
		second, _ := g.assets.Texture("red.png")
		g.step(1)

		assert.Equal(t, second, first)
		assert.Length(t, g.Frame.Creates, 1)
	})
	for _, test := range []struct {
		name  string
		files fs.FS
		path  string
		cause error
	}{
		{"returns ErrAssetNotLoaded for a file that does not exist", files(), "blue.png", fs.ErrNotExist},
		{"returns ErrAssetNotLoaded for a file that is no picture", files(), "knock.wav", png.FormatError("not a PNG file")},
		{"returns ErrAssetNotLoaded for a game of no files", nil, "red.png", fs.ErrNotExist},
	} {
		t.Run(test.name, func(t *testing.T) {
			g := loading(t, test.files, false)
			texture, err := g.assets.Texture(test.path)

			assert.Equal(t, texture, draw.Texture{})
			assert.ErrorIs(t, err, engine.ErrAssetNotLoaded)
			assert.ErrorIs(t, err, test.cause)
			errorstest.AssertFields(t, err, map[string]any{"path": test.path})
		})
	}
	t.Run("uploads a picture changed while the game runs into the same texture", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		texture, _ := g.assets.Texture("red.png")
		g.step(1)

		touch(files, "red.png", pictureOf(1, 1, color.NRGBA{B: 255, A: 255}))
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Empty(t, g.Frame.Creates)
		assert.Equal(t, g.Frame.Uploads, []driver.Upload{{Texture: texture.ID, Pixels: []byte{0, 0, 255, 255}}})
	})
	t.Run("keeps a picture changed without hot reload", func(t *testing.T) {
		files := files()
		g := loading(t, files, false)
		_, _ = g.assets.Texture("red.png")
		g.step(1)

		touch(files, "red.png", pictureOf(1, 1, color.NRGBA{B: 255, A: 255}))
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Empty(t, g.Frame.Uploads)
	})
	t.Run("creates a texture of its own for a picture changed to another size", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		texture, _ := g.assets.Texture("red.png")
		g.step(1)

		touch(files, "red.png", pictureOf(2, 1, color.NRGBA{B: 255, A: 255}))
		g.Input.Elapsed = time.Second / 2
		g.step(1)
		resized, _ := g.assets.Texture("red.png")

		assert.NotEqual(t, resized.ID, texture.ID)
		assert.Equal(t, g.Frame.Creates, []driver.Create{{Texture: resized.ID, Size: geom.Sz(2, 1)}})
		assert.Equal(t, g.Frame.Uploads, []driver.Upload{{Texture: resized.ID, Pixels: []byte{0, 0, 255, 255, 0, 0, 255, 255}}})
	})
	t.Run("keeps the pixels of a picture that no longer decodes, and warns", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		_, _ = g.assets.Texture("red.png")
		g.step(1)
		logged := warnings(t)

		touch(files, "red.png", []byte("not a picture"))
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Empty(t, g.Frame.Uploads)
		assert.Contains(t, logged.String(), `err.msg="engine: asset not loaded" err.fields.path=red.png`)
	})
	t.Run("keeps the pixels of a picture removed, and warns", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		_, _ = g.assets.Texture("red.png")
		g.step(1)
		logged := warnings(t)

		delete(files, "red.png")
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Empty(t, g.Frame.Uploads)
		assert.Contains(t, logged.String(), `err.fields.path=red.png`)
	})
	t.Run("goes on recording through a picture loaded again", func(t *testing.T) {
		files := files()
		replay := &engine.Replay{}
		g := loadingWith(t, engine.Config{Files: files, HotReload: true, RecordTo: replay})
		_, _ = g.assets.Texture("red.png")
		g.step(2)

		touch(files, "red.png", pictureOf(1, 1, color.NRGBA{B: 255, A: 255}))
		g.Input.Elapsed = time.Second / 2
		g.step(1)
		g.Input.Elapsed = time.Second / 60
		g.step(3)

		assert.Equal(t, recordedTicks(t, replay), 2+4+3)
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			_, _ = services.Assets.Texture("red.png")
		})
	})
}

func TestAssets_Clip(t *testing.T) {
	t.Run("loads the sound of a WAV file", func(t *testing.T) {
		g := loading(t, files(), false)
		clip, err := g.assets.Clip("knock.wav")
		g.services.Audio.Play(clip, audio.Playback{})

		assert.NoError(t, err)
		assert.Equal(t, mixed(g.engine, 4), []float32{0.5, 0.5, -0.25, -0.25})
	})
	t.Run("loads the sound of a QOA file", func(t *testing.T) {
		qoa, err := os.ReadFile("audio/testdata/stereo.qoa")
		assert.NoError(t, err)
		files := fstest.MapFS{"tune.qoa": {Data: qoa}}
		g := loading(t, files, false)
		clip, err := g.assets.Clip("tune.qoa")
		g.services.Audio.Play(clip, audio.Playback{})

		assert.NoError(t, err)
		assert.NotEqual(t, mixed(g.engine, 64), make([]float32, 64))
	})
	t.Run("returns the same clip for the path asked again", func(t *testing.T) {
		g := loading(t, files(), false)
		first, _ := g.assets.Clip("knock.wav")
		second, _ := g.assets.Clip("knock.wav")

		assert.Equal(t, second, first)
	})
	t.Run("returns ErrAssetNotLoaded for a file that is no sound", func(t *testing.T) {
		g := loading(t, files(), false)
		clip, err := g.assets.Clip("red.png")

		assert.Equal(t, clip, audio.Clip(0))
		assert.ErrorIs(t, err, engine.ErrAssetNotLoaded)
		assert.ErrorIs(t, err, audio.ErrNotWAV)
		errorstest.AssertFields(t, err, map[string]any{"path": "red.png"})
	})
	t.Run("returns ErrAssetNotLoaded for a file that does not exist", func(t *testing.T) {
		g := loading(t, files(), false)
		_, err := g.assets.Clip("bell.wav")

		assert.ErrorIs(t, err, engine.ErrAssetNotLoaded)
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("plays a sound changed while the game runs from the next play on", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		clip, _ := g.assets.Clip("knock.wav")

		touch(files, "knock.wav", wavOf(-8192))
		g.Input.Elapsed = time.Second / 2
		g.step(1)
		g.services.Audio.Play(clip, audio.Playback{})

		assert.Equal(t, mixed(g.engine, 4), []float32{-0.25, -0.25, 0, 0})
	})
	t.Run("keeps a sound that no longer decodes, and warns", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		clip, _ := g.assets.Clip("knock.wav")
		logged := warnings(t)

		touch(files, "knock.wav", []byte("RIFF"))
		g.Input.Elapsed = time.Second / 2
		g.step(1)
		g.services.Audio.Play(clip, audio.Playback{})

		assert.Equal(t, mixed(g.engine, 2), []float32{0.5, 0.5})
		assert.Contains(t, logged.String(), `err.msg="engine: asset not loaded" err.fields.path=knock.wav`)
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			_, _ = services.Assets.Clip("knock.wav")
		})
	})
}

func TestAssets_EncodedClip(t *testing.T) {
	stereo, err := os.ReadFile("audio/testdata/stereo.qoa")
	assert.NoError(t, err)
	tune := func() fstest.MapFS {
		files := files()
		touch(files, "tune.qoa", stereo)

		return files
	}

	t.Run("loads the QOA file kept encoded, played as the clip of the file decoded", func(t *testing.T) {
		encoded, decoded := loading(t, tune(), false), loading(t, tune(), false)
		clip, err := encoded.assets.EncodedClip("tune.qoa")
		assert.NoError(t, err)
		whole, _ := decoded.assets.Clip("tune.qoa")

		encoded.services.Audio.Play(clip, audio.Playback{})
		decoded.services.Audio.Play(whole, audio.Playback{})
		assert.Equal(t, mixed(encoded.engine, 20000), mixed(decoded.engine, 20000))
	})
	t.Run("returns another clip than Clip returns for the path", func(t *testing.T) {
		g := loading(t, tune(), false)
		encoded, _ := g.assets.EncodedClip("tune.qoa")
		decoded, _ := g.assets.Clip("tune.qoa")

		assert.NotEqual(t, encoded, decoded)
	})
	t.Run("returns the same clip for the path asked again", func(t *testing.T) {
		g := loading(t, tune(), false)
		first, _ := g.assets.EncodedClip("tune.qoa")
		second, _ := g.assets.EncodedClip("tune.qoa")

		assert.Equal(t, second, first)
	})
	t.Run("returns ErrAssetNotLoaded for a file that is no QOA file", func(t *testing.T) {
		g := loading(t, tune(), false)
		clip, err := g.assets.EncodedClip("knock.wav")

		assert.Equal(t, clip, audio.Clip(0))
		assert.ErrorIs(t, err, engine.ErrAssetNotLoaded)
		assert.ErrorIs(t, err, audio.ErrNotQOA)
		errorstest.AssertFields(t, err, map[string]any{"path": "knock.wav"})
	})
	t.Run("returns ErrAssetNotLoaded for a file that does not exist", func(t *testing.T) {
		g := loading(t, tune(), false)
		_, err := g.assets.EncodedClip("bell.qoa")

		assert.ErrorIs(t, err, engine.ErrAssetNotLoaded)
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("plays a file changed while the game runs from the next play on", func(t *testing.T) {
		mono, err := os.ReadFile("internal/mixer/testdata/mono.qoa")
		assert.NoError(t, err)
		files, changed := tune(), fstest.MapFS{"tune.qoa": {Data: mono}}
		g, fresh := loading(t, files, true), loading(t, changed, false)
		clip, _ := g.assets.EncodedClip("tune.qoa")
		want, _ := fresh.assets.EncodedClip("tune.qoa")

		touch(files, "tune.qoa", mono)
		g.Input.Elapsed = time.Second / 2
		g.step(1)
		g.services.Audio.Play(clip, audio.Playback{})
		fresh.services.Audio.Play(want, audio.Playback{})
		assert.Equal(t, mixed(g.engine, 4000), mixed(fresh.engine, 4000))
	})
	t.Run("keeps a file that no longer decodes, and warns", func(t *testing.T) {
		files := tune()
		g := loading(t, files, true)
		clip, _ := g.assets.EncodedClip("tune.qoa")
		logged := warnings(t)

		touch(files, "tune.qoa", []byte("qoaf"))
		g.Input.Elapsed = time.Second / 2
		g.step(1)
		g.services.Audio.Play(clip, audio.Playback{})

		assert.NotEqual(t, mixed(g.engine, 64), make([]float32, 64))
		assert.Contains(t, logged.String(), `err.msg="engine: asset not loaded" err.fields.path=tune.qoa`)
	})
	t.Run("keeps a file removed, and warns", func(t *testing.T) {
		files := tune()
		g := loading(t, files, true)
		clip, _ := g.assets.EncodedClip("tune.qoa")
		g.step(1)
		logged := warnings(t)

		delete(files, "tune.qoa")
		g.Input.Elapsed = time.Second / 2
		g.step(1)
		g.services.Audio.Play(clip, audio.Playback{})

		assert.NotEqual(t, mixed(g.engine, 64), make([]float32, 64))
		assert.Contains(t, logged.String(), "err.fields.path=tune.qoa")
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			_, _ = services.Assets.EncodedClip("tune.qoa")
		})
	})
}

func TestAssets_Load(t *testing.T) {
	t.Run("returns the handle of the value the decoder makes of the file", func(t *testing.T) {
		g := loading(t, files(), false)
		level, err := g.assets.Load("level.txt", lines)

		assert.NoError(t, err)
		assert.Equal(t, level.Get(g.assets), []string{"#..", "..#"})
	})
	t.Run("gives the decoder the assets and the path to load what the file names", func(t *testing.T) {
		g := loading(t, files(), false)
		sprite, err := g.assets.Load("sprite.txt", spriteOf)
		red, _ := g.assets.Texture("red.png")

		assert.NoError(t, err)
		assert.Equal(t, sprite.Get(g.assets), red)
	})
	t.Run("loads the file again into a value of its own every call", func(t *testing.T) {
		g := loading(t, files(), false)
		first, _ := g.assets.Load("level.txt", lines)
		second, _ := g.assets.Load("level.txt", lines)

		assert.NotEqual(t, first, second)
		first.Get(g.assets)[0] = "changed"
		assert.Equal(t, second.Get(g.assets), []string{"#..", "..#"})
	})
	t.Run("returns ErrAssetNotLoaded caused by the error of the decoder", func(t *testing.T) {
		g := loading(t, files(), false)
		failure := errors.New("level: no rows")
		level, err := g.assets.Load("level.txt", func(*engine.Assets, string, []byte) (int, error) {
			return 0, failure
		})

		assert.Equal(t, level, engine.Asset[int]{})
		assert.ErrorIs(t, err, engine.ErrAssetNotLoaded)
		assert.ErrorIs(t, err, failure)
		errorstest.AssertFields(t, err, map[string]any{"path": "level.txt"})
	})
	t.Run("returns ErrAssetNotLoaded for a file that does not exist", func(t *testing.T) {
		g := loading(t, files(), false)
		_, err := g.assets.Load("castle.txt", lines)

		assert.ErrorIs(t, err, engine.ErrAssetNotLoaded)
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("gives the value of a file changed while the game runs from the next tick", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		level, _ := g.assets.Load("level.txt", lines)
		var seen [][]string
		g.scene.script = script{2: func(*engine.Context) {
			seen = append(seen, level.Get(g.assets))
		}}
		g.step(1)

		touch(files, "level.txt", []byte("###"))
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Equal(t, seen, [][]string{{"###"}})
	})
	t.Run("loads a file changed in a frame that runs no tick at the next that does", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		level, _ := g.assets.Load("level.txt", lines)

		touch(files, "level.txt", []byte("###"))
		g.Input.Elapsed = time.Second/2 - time.Second/240
		g.step(1)
		g.Input.Elapsed = time.Second / 120
		g.step(1)
		assert.Equal(t, level.Get(g.assets), []string{"#..", "..#"})
		g.step(1)
		assert.Equal(t, level.Get(g.assets), []string{"###"})
	})
	t.Run("loads again the values of the file changed alone", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		decoded := 0
		_, _ = g.assets.Load("sprite.txt", func(*engine.Assets, string, []byte) (int, error) {
			decoded++
			return decoded, nil
		})
		level, _ := g.assets.Load("level.txt", lines)

		touch(files, "level.txt", []byte("###"))
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Equal(t, decoded, 1)
		assert.Equal(t, level.Get(g.assets), []string{"###"})
	})
	t.Run("makes the value again with a picture it loaded resized into a texture of its own", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		sprite, _ := g.assets.Load("sprite.txt", spriteOf)
		g.step(2)

		touch(files, "red.png", pictureOf(2, 1, color.NRGBA{B: 255, A: 255}))
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		resized, _ := g.assets.Texture("red.png")
		assert.Equal(t, sprite.Get(g.assets), resized)
	})
	t.Run("keeps the value of a picture it loaded changed in place", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		decoded := 0
		_, _ = g.assets.Load("sprite.txt", func(assets *engine.Assets, path string, data []byte) (draw.Texture, error) {
			decoded++
			return spriteOf(assets, path, data)
		})

		touch(files, "red.png", pictureOf(1, 1, color.NRGBA{B: 255, A: 255}))
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Equal(t, decoded, 1)
	})
	t.Run("keeps the value of a file that the decoder fails on again, and warns", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		level, _ := g.assets.Load("level.txt", lines)
		logged := warnings(t)

		touch(files, "level.txt", []byte{})
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Equal(t, level.Get(g.assets), []string{"#..", "..#"})
		assert.Contains(t, logged.String(), `err.msg="engine: asset not loaded" err.fields.path=level.txt`)
	})
	t.Run("lets go of the textures the value it replaces created", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		canvas, _ := g.assets.Load("level.txt", canvasOf(g.services.Textures))
		replaced := canvas.Get(g.assets)
		g.step(1)

		touch(files, "level.txt", []byte("###"))
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.NotEqual(t, canvas.Get(g.assets), replaced)
		assert.Equal(t, g.Frame.Frees, []draw.TextureID{replaced.ID})
	})
	t.Run("lets go of the textures a decoder that fails again created, keeping the value", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		canvas, _ := g.assets.Load("level.txt", canvasOf(g.services.Textures))
		kept := canvas.Get(g.assets)
		g.step(1)
		warnings(t)

		touch(files, "level.txt", []byte{})
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Equal(t, canvas.Get(g.assets), kept)
		assert.Equal(t, g.Frame.Frees, []draw.TextureID{kept.ID + 1})
	})
	t.Run("keeps a picture its decoder loaded by path, which the value does not own", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		_, _ = g.assets.Load("sprite.txt", spriteOf)
		g.step(1)

		touch(files, "sprite.txt", []byte("red.png"))
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Empty(t, g.Frame.Frees)
	})
	t.Run("keeps the textures of a value its decoder loaded, which are that value's own", func(t *testing.T) {
		files := files()
		g := loading(t, files, true)
		outer, _ := g.assets.Load("sprite.txt", func(assets *engine.Assets, _ string, data []byte) (draw.Texture, error) {
			if _, err := assets.Load("level.txt", canvasOf(g.services.Textures)); err != nil {
				return draw.Texture{}, err
			}

			return g.services.Textures.CreateTarget(geom.Sz(1, 1)), nil
		})
		replaced := outer.Get(g.assets)
		g.step(1)

		touch(files, "sprite.txt", []byte("red.png"))
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Equal(t, g.Frame.Frees, []draw.TextureID{replaced.ID})
	})
	t.Run("records the files of a value with the run, played back from them whatever the files hold", func(t *testing.T) {
		edited := files()
		replay := &engine.Replay{}
		g := loadingWith(t, engine.Config{Files: edited, HotReload: true, RecordTo: replay})
		_, _ = g.assets.Load("level.txt", lines)
		g.step(2)
		touch(edited, "level.txt", []byte("###"))
		g.Input.Elapsed = time.Second / 2
		g.step(1)
		g.Input.Elapsed = time.Second / 60
		g.step(3)

		rebuilt := files()
		touch(rebuilt, "level.txt", []byte("!!!"))
		played := loadingWith(t, engine.Config{Files: rebuilt, PlayFrom: replay})
		level, _ := played.assets.Load("level.txt", lines)
		var seen [][]string
		played.scene.every = func(*engine.Context) {
			seen = append(seen, level.Get(played.assets))
		}
		for played.Step(played.engine, 1) == nil {
		}
		before := []string{"#..", "..#"}
		assert.Equal(t, seen, [][]string{before, before, {"###"}, {"###"}, {"###"}, {"###"}, {"###"}, {"###"}, {"###"}})
	})
	t.Run("loads a file a replay gave again from the file once it changes", func(t *testing.T) {
		edited := files()
		replay := &engine.Replay{}
		recorded := loadingWith(t, engine.Config{Files: edited, HotReload: true, RecordTo: replay})
		_, _ = recorded.assets.Load("level.txt", lines)
		recorded.step(1)
		touch(edited, "level.txt", []byte("###"))
		recorded.Input.Elapsed = time.Second / 2
		recorded.step(1)

		live := files()
		played := loadingWith(t, engine.Config{Files: live, HotReload: true, PlayFrom: replay, Resume: true})
		level, _ := played.assets.Load("level.txt", lines)
		played.step(2)
		assert.Equal(t, level.Get(played.assets), []string{"###"})
		touch(live, "level.txt", []byte("!!!"))
		played.Input.Elapsed = time.Second / 2
		played.step(1)
		assert.Equal(t, level.Get(played.assets), []string{"!!!"})
	})
	t.Run("plays back the last bytes a value was made of before a tick", func(t *testing.T) {
		edited := files()
		replay := &engine.Replay{}
		recorded := loadingWith(t, engine.Config{Files: edited, HotReload: true, RecordTo: replay})
		_, _ = recorded.assets.Load("level.txt", lines)
		touch(edited, "level.txt", []byte("###"))
		recorded.Input.Elapsed = time.Second / 2
		recorded.step(1)

		rebuilt := files()
		touch(rebuilt, "level.txt", []byte("###"))
		played := loadingWith(t, engine.Config{Files: rebuilt, PlayFrom: replay})
		level, _ := played.assets.Load("level.txt", lines)
		played.step(1)
		assert.Equal(t, level.Get(played.assets), []string{"###"})
	})
	t.Run("loads the files a replay gave from the files again once it ends", func(t *testing.T) {
		replay := &engine.Replay{}
		recorded := loadingWith(t, engine.Config{Files: files(), RecordTo: replay})
		_, _ = recorded.assets.Load("level.txt", lines)
		recorded.step(1)

		rebuilt := files()
		touch(rebuilt, "level.txt", []byte("!!!"))
		played := loadingWith(t, engine.Config{Files: rebuilt, HotReload: true, PlayFrom: replay, Resume: true})
		level, _ := played.assets.Load("level.txt", lines)
		played.step(1)
		assert.Equal(t, level.Get(played.assets), []string{"#..", "..#"})
		played.step(2)
		assert.Equal(t, level.Get(played.assets), []string{"!!!"})
	})
	t.Run("goes on recording through a value that fails to load again", func(t *testing.T) {
		files := files()
		replay := &engine.Replay{}
		g := loadingWith(t, engine.Config{Files: files, HotReload: true, RecordTo: replay})
		_, _ = g.assets.Load("level.txt", lines)
		g.step(2)
		warnings(t)

		touch(files, "level.txt", []byte{})
		g.Input.Elapsed = time.Second / 2
		g.step(1)

		assert.Equal(t, recordedTicks(t, replay), 2+4)
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			_, _ = services.Assets.Load("level.txt", lines)
		})
	})
}

func TestAsset_Get(t *testing.T) {
	t.Run("returns the zero value for no asset", func(t *testing.T) {
		g := loading(t, files(), false)

		assert.Equal(t, engine.Asset[[]string]{}.Get(g.assets), []string(nil))
	})
	t.Run("panics for an asset the assets did not load", func(t *testing.T) {
		g := loading(t, files(), false)
		other := loading(t, files(), false)
		level, _ := other.assets.Load("level.txt", lines)

		errorstest.AssertPanicsWith(t, func() {
			level.Get(g.assets)
		}, engine.ErrUnknownAsset, map[string]any{"asset": 1})
	})
	t.Run("panics for an asset of another value", func(t *testing.T) {
		g := loading(t, files(), false)
		other := loading(t, files(), false)
		_, _ = g.assets.Load("level.txt", lines)
		size, _ := other.assets.Load("level.txt", func(_ *engine.Assets, _ string, data []byte) (int, error) {
			return len(data), nil
		})

		errorstest.AssertPanicsWith(t, func() {
			size.Get(g.assets)
		}, engine.ErrUnknownAsset, map[string]any{"asset": 1})
	})
}

// loaded is a game that keeps the services of its setup, and its scene.
type loaded struct {
	*game
	services engine.Services
	assets   *engine.Assets
	scene    *scripted
}

// loading returns the game of the files, its hot reload on or off.
func loading(t *testing.T, files fs.FS, hotReload bool) loaded {
	t.Helper()

	return loadingWith(t, engine.Config{Files: files, HotReload: hotReload})
}

// loadingWith returns the game of the config.
func loadingWith(t *testing.T, config engine.Config) loaded {
	t.Helper()
	l := loaded{scene: &scripted{}}
	e, err := engine.New(config, func(services engine.Services) (engine.Scene, error) {
		l.services = services

		return l.scene, nil
	}, driver.Features{})
	assert.NoError(t, err)
	l.game = &game{Driver: headless.New(), t: t, engine: e}
	l.assets = l.services.Assets

	return l
}

// recordedTicks returns the ticks the replay plays back.
func recordedTicks(t *testing.T, replay *engine.Replay) int {
	t.Helper()
	g := startWith(t, engine.Config{PlayFrom: replay}, &scripted{})
	ticks := 0
	for g.Step(g.engine, 1) == nil {
		ticks++
	}

	return ticks
}

// warnings returns what slog logs until the test ends.
func warnings(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logged bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() {
		slog.SetDefault(previous)
	})

	return &logged
}

// lines decodes the rows of a level, one a line, and fails for a file of none.
func lines(_ *engine.Assets, _ string, data []byte) ([]string, error) {
	if len(data) == 0 {
		return nil, errors.New("level: no rows")
	}

	return strings.Split(string(data), "\n"), nil
}

// spriteOf decodes the texture of the picture the file names, beside it.
func spriteOf(assets *engine.Assets, path string, data []byte) (draw.Texture, error) {
	return assets.Texture(strings.TrimSuffix(path, "sprite.txt") + string(data))
}

// canvasOf returns a decoder that creates a target of the textures for a file of any data but
// none, which it fails on after creating one.
func canvasOf(textures *engine.Textures) func(*engine.Assets, string, []byte) (draw.Texture, error) {
	return func(_ *engine.Assets, _ string, data []byte) (draw.Texture, error) {
		canvas := textures.CreateTarget(geom.Sz(1, 1))
		if len(data) == 0 {
			return draw.Texture{}, errors.New("canvas: no data")
		}

		return canvas, nil
	}
}

// files returns the files of a game, each modified at the start of time.
func files() fstest.MapFS {
	files := fstest.MapFS{}
	touch(files, "red.png", pictureOf(1, 1, color.NRGBA{R: 255, A: 255}))
	touch(files, "knock.wav", wavOf(16384, -8192))
	touch(files, "level.txt", []byte("#..\n..#"))
	touch(files, "sprite.txt", []byte("red.png"))

	return files
}

// touch writes the data to the file at the path, modified a second after it was last.
func touch(files fstest.MapFS, path string, data []byte) {
	modified := time.Unix(0, 0)
	if file, ok := files[path]; ok {
		modified = file.ModTime.Add(time.Second)
	}
	files[path] = &fstest.MapFile{Data: data, ModTime: modified}
}

// pictureOf returns the PNG file of a picture of the size in one color.
func pictureOf(width, height int, fill color.NRGBA) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.SetNRGBA(x, y, fill)
		}
	}

	var file bytes.Buffer
	if err := png.Encode(&file, img); err != nil {
		panic(err)
	}

	return file.Bytes()
}

// wavOf returns the WAV file of the samples, one channel of sixteen bits at the rate of the stream.
func wavOf(samples ...int16) []byte {
	var data []byte
	for _, sample := range samples {
		data = binary.LittleEndian.AppendUint16(data, uint16(sample))
	}

	format := binary.LittleEndian.AppendUint32([]byte("fmt "), 16)
	format = binary.LittleEndian.AppendUint16(format, 1)
	format = binary.LittleEndian.AppendUint16(format, 1)
	format = binary.LittleEndian.AppendUint32(format, driver.SampleRate)
	format = binary.LittleEndian.AppendUint32(format, 2*driver.SampleRate)
	format = binary.LittleEndian.AppendUint16(format, 2)
	format = binary.LittleEndian.AppendUint16(format, 16)

	chunk := binary.LittleEndian.AppendUint32([]byte("data"), uint32(len(data)))
	chunk = append(chunk, data...)

	file := binary.LittleEndian.AppendUint32([]byte("RIFF"), uint32(4+len(format)+len(chunk)))
	file = append(file, "WAVE"...)
	file = append(file, format...)

	return append(file, chunk...)
}
