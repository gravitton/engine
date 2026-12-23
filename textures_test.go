package engine_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/errors/errorstest"
	geom "github.com/gravitton/geometry"
)

func TestTextures_CreateFromImage(t *testing.T) {
	t.Run("returns textures of the size of their images, numbered from one", func(t *testing.T) {
		var textures []draw.Texture
		created(t, func(services engine.Services) {
			textures = append(textures, services.Textures.CreateFromImage(picture(2, 1)))
			textures = append(textures, services.Textures.CreateFromImage(picture(3, 4)))
		})

		assert.Equal(t, textures, []draw.Texture{{ID: 1, Size: geom.Sz(2, 1)}, {ID: 2, Size: geom.Sz(3, 4)}})
	})
	t.Run("creates the texture in the first frame", func(t *testing.T) {
		d := created(t, func(services engine.Services) {
			services.Textures.CreateFromImage(picture(2, 1))
		})

		assert.Equal(t, d.Frame.Creates, []driver.Create{{Texture: 1, Size: geom.Sz(2, 1)}})
	})
	t.Run("uploads the pixels premultiplied, row by row", func(t *testing.T) {
		d := created(t, func(services engine.Services) {
			services.Textures.CreateFromImage(picture(2, 1))
		})

		assert.Equal(t, d.Frame.Uploads, []driver.Upload{{Texture: 1, Pixels: []byte{32, 0, 0, 64, 0, 255, 0, 255}}})
	})
	t.Run("reads the image from the corner of its bounds", func(t *testing.T) {
		d := created(t, func(services engine.Services) {
			services.Textures.CreateFromImage(picture(2, 1).SubImage(image.Rect(1, 0, 2, 1)))
		})

		assert.Equal(t, d.Frame.Uploads[0].Pixels, []byte{0, 255, 0, 255})
	})
	t.Run("creates the texture once", func(t *testing.T) {
		d := created(t, func(services engine.Services) {
			services.Textures.CreateFromImage(picture(2, 1))
		})
		assert.NoError(t, d.Step(d.engine, 1))

		assert.Empty(t, d.Frame.Creates)
		assert.Empty(t, d.Frame.Uploads)
	})
	t.Run("creates the texture asked between two ticks in the next frame", func(t *testing.T) {
		var services engine.Services
		e, err := engine.New(engine.Config{}, func(s engine.Services) (engine.Scene, error) {
			services = s

			return &scripted{}, nil
		}, driver.Features{})
		assert.NoError(t, err)
		d := headless.New()
		d.Input.Elapsed = tick
		assert.NoError(t, d.Step(e, 1))

		services.Textures.CreateFromImage(picture(2, 1))
		assert.NoError(t, d.Step(e, 1))
		assert.Equal(t, d.Frame.Creates, []driver.Create{{Texture: 1, Size: geom.Sz(2, 1)}})
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			services.Textures.CreateFromImage(picture(2, 1))
		})
	})
	t.Run("returns the zero texture for an empty image, creating nothing", func(t *testing.T) {
		var texture draw.Texture
		d := created(t, func(services engine.Services) {
			texture = services.Textures.CreateFromImage(image.NewNRGBA(image.Rect(0, 0, 0, 3)))
		})

		assert.Equal(t, texture, draw.Texture{})
		assert.Empty(t, d.Frame.Creates)
		assert.Empty(t, d.Frame.Uploads)
	})
}

func TestTextures_Bake(t *testing.T) {
	baking := func(t *testing.T) (creating, *[]float64) {
		var scales []float64
		d := created(t, func(services engine.Services) {
			services.Textures.Bake(func(scale float64) {
				scales = append(scales, scale)
				services.Textures.CreateFromImage(picture(int(scale), 1))
			})
			assert.Empty(t, scales)
		})

		return d, &scales
	}

	t.Run("bakes for the display before the first frame is drawn, once for each scale", func(t *testing.T) {
		d, scales := baking(t)

		assert.Equal(t, *scales, []float64{1})
		assert.Equal(t, d.Frame.Creates, []driver.Create{{Texture: 1, Size: geom.Sz(1, 1)}})
		assert.NoError(t, d.Step(d.engine, 2))
		assert.Equal(t, *scales, []float64{1})
	})
	t.Run("bakes again at another scale, letting go of what it baked before", func(t *testing.T) {
		d, scales := baking(t)

		d.Input.Scale = 2
		assert.NoError(t, d.Step(d.engine, 1))
		assert.Equal(t, *scales, []float64{1, 2})
		assert.Equal(t, d.Frame.Creates, []driver.Create{{Texture: 2, Size: geom.Sz(2, 1)}})
		assert.Equal(t, d.Frame.Frees, []draw.TextureID{1})
	})
	t.Run("bakes at once where a frame was drawn", func(t *testing.T) {
		var textures *engine.Textures
		created(t, func(services engine.Services) {
			textures = services.Textures
		})

		baked := 0.0
		textures.Bake(func(scale float64) {
			baked = scale
		})
		assert.Equal(t, baked, 1.0)
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			services.Textures.Bake(func(float64) {})
		})
	})
}

func TestTextures_CreateTarget(t *testing.T) {
	t.Run("returns targets of the size, numbered with the other textures", func(t *testing.T) {
		var textures []draw.Texture
		created(t, func(services engine.Services) {
			textures = append(textures, services.Textures.CreateFromImage(picture(2, 1)))
			textures = append(textures, services.Textures.CreateTarget(geom.Sz(16, 8)))
		})

		assert.Equal(t, textures, []draw.Texture{{ID: 1, Size: geom.Sz(2, 1)}, {ID: 2, Size: geom.Sz(16, 8), Target: true}})
	})
	t.Run("creates the target in the first frame, uploading nothing", func(t *testing.T) {
		d := created(t, func(services engine.Services) {
			services.Textures.CreateTarget(geom.Sz(16, 8))
		})

		assert.Equal(t, d.Frame.Creates, []driver.Create{{Texture: 1, Size: geom.Sz(16, 8), Target: true}})
		assert.Empty(t, d.Frame.Uploads)
	})
	for _, row := range []struct {
		name string
		size geom.Size[int]
	}{
		{"panics for no width", geom.Sz(0, 8)},
		{"panics for no height", geom.Sz(16, 0)},
		{"panics for a negative width", geom.Sz(-16, 8)},
	} {
		t.Run(row.name, func(t *testing.T) {
			errorstest.AssertPanicsWith(t, func() {
				var textures engine.Textures
				textures.CreateTarget(row.size)
			}, engine.ErrEmptyTarget, map[string]any{"size": row.size})
		})
	}
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		assertRefusedInTick(t, func(services engine.Services) {
			services.Textures.CreateTarget(geom.Sz(16, 8))
		})
	})
}

// assertRefusedInTick asserts that what ask does with the services of a game panics with
// ErrInTick asked from the scene's first tick.
func assertRefusedInTick(t *testing.T, ask func(services engine.Services)) {
	t.Helper()
	e, err := engine.New(engine.Config{Files: files()}, func(services engine.Services) (engine.Scene, error) {
		return &scripted{script: script{1: func(*engine.Context) {
			ask(services)
		}}}, nil
	}, driver.Features{})
	assert.NoError(t, err)
	d := headless.New()
	d.Input.Elapsed = tick

	assert.PanicsWith(t, func() {
		_ = d.Step(e, 1)
	}, engine.ErrInTick)
}

// creating is a headless driver that has run the first frame of an engine.
type creating struct {
	*headless.Driver
	engine *engine.Engine
}

// created returns the driver that has run the first frame of the engine whose setup does what
// create does with the services.
func created(t *testing.T, create func(services engine.Services)) creating {
	t.Helper()
	e, err := engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		create(services)

		return &scripted{}, nil
	}, driver.Features{})
	assert.NoError(t, err)
	d := headless.New()
	assert.NoError(t, d.Step(e, 1))

	return creating{Driver: d, engine: e}
}

// picture returns an image of the size, its first pixel a faint red and the others opaque green.
func picture(width, height int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.SetNRGBA(x, y, color.NRGBA{G: 255, A: 255})
		}
	}
	img.SetNRGBA(0, 0, faint.NRGBA())

	return img
}
