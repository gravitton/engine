package demo_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

var (
	_ demo.Encoder = demo.Screenshot{}
	_ demo.Encoder = (*demo.Animation)(nil)
)

func TestSkip(t *testing.T) {
	t.Run("skips the test where the variable is not set", func(t *testing.T) {
		t.Setenv(demo.Variable, "")
		failing := &failures{TB: t}

		demo.Skip(failing)
		assert.Equal(t, failing.messages, []string{"demo: set DEMO to write the pictures"})
	})
	t.Run("runs the test where the variable is set", func(t *testing.T) {
		t.Setenv(demo.Variable, "1")
		failing := &failures{TB: t}

		demo.Skip(failing)
		assert.Empty(t, failing.messages)
	})
}

func TestWrite(t *testing.T) {
	t.Run("writes the picture to the file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "screenshot.png")
		g, _ := start(t, false)

		demo.Write(t, path, demo.ScreenshotFromGame(g))
		picture, err := os.ReadFile(path)
		assert.NoError(t, err)
		assert.Equal(t, decodePNG(t, picture).At(0, 0), color.Color(color.RGBA{R: 10, G: 20, B: 30, A: 255}))
	})
	t.Run("fails the test where the picture cannot be encoded, writing nothing", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "screenshot.png")
		g, _ := start(t, true)
		g.Step(2)
		failing := &failures{TB: t}

		demo.Write(failing, path, demo.ScreenshotFromGame(g))
		assert.Equal(t, failing.messages, []string{fmt.Sprintf("%s: demo: the game ended before it was captured", path)})
		_, err := os.Stat(path)
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("fails the test where the file cannot be written", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing", "screenshot.png")
		g, _ := start(t, false)
		failing := &failures{TB: t}

		demo.Write(failing, path, demo.ScreenshotFromGame(g))
		assert.Length(t, failing.messages, 1)
	})
}

func TestScreenshot_Encode(t *testing.T) {
	t.Run("writes the next frame as a PNG", func(t *testing.T) {
		g, _ := start(t, false)
		g.Step(3)

		picture := encode(t, demo.ScreenshotFromGame(g))
		decoded := decodePNG(t, picture)
		assert.Equal(t, decoded.Bounds(), image.Rect(0, 0, 32, 24))
		assert.Equal(t, decoded.At(12, 4), color.Color(color.RGBA{R: 255, G: 255, B: 255, A: 255}))
		assert.Equal(t, decoded.At(4, 4), color.Color(color.RGBA{R: 10, G: 20, B: 30, A: 255}))
	})
	t.Run("returns ErrEnded for a game that ended", func(t *testing.T) {
		g, _ := start(t, true)
		g.Step(2)

		assert.ErrorIs(t, demo.ScreenshotFromGame(g).Encode(&bytes.Buffer{}), demo.ErrEnded)
	})
}

func TestAnimation_Step(t *testing.T) {
	t.Run("runs the frames, keeping every other one", func(t *testing.T) {
		g, s := start(t, false)
		a := demo.NewAnimation(g)

		a.Step(5)
		assert.Equal(t, s.ticks, 5)
		assert.Length(t, decodeGIF(t, encode(t, a)).Image, 2)
	})
	t.Run("keeps no frame of a game that ended", func(t *testing.T) {
		g, _ := start(t, true)
		a := demo.NewAnimation(g)

		a.Step(4)
		assert.ErrorIs(t, a.Encode(&bytes.Buffer{}), demo.ErrEnded)
	})
}

func TestAnimation_Glide(t *testing.T) {
	g, s := start(t, false)
	g.Input.Cursor = geom.Pt(2.0, 2.0)

	demo.NewAnimation(g).Glide(geom.Pt(8.0, 6.0), 2)
	assert.Equal(t, s.cursors, []geom.Point[float64]{geom.Pt(5.0, 4.0), geom.Pt(8.0, 6.0)})
}

func TestAnimation_Press(t *testing.T) {
	g, s := start(t, false)

	demo.NewAnimation(g).Press(input.KeySpace)
	assert.Equal(t, s.held, 1)
	assert.Equal(t, s.ticks, 2)
}

func TestAnimation_Hold(t *testing.T) {
	g, s := start(t, false)

	demo.NewAnimation(g).Hold(input.KeySpace, 3)
	assert.Equal(t, s.held, 3)
	assert.Equal(t, s.ticks, 4)
}

func TestAnimation_Click(t *testing.T) {
	g, s := start(t, false)

	demo.NewAnimation(g).Click(input.MouseButtonLeft, geom.Pt(4.0, 2.0))
	assert.Equal(t, s.holding, []geom.Point[float64]{geom.Pt(4.0, 2.0)})
	assert.Equal(t, s.ticks, 2)
}

func TestAnimation_Drag(t *testing.T) {
	g, s := start(t, false)

	demo.NewAnimation(g).Drag(input.MouseButtonLeft, geom.Pt(4.0, 0.0), 2)
	assert.Equal(t, s.holding, []geom.Point[float64]{geom.Pt(2.0, 0.0), geom.Pt(4.0, 0.0)})
	assert.Equal(t, s.ticks, 3)
}

func TestAnimation_Scroll(t *testing.T) {
	g, s := start(t, false)
	a := demo.NewAnimation(g)

	a.Scroll(2)
	a.Step(1)
	assert.Equal(t, s.wheel, []float64{2, 0})
}

func TestAnimation_Encode(t *testing.T) {
	t.Run("writes the whole first frame and the part of each after it that changed", func(t *testing.T) {
		g, _ := start(t, false)
		a := demo.NewAnimation(g)
		a.Step(4)

		animation := decodeGIF(t, encode(t, a))
		assert.Equal(t, animation.Image[0].Bounds(), image.Rect(0, 0, 32, 24))
		assert.Equal(t, animation.Image[1].Bounds(), image.Rect(8, 2, 14, 6))
		assert.Equal(t, animation.Disposal, []byte{gif.DisposalNone, gif.DisposalNone})
		assert.Equal(t, animation.LoopCount, 0)
	})
	t.Run("leaves a pixel the frame before shows unchanged transparent", func(t *testing.T) {
		g, _ := start(t, false)
		a := demo.NewAnimation(g)
		a.Step(4)

		frame := decodeGIF(t, encode(t, a)).Image[1]
		assert.Equal(t, frame.At(11, 3), color.Color(color.RGBA{}))
		assert.Equal(t, frame.At(13, 3), color.Color(color.RGBA{R: 255, G: 255, B: 255, A: 255}))
	})
	t.Run("draws a pixel nothing is drawn on black in a scene that does not clear", func(t *testing.T) {
		g, s := start(t, false)
		s.dark = true
		a := demo.NewAnimation(g)
		a.Step(4)

		frame := decodeGIF(t, encode(t, a)).Image[1]
		assert.Equal(t, frame.At(9, 4), color.Color(color.RGBA{A: 255}))
		assert.Equal(t, frame.At(11, 4), color.Color(color.RGBA{}))
	})
	t.Run("shows each frame for as long as its frames of the game last, rounded so they add up", func(t *testing.T) {
		g, _ := start(t, false)
		a := demo.NewAnimation(g)
		a.Step(6)

		assert.Equal(t, decodeGIF(t, encode(t, a)).Delay, []int{3, 4, 3})
	})
	t.Run("shows a frame equal to the one before longer in its place", func(t *testing.T) {
		g, s := start(t, false)
		s.still = true
		a := demo.NewAnimation(g)
		a.Step(6)

		animation := decodeGIF(t, encode(t, a))
		assert.Length(t, animation.Image, 1)
		assert.Equal(t, animation.Delay, []int{10})
	})
	t.Run("draws in the colors the animation shows", func(t *testing.T) {
		g, _ := start(t, false)
		a := demo.NewAnimation(g)
		a.Step(2)

		frame := decodeGIF(t, encode(t, a)).Image[0]
		assert.Equal(t, frame.At(0, 0), color.Color(color.RGBA{R: 10, G: 20, B: 30, A: 255}))
		assert.Equal(t, frame.At(8, 4), color.Color(color.RGBA{R: 255, G: 255, B: 255, A: 255}))
	})
	t.Run("keeps the most shown of more colors than a GIF holds", func(t *testing.T) {
		g, s := start(t, false)
		s.colors = 300
		a := demo.NewAnimation(g)
		a.Step(2)

		frame := decodeGIF(t, encode(t, a)).Image[0]
		assert.Equal(t, frame.At(0, 0), color.Color(color.RGBA{R: 10, G: 20, B: 30, A: 255}))
		assert.Equal(t, frame.At(8, 4), color.Color(color.RGBA{R: 255, G: 255, B: 255, A: 255}))
		assert.Equal(t, frame.At(8, 18), color.Color(color.RGBA{R: 208, B: 99, A: 255}))
		assert.NotEqual(t, frame.At(15, 20), color.Color(color.RGBA{R: 255, B: 99, A: 255}))
	})
}

func encode(t *testing.T, picture demo.Encoder) []byte {
	t.Helper()
	var buffer bytes.Buffer
	assert.NoError(t, picture.Encode(&buffer))

	return buffer.Bytes()
}

func decodePNG(t *testing.T, picture []byte) image.Image {
	t.Helper()
	decoded, err := png.Decode(bytes.NewReader(picture))
	assert.NoError(t, err)

	return decoded
}

func decodeGIF(t *testing.T, picture []byte) *gif.GIF {
	t.Helper()
	decoded, err := gif.DecodeAll(bytes.NewReader(picture))
	assert.NoError(t, err)

	return decoded
}

func start(t *testing.T, quits bool) (*enginetest.Game, *box) {
	s := &box{quits: quits}
	g := enginetest.Start(t, engine.Config{Size: geom.Sz(32, 24)}, func(engine.Services) (engine.Scene, error) {
		return s, nil
	})

	return g, s
}

// box is a scene of a white box moving right a pixel a tick, unless still, over a clear, unless
// dark, and a row of pixels of the count of colors below it, noting the input of its ticks, and
// popped by its second tick where it quits.
type box struct {
	quits   bool
	still   bool
	dark    bool
	colors  int
	ticks   int
	cursors []geom.Point[float64]
	held    int
	holding []geom.Point[float64]
	wheel   []float64
}

func (b *box) Tick(context *engine.Context) {
	b.ticks++
	keys, mouse := context.Input.Keys, context.Input.Mouse
	b.cursors = append(b.cursors, mouse.Cursor)
	if keys.Held.Contains(input.KeySpace) {
		b.held++
	}
	if mouse.Buttons.Held.Contains(input.MouseButtonLeft) {
		b.holding = append(b.holding, mouse.Cursor)
	}
	b.wheel = append(b.wheel, mouse.Wheel.Y)
	if b.quits && b.ticks == 2 {
		context.Scenes.Pop()
	}
}

func (b *box) Draw(screen *engine.Screen, _ float64) {
	if !b.dark {
		screen.Clear(draw.RGB(10, 20, 30))
	}
	x := 8.0
	if !b.still {
		x += float64(b.ticks)
	}
	screen.Sprite(draw.SolidSprite(geom.Sz(4, 4)), geom.TranslationMatrix(x, 4), draw.Style{})
	for i := range b.colors {
		screen.Sprite(draw.SolidSprite(geom.Sz(1, 1)), geom.TranslationMatrix(float64(i%20)+0.5, float64(8+i/20)+0.5), draw.Style{Tint: draw.RGB(uint8(i), uint8(i/256), 99)})
	}
}

// failures is a test that notes the messages it is failed or skipped with and goes on.
type failures struct {
	testing.TB
	messages []string
}

func (f *failures) Helper() {}

func (f *failures) Fatal(args ...any) {
	f.messages = append(f.messages, fmt.Sprint(args...))
}

func (f *failures) Fatalf(format string, args ...any) {
	f.messages = append(f.messages, fmt.Sprintf(format, args...))
}

func (f *failures) Skipf(format string, args ...any) {
	f.messages = append(f.messages, fmt.Sprintf(format, args...))
}
