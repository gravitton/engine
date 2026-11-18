package render_test

import (
	"image/color"
	"math/rand/v2"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/internal/render"
	geom "github.com/gravitton/geometry"
)

var (
	dark               = color.NRGBA{R: 24, G: 24, B: 40, A: 255}
	darkPremultiplied  = color.RGBA{R: 24, G: 24, B: 40, A: 255}
	faint              = color.NRGBA{R: 128, A: 64}
	faintPremultiplied = color.RGBA{R: 32, A: 64}
	white              = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	unit               = draw.SolidSprite(geom.Sz(1, 1))
	sheet              = draw.Texture{ID: 1, Size: geom.Sz(16, 16)}
	other              = draw.Texture{ID: 2, Size: geom.Sz(8, 8)}
)

func TestRenderer_Flush(t *testing.T) {
	t.Run("appends to what the frame holds", func(t *testing.T) {
		var renderer render.Renderer
		frame := driver.Frame{Clears: []driver.Clear{{Color: darkPremultiplied}}}
		renderer.Flush([]color.NRGBA{faint}, nil, &frame)

		assert.Equal(t, frame.Clears, []driver.Clear{{Color: darkPremultiplied}, {Color: faintPremultiplied}})
	})
	t.Run("keeps the clears in order, premultiplied", func(t *testing.T) {
		frame := flushed([]color.NRGBA{dark, faint})

		assert.Equal(t, frame.Clears, []driver.Clear{{Color: darkPremultiplied}, {Color: faintPremultiplied}})
	})
	t.Run("premultiplies as the standard model does", func(t *testing.T) {
		for a := 0; a < 256; a += 15 {
			for v := 0; v < 256; v += 15 {
				c := color.NRGBA{R: uint8(v), G: uint8(255 - v), B: uint8(v / 2), A: uint8(a)}

				assert.Equal(t, flushed([]color.NRGBA{c}).Clears[0].Color, color.RGBAModel.Convert(c).(color.RGBA))
			}
		}
	})
	t.Run("sorts the sprites by order", func(t *testing.T) {
		frame := flushed(nil,
			draw.Command{Sprite: unit, Transform: at(0), Style: draw.Style{Order: 2}},
			draw.Command{Sprite: unit, Transform: at(1), Style: draw.Style{Order: -1}},
			draw.Command{Sprite: unit, Transform: at(2), Style: draw.Style{Order: 0}},
		)

		assert.Equal(t, origins(frame), []float32{1, 2, 0})
	})
	t.Run("sorts the sprites by layer before order", func(t *testing.T) {
		frame := flushed(nil,
			draw.Command{Sprite: unit, Transform: at(0), Style: draw.Style{Order: 9}},
			draw.Command{Sprite: unit, Transform: at(1), Style: draw.Style{Order: -9}, Layer: 1},
		)

		assert.Equal(t, origins(frame), []float32{0, 1})
	})
	t.Run("keeps the order given within an order", func(t *testing.T) {
		var commands []draw.Command
		for x := range 5 {
			commands = append(commands, draw.Command{Sprite: unit, Transform: at(float32(x)), Style: draw.Style{Order: 1}})
		}

		assert.Equal(t, origins(flushed(nil, commands...)), []float32{0, 1, 2, 3, 4})
	})
	t.Run("centres the corners on the origin, clockwise from the top-left", func(t *testing.T) {
		transform := geom.IdentityMatrix[float32]().Translate(10, 20).Scale(2, 3)
		frame := flushed(nil, draw.Command{Sprite: draw.SolidSprite(geom.Sz(4, 5)), Transform: transform})

		assert.Equal(t, positions(frame), []geom.Point[float32]{
			geom.Pt[float32](6, 12.5), geom.Pt[float32](14, 12.5), geom.Pt[float32](14, 27.5), geom.Pt[float32](6, 27.5),
		})
	})
	t.Run("spans the size of the region wherever it starts", func(t *testing.T) {
		region := draw.Sprite{Region: geom.BoxFromSize(geom.Sz(4, 5)).Translate(geom.Vec(7, 7))}
		frame := flushed(nil, draw.Command{Sprite: region, Transform: geom.IdentityMatrix[float32]()})

		assert.Equal(t, positions(frame)[2], geom.Pt[float32](2, 2.5))
	})
	t.Run("gives every corner the texel of the region at it", func(t *testing.T) {
		region := draw.Sprite{Texture: sheet, Region: geom.BoxFromMin(geom.Pt(4, 8), geom.Sz(4, 2))}
		frame := flushed(nil, draw.Command{Sprite: region, Transform: at(0)})

		assert.Equal(t, texels(frame), []geom.Point[float32]{
			geom.Pt[float32](4, 8), geom.Pt[float32](8, 8), geom.Pt[float32](8, 10), geom.Pt[float32](4, 10),
		})
	})
	t.Run("colors every corner with the tint, premultiplied", func(t *testing.T) {
		frame := flushed(nil, draw.Command{Sprite: unit, Transform: at(0), Style: draw.Style{Tint: draw.NRGBA(128, 0, 0, 64)}})

		assert.Equal(t, colors(frame), []color.RGBA{faintPremultiplied, faintPremultiplied, faintPremultiplied, faintPremultiplied})
	})
	t.Run("draws white untinted", func(t *testing.T) {
		frame := flushed(nil, draw.Command{Sprite: unit, Transform: at(0)})

		assert.Equal(t, colors(frame), []color.RGBA{white, white, white, white})
	})
	t.Run("runs the sprites in one draw of two triangles each", func(t *testing.T) {
		frame := flushed(nil, draw.Command{Sprite: unit, Transform: at(0)}, draw.Command{Sprite: unit, Transform: at(1)})

		assert.Equal(t, frame.Draws, []driver.Draw{{Vertices: driver.Span{Count: 8}, Indices: driver.Span{Count: 12}}})
		assert.Equal(t, frame.Indices, []uint16{0, 1, 2, 0, 2, 3, 4, 5, 6, 4, 6, 7})
	})
	t.Run("runs the sprites of one texture in one draw of it", func(t *testing.T) {
		frame := flushed(nil, draw.Command{Sprite: sheet.Sprite(), Transform: at(0)}, draw.Command{Sprite: sheet.Sprite(), Transform: at(1)})

		assert.Equal(t, frame.Draws, []driver.Draw{{Texture: 1, Vertices: driver.Span{Count: 8}, Indices: driver.Span{Count: 12}}})
	})
	t.Run("starts a draw where the texture changes, keeping the order", func(t *testing.T) {
		frame := flushed(nil,
			draw.Command{Sprite: sheet.Sprite(), Transform: at(0)},
			draw.Command{Sprite: other.Sprite(), Transform: at(1)},
			draw.Command{Sprite: sheet.Sprite(), Transform: at(2)},
		)

		assert.Equal(t, frame.Draws, []driver.Draw{
			{Texture: 1, Vertices: driver.Span{Count: 4}, Indices: driver.Span{Count: 6}},
			{Texture: 2, Vertices: driver.Span{First: 4, Count: 4}, Indices: driver.Span{First: 6, Count: 6}},
			{Texture: 1, Vertices: driver.Span{First: 8, Count: 4}, Indices: driver.Span{First: 12, Count: 6}},
		})
	})
	t.Run("starts a draw where the vertices of one are full", func(t *testing.T) {
		commands := make([]draw.Command, 1<<14+1)
		for i := range commands {
			commands[i] = draw.Command{Sprite: unit, Transform: at(0)}
		}
		frame := flushed(nil, commands...)

		assert.Equal(t, frame.Draws, []driver.Draw{
			{Vertices: driver.Span{Count: 1 << 16}, Indices: driver.Span{Count: 6 << 14}},
			{Vertices: driver.Span{First: 1 << 16, Count: 4}, Indices: driver.Span{First: 6 << 14, Count: 6}},
		})
		assert.Equal(t, frame.Indices[len(frame.Indices)-6:], []uint16{0, 1, 2, 0, 2, 3})
	})
	t.Run("leaves the frame empty for nothing", func(t *testing.T) {
		assert.Equal(t, flushed(nil), driver.Frame{})
	})
	t.Run("allocates nothing once the frame has room", func(t *testing.T) {
		var renderer render.Renderer
		var frame driver.Frame
		clears := []color.NRGBA{dark}
		commands := []draw.Command{
			{Sprite: unit, Transform: at(0), Style: draw.Style{Order: 1}},
			{Sprite: unit, Transform: at(1)},
		}
		flush := func() {
			frame.Reset()
			renderer.Flush(clears, commands, &frame)
		}
		flush()

		assert.Equal(t, testing.AllocsPerRun(100, flush), 0.0)
	})
}

func BenchmarkRenderer_Flush(b *testing.B) {
	for _, c := range []struct {
		name   string
		orders int32
	}{{"one order", 1}, {"many orders", 1 << 20}} {
		b.Run(c.name, func(b *testing.B) {
			random := rand.New(rand.NewPCG(1, 2))
			commands := make([]draw.Command, 10000)
			for i := range commands {
				commands[i] = draw.Command{
					Sprite:    unit,
					Transform: geom.TranslationMatrix(float32(i), 0),
					Style:     draw.Style{Order: random.Int32N(c.orders)},
					Layer:     uint32(random.IntN(4)),
				}
			}
			var renderer render.Renderer
			var frame driver.Frame
			for b.Loop() {
				frame.Reset()
				renderer.Flush(nil, commands, &frame)
			}
		})
	}
}

// flushed returns the frame a renderer flushes the clears and commands into.
func flushed(clears []color.NRGBA, commands ...draw.Command) driver.Frame {
	var renderer render.Renderer
	var frame driver.Frame
	renderer.Flush(clears, commands, &frame)

	return frame
}

func at(x float32) geom.Matrix[float32] {
	return geom.TranslationMatrix[float32](x, 0)
}

func origins(frame driver.Frame) []float32 {
	var xs []float32
	for i := 0; i < len(frame.Vertices); i += 4 {
		xs = append(xs, (frame.Vertices[i].Position.X+frame.Vertices[i+2].Position.X)/2)
	}

	return xs
}

func positions(frame driver.Frame) []geom.Point[float32] {
	var points []geom.Point[float32]
	for _, vertex := range frame.Vertices {
		points = append(points, vertex.Position)
	}

	return points
}

func texels(frame driver.Frame) []geom.Point[float32] {
	var points []geom.Point[float32]
	for _, vertex := range frame.Vertices {
		points = append(points, vertex.Texel)
	}

	return points
}

func colors(frame driver.Frame) []color.RGBA {
	var result []color.RGBA
	for _, vertex := range frame.Vertices {
		result = append(result, vertex.Color)
	}

	return result
}
