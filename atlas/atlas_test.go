package atlas_test

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/animation"
	"github.com/gravitton/engine/atlas"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/errors"
	"github.com/gravitton/errors/errorstest"
	geom "github.com/gravitton/geometry"
)

func TestParse(t *testing.T) {
	t.Run("reads the frames of an array, named by their file names", func(t *testing.T) {
		walker := parse(t, "walker.json")

		sprite, ok := walker.Sprite(texture, "walker 2.aseprite")
		assert.True(t, ok)
		assert.Equal(t, sprite.Region, box(32, 0, 16, 16))
	})
	t.Run("reads the frames of an object, named by their keys", func(t *testing.T) {
		props := parse(t, "props.json")

		sprite, ok := props.Sprite(texture, "barrel.png")
		assert.True(t, ok)
		assert.Equal(t, sprite.Region, box(0, 0, 20, 24))
	})
	t.Run("keeps the frames of an object in the order of their keys", func(t *testing.T) {
		parsed, err := atlas.Parse(document(`{"b": `+frame(0, 1)+`, "a": `+frame(1, 1)+`}`, `"frameTags": [{"name": "all", "from": 0, "to": 1}]`))
		assert.NoError(t, err)

		strip, _ := parsed.Strip(texture, "all")
		assert.Equal(t, regions(strip), []geom.Box[int]{box(0, 0, 1, 1), box(1, 0, 1, 1)})
	})
	t.Run("leaves a frame of no name unnamed", func(t *testing.T) {
		parsed, err := atlas.Parse(document(`[`+frame(0, 1)+`, `+frame(1, 1)+`]`, ``))
		assert.NoError(t, err)

		_, ok := parsed.Sprite(texture, "")
		assert.False(t, ok)
	})
	t.Run("reads an image of no size as bounding no frame", func(t *testing.T) {
		parsed, err := atlas.Parse([]byte(`{"frames": [{"filename": "far", "frame": {"x": 900, "y": 900, "w": 4, "h": 4}}]}`))
		assert.NoError(t, err)

		sprite, _ := parsed.Sprite(texture, "far")
		assert.Equal(t, sprite.Region, box(900, 900, 4, 4))
	})
	for _, test := range []struct {
		name     string
		data     []byte
		expected error
		message  string
		fields   map[string]any
	}{
		{"refuses data that is no json", []byte(`{"frames": `), atlas.ErrNotAtlas, "atlas: not an atlas", map[string]any{"reason": "unreadable json"}},
		{"refuses frames neither an object nor an array", []byte(`{"frames": 3}`), atlas.ErrNotAtlas, "atlas: not an atlas", map[string]any{"reason": "unreadable json"}},
		{"refuses a frame of an object that is no frame", []byte(`{"frames": {"a": 3}}`), atlas.ErrNotAtlas, "atlas: not an atlas", map[string]any{"reason": "unreadable json"}},
		{"refuses data of no frame", []byte(`{"frames": []}`), atlas.ErrNotAtlas, "atlas: not an atlas", map[string]any{"reason": "no frame"}},
		{"refuses a rotated frame", []byte(`{"frames": [{"filename": "a", "frame": {"w": 1, "h": 1}, "rotated": true}]}`), atlas.ErrUnsupportedAtlas, "atlas: unsupported atlas", map[string]any{"reason": "rotated frame", "name": "a"}},
		{"refuses a frame trimmed to another size", []byte(`{"frames": [{"filename": "a", "frame": {"w": 1, "h": 1}, "trimmed": true, "spriteSourceSize": {"w": 2, "h": 1}, "sourceSize": {"w": 4, "h": 1}}]}`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "frame trimmed past its picture", "name": "a"}},
		{"refuses a frame trimmed past its picture", []byte(`{"frames": [{"filename": "a", "frame": {"w": 2, "h": 1}, "trimmed": true, "spriteSourceSize": {"x": 3, "w": 2, "h": 1}, "sourceSize": {"w": 4, "h": 1}}]}`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "frame trimmed past its picture", "name": "a"}},
		{"refuses a frame trimmed from a picture of no size", []byte(`{"frames": [{"filename": "a", "frame": {"w": 1, "h": 1}, "trimmed": true, "spriteSourceSize": {"w": 1, "h": 1}}]}`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "frame trimmed past its picture", "name": "a"}},
		{"refuses a frame of no area", []byte(`{"frames": [{"filename": "a", "frame": {"w": 0, "h": 1}}]}`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "frame of no area", "name": "a"}},
		{"refuses a frame of a negative size", []byte(`{"frames": [{"filename": "a", "frame": {"w": 1, "h": -1}}]}`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "frame of no area", "name": "a"}},
		{"refuses a frame before the image", []byte(`{"frames": [{"filename": "a", "frame": {"x": -1, "w": 1, "h": 1}}]}`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "frame past the image", "name": "a"}},
		{"refuses a frame past the image", document(`[{"filename": "a", "frame": {"x": 1, "w": 4, "h": 1}}]`, ``), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "frame past the image", "name": "a"}},
		{"refuses a name given twice", document(`[{"filename": "a", "frame": {"w": 1, "h": 1}}, {"filename": "a", "frame": {"w": 1, "h": 1}}]`, ``), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "name given twice", "name": "a"}},
		{"refuses a slice named as a frame", document(`[{"filename": "a", "frame": {"w": 1, "h": 1}}]`, `"slices": [{"name": "a", "keys": [{"bounds": {"w": 1, "h": 1}}]}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "name given twice", "name": "a"}},
		{"refuses a slice of no key", document(`[`+frame(0, 1)+`]`, `"slices": [{"name": "s", "keys": []}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "slice of no key", "name": "s"}},
		{"refuses a slice past the frames", document(`[`+frame(0, 1)+`]`, `"slices": [{"name": "s", "keys": [{"frame": 1, "bounds": {"w": 1, "h": 1}}]}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "slice past the frames", "name": "s", "frame": 1}},
		{"refuses a slice before the frames", document(`[`+frame(0, 1)+`]`, `"slices": [{"name": "s", "keys": [{"frame": -1, "bounds": {"w": 1, "h": 1}}]}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "slice past the frames", "name": "s", "frame": -1}},
		{"refuses a slice of no area", document(`[`+frame(0, 1)+`]`, `"slices": [{"name": "s", "keys": [{"bounds": {"w": 1}}]}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "slice of no area", "name": "s"}},
		{"refuses a slice past its frame", document(`[`+frame(0, 1)+`]`, `"slices": [{"name": "s", "keys": [{"bounds": {"x": 1, "w": 1, "h": 1}}]}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "slice past its frame", "name": "s"}},
		{"refuses a slice before its frame", document(`[`+frame(0, 1)+`]`, `"slices": [{"name": "s", "keys": [{"bounds": {"y": -1, "w": 1, "h": 1}}]}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "slice past its frame", "name": "s"}},
		{"refuses a tag given twice", document(`[`+frame(0, 1)+`]`, `"frameTags": [{"name": "t"}, {"name": "t"}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "tag given twice", "name": "t"}},
		{"refuses a tag past the frames", document(`[`+frame(0, 1)+`]`, `"frameTags": [{"name": "t", "from": 0, "to": 1}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "tag past the frames", "name": "t", "from": 0, "to": 1}},
		{"refuses a tag before the frames", document(`[`+frame(0, 1)+`]`, `"frameTags": [{"name": "t", "from": -1, "to": 0}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "tag past the frames", "name": "t", "from": -1, "to": 0}},
		{"refuses a tag that ends before it starts", document(`[`+frame(0, 1)+`, `+frame(1, 1)+`]`, `"frameTags": [{"name": "t", "from": 1, "to": 0}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "tag past the frames", "name": "t", "from": 1, "to": 0}},
		{"refuses a tag of an unknown direction", document(`[`+frame(0, 1)+`]`, `"frameTags": [{"name": "t", "direction": "sideways"}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "unknown direction", "name": "t", "direction": "sideways"}},
		{"refuses a negative repeat", document(`[`+frame(0, 1)+`]`, `"frameTags": [{"name": "t", "repeat": "-1"}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "repeat of no count", "name": "t", "repeat": "-1"}},
		{"refuses a repeat of a fraction", document(`[`+frame(0, 1)+`]`, `"frameTags": [{"name": "t", "repeat": 1.5}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "repeat of no count", "name": "t", "repeat": "1.5"}},
		{"refuses a repeat of too many frames", document(`[`+frame(0, 1)+`, `+frame(1, 1)+`]`, `"frameTags": [{"name": "t", "from": 0, "to": 1, "repeat": "32769"}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "repeat of too many frames", "name": "t", "repeat": "32769"}},
		{"refuses a frame of a tag of no duration", document(`[`+frame(0, 1)+`, {"frame": {"x": 1, "w": 1, "h": 1}}]`, `"frameTags": [{"name": "t", "from": 0, "to": 1}]`), atlas.ErrInvalidAtlas, "atlas: invalid atlas", map[string]any{"reason": "frame of no duration", "name": "t", "frame": 1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			parsed, err := atlas.Parse(test.data)

			assert.Equal(t, parsed, atlas.Atlas{})
			assert.ErrorIs(t, err, test.expected)
			assert.Equal(t, err.Error(), test.message)
			errorstest.AssertFields(t, err, test.fields)
		})
	}
}

func FuzzParse(f *testing.F) {
	for _, name := range []string{"walker.json", "props.json"} {
		data, err := os.ReadFile("testdata/" + name)
		assert.NoError(f, err)
		f.Add(data)
	}
	f.Add(document(`{"b": `+frame(0, 1)+`}`, `"frameTags": [{"name": "t", "direction": "pingpong", "repeat": "3"}]`))

	f.Fuzz(func(t *testing.T, data []byte) {
		parsed, err := atlas.Parse(data)
		if err != nil {
			assert.Equal(t, parsed, atlas.Atlas{})
			assert.True(t, errors.Is(err, atlas.ErrNotAtlas) || errors.Is(err, atlas.ErrInvalidAtlas) || errors.Is(err, atlas.ErrUnsupportedAtlas))
		}
	})
}

func TestAtlas_Image(t *testing.T) {
	t.Run("returns the name of the picture", func(t *testing.T) {
		assert.Equal(t, parse(t, "walker.json").Image(), "walker.png")
	})
	t.Run("returns no name for an atlas that gives none", func(t *testing.T) {
		parsed, err := atlas.Parse([]byte(`{"frames": [` + frame(0, 1) + `]}`))
		assert.NoError(t, err)

		assert.Equal(t, parsed.Image(), "")
	})
}

func TestAtlas_Sprite(t *testing.T) {
	walker := parse(t, "walker.json")

	t.Run("returns the region of a frame in the texture", func(t *testing.T) {
		sprite, ok := walker.Sprite(texture, "walker 1.aseprite")

		assert.True(t, ok)
		assert.Equal(t, sprite, draw.Sprite{Texture: texture, Region: box(16, 0, 16, 16)})
	})
	t.Run("returns the region of a slice within the frame of its key", func(t *testing.T) {
		sprite, ok := walker.Sprite(texture, "head")

		assert.True(t, ok)
		assert.Equal(t, sprite, draw.Sprite{Texture: texture, Region: box(20, 0, 8, 6)})
	})
	t.Run("keeps the center of the picture a frame was trimmed from at its origin", func(t *testing.T) {
		sprite, ok := trimmed(t).Sprite(texture, "t")

		assert.True(t, ok)
		assert.Equal(t, sprite, draw.Sprite{Texture: texture, Region: box(0, 0, 2, 1), Origin: geom.Pt(1.0, -1)})
	})
	t.Run("returns the region of a slice of a trimmed frame, its bounds in the picture trimmed", func(t *testing.T) {
		sprite, ok := trimmed(t).Sprite(texture, "s")

		assert.True(t, ok)
		assert.Equal(t, sprite, draw.Sprite{Texture: texture, Region: box(1, 0, 1, 1)})
	})
	t.Run("returns false for a name it does not hold", func(t *testing.T) {
		sprite, ok := walker.Sprite(texture, "forward")

		assert.False(t, ok)
		assert.Equal(t, sprite, draw.Sprite{})
	})
	t.Run("returns false from the zero atlas", func(t *testing.T) {
		_, ok := atlas.Atlas{}.Sprite(texture, "head")

		assert.False(t, ok)
	})
}

func TestAtlas_Strip(t *testing.T) {
	walker := parse(t, "walker.json")

	t.Run("ends each frame at its time from the start of the tag, a tick after the one before at least", func(t *testing.T) {
		strip, ok := walker.Strip(texture, "forward")

		assert.True(t, ok)
		assert.Equal(t, ticks(strip), []int{6, 8, 1, 29})
	})
	t.Run("keeps a tag within a tick of the time of its frames", func(t *testing.T) {
		frames := make([]string, 8)
		for i := range frames {
			frames[i] = frame(i%4, 80)
		}
		parsed, err := atlas.Parse(document(`[`+strings.Join(frames, ", ")+`]`, `"frameTags": [{"name": "walk", "from": 0, "to": 7}]`))
		assert.NoError(t, err)

		strip, _ := parsed.Strip(texture, "walk")
		assert.Equal(t, ticks(strip), []int{5, 5, 4, 5, 5, 5, 5, 4})
	})
	t.Run("shows a frame shorter than a tick for one tick, the tag running past its time", func(t *testing.T) {
		parsed, err := atlas.Parse(document(`[`+frame(0, 1)+`, `+frame(1, 1)+`, `+frame(2, 1)+`]`, `"frameTags": [{"name": "flicker", "from": 0, "to": 2}]`))
		assert.NoError(t, err)

		strip, _ := parsed.Strip(texture, "flicker")
		assert.Equal(t, ticks(strip), []int{1, 1, 1})
	})
	t.Run("draws the frames from the texture", func(t *testing.T) {
		strip, _ := walker.Strip(texture, "forward")

		for _, frame := range strip.Frames {
			assert.Equal(t, frame.Sprite.Texture, texture)
		}
	})
	t.Run("agrees with the sprites of the frames", func(t *testing.T) {
		strip, _ := walker.Strip(texture, "forward")

		for i, frame := range strip.Frames {
			sprite, _ := walker.Sprite(texture, "walker "+strconv.Itoa(i)+".aseprite")
			assert.Equal(t, frame.Sprite, sprite)
		}
	})
	t.Run("keeps the origin of a trimmed frame", func(t *testing.T) {
		sheet := trimmed(t)
		strip, _ := sheet.Strip(texture, "tag")
		sprite, _ := sheet.Sprite(texture, "t")

		assert.Equal(t, strip.Frames[0].Sprite, sprite)
	})
	for _, test := range []struct {
		name   string
		tag    string
		order  []int
		looped bool
	}{
		{"loops forward with no repeat", "forward", []int{0, 1, 2, 3}, true},
		{"loops in reverse", "reverse", []int{3, 2, 1, 0}, true},
		{"loops back and forth, the frames it turns at shown once", "pingpong", []int{0, 1, 2, 3, 2, 1}, true},
		{"loops back and forth from the last frame", "pingpong reverse", []int{3, 2, 1, 0, 1, 2}, true},
		{"plays the times it repeats and stays", "twice", []int{1, 2, 1, 2}, false},
		{"plays a turn back and forth as one repeat", "bounce", []int{0, 1, 0, 1, 0}, false},
		{"loops a single frame back and forth as itself", "still", []int{3}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			strip, _ := walker.Strip(texture, test.tag)

			assert.Equal(t, columns(strip), test.order)
			assert.Equal(t, strip.Loop, test.looped)
		})
	}
	t.Run("plays a repeat of one once", func(t *testing.T) {
		parsed, err := atlas.Parse(document(`[`+frame(0, 1)+`, `+frame(1, 1)+`]`, `"frameTags": [{"name": "t", "from": 0, "to": 1, "direction": "pingpong", "repeat": 1}]`))
		assert.NoError(t, err)

		strip, _ := parsed.Strip(texture, "t")
		assert.Equal(t, regions(strip), []geom.Box[int]{box(0, 0, 1, 1), box(1, 0, 1, 1)})
		assert.False(t, strip.Loop)
	})
	t.Run("returns a strip the animations take", func(t *testing.T) {
		var animations animation.Animations
		strip, _ := walker.Strip(texture, "pingpong")
		played := animations.Add(strip)

		assert.Equal(t, animations.Sprite(animation.Player{Animation: played, Ticks: 6}), strip.Frames[1].Sprite)
	})
	t.Run("returns a strip of its own every call", func(t *testing.T) {
		first, _ := walker.Strip(texture, "forward")
		first.Frames[0].Ticks = 99
		second, _ := walker.Strip(texture, "forward")

		assert.Equal(t, second.Frames[0].Ticks, 6)
	})
	t.Run("returns false for a tag it does not hold", func(t *testing.T) {
		strip, ok := walker.Strip(texture, "head")

		assert.False(t, ok)
		assert.Equal(t, strip, animation.Strip{})
	})
}

func parse(t *testing.T, name string) atlas.Atlas {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	assert.NoError(t, err)
	parsed, err := atlas.Parse(data)
	assert.NoError(t, err)

	return parsed
}

func trimmed(t *testing.T) atlas.Atlas {
	t.Helper()
	parsed, err := atlas.Parse(document(`[{"filename": "t", "frame": {"w": 2, "h": 1}, "trimmed": true, "spriteSourceSize": {"y": 2, "w": 2, "h": 1}, "sourceSize": {"w": 4, "h": 3}, "duration": 100}]`, `"slices": [{"name": "s", "keys": [{"bounds": {"x": 1, "y": 2, "w": 1, "h": 1}}]}], "frameTags": [{"name": "tag"}]`))
	assert.NoError(t, err)

	return parsed
}

func document(frames, meta string) []byte {
	if meta != "" {
		meta = ", " + meta
	}

	return []byte(`{"frames": ` + frames + `, "meta": {"image": "sheet.png", "size": {"w": 4, "h": 1}` + meta + `}}`)
}

func frame(x, duration int) string {
	return `{"frame": {"x": ` + strconv.Itoa(x) + `, "y": 0, "w": 1, "h": 1}, "duration": ` + strconv.Itoa(duration) + `}`
}

func box(x, y, width, height int) geom.Box[int] {
	return geom.BoxFromMin(geom.Pt(x, y), geom.Sz(width, height))
}

func regions(strip animation.Strip) []geom.Box[int] {
	regions := make([]geom.Box[int], len(strip.Frames))
	for i, frame := range strip.Frames {
		regions[i] = frame.Sprite.Region
	}

	return regions
}

func ticks(strip animation.Strip) []int {
	ticks := make([]int, len(strip.Frames))
	for i, frame := range strip.Frames {
		ticks[i] = frame.Ticks
	}

	return ticks
}

func columns(strip animation.Strip) []int {
	columns := make([]int, len(strip.Frames))
	for i, frame := range strip.Frames {
		columns[i] = frame.Sprite.Region.Min.X / 16
	}

	return columns
}

var texture = draw.Texture{ID: 3, Size: geom.Sz(64, 16)}
