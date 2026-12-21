package render_test

import (
	"image/color"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/internal/render"
	geom "github.com/gravitton/geometry"
)

func TestRenderer_Flush(t *testing.T) {
	t.Run("appends to what the frame holds", func(t *testing.T) {
		var renderer render.Renderer
		frame := driver.Frame{Clears: []driver.Clear{{Color: darkPremultiplied}}}
		renderer.Flush([]draw.Clear{{Color: faint}}, nil, nil, textures, 1, &frame)

		assert.Equal(t, frame.Clears, []driver.Clear{{Color: darkPremultiplied}, {Color: faintPremultiplied}})
	})
	t.Run("keeps the clears in order, premultiplied", func(t *testing.T) {
		frame := flushed([]draw.Clear{{Color: dark}, {Color: faint}})

		assert.Equal(t, frame.Clears, []driver.Clear{{Color: darkPremultiplied}, {Color: faintPremultiplied}})
	})
	t.Run("premultiplies as the standard model does", func(t *testing.T) {
		for a := 0; a < 256; a += 15 {
			for v := 0; v < 256; v += 15 {
				c := draw.NRGBA(uint8(v), uint8(255-v), uint8(v/2), uint8(a))

				assert.Equal(t, flushed([]draw.Clear{{Color: c}}).Clears[0].Color, color.RGBAModel.Convert(c.NRGBA()).(color.RGBA))
			}
		}
	})
	t.Run("sorts the sprites by order", func(t *testing.T) {
		frame := flushed(nil,
			sprite(draw.Command{Sprite: unit, Transform: at(0), Style: draw.Style{Order: 2}}),
			sprite(draw.Command{Sprite: unit, Transform: at(1), Style: draw.Style{Order: -1}}),
			sprite(draw.Command{Sprite: unit, Transform: at(2), Style: draw.Style{Order: 0}}),
		)

		assert.Equal(t, origins(frame), []float32{1, 2, 0})
	})
	t.Run("sorts the sprites by layer before order", func(t *testing.T) {
		frame := flushed(nil,
			sprite(draw.Command{Sprite: unit, Transform: at(0), Style: draw.Style{Order: 9}}),
			sprite(draw.Command{Sprite: unit, Transform: at(1), Style: draw.Style{Order: -9}, Layer: 1}),
		)

		assert.Equal(t, origins(frame), []float32{0, 1})
	})
	t.Run("keeps the order given within an order", func(t *testing.T) {
		var commands []drawn
		for x := range 5 {
			commands = append(commands, sprite(draw.Command{Sprite: unit, Transform: at(float32(x)), Style: draw.Style{Order: 1}}))
		}

		assert.Equal(t, origins(flushed(nil, commands...)), []float32{0, 1, 2, 3, 4})
	})
	t.Run("draws into the targets first, in the order each was first drawn into, and the screen last", func(t *testing.T) {
		frame := flushed(nil,
			sprite(draw.Command{Sprite: unit, Transform: at(0)}),
			sprite(draw.Command{Target: 7, Sprite: unit, Transform: at(1), Layer: 1}),
			sprite(draw.Command{Target: 3, Sprite: unit, Transform: at(2)}),
			sprite(draw.Command{Target: 7, Sprite: unit, Transform: at(3)}),
		)

		assert.Equal(t, origins(frame), []float32{3, 1, 2, 0})
		assert.Equal(t, targets(frame), []draw.TextureID{7, 3, 0})
	})
	t.Run("starts a draw where the target changes", func(t *testing.T) {
		frame := flushed(nil,
			sprite(draw.Command{Target: 7, Sprite: unit, Transform: at(0)}),
			filled(square, draw.Command{Target: 7, Transform: at(1)}),
			sprite(draw.Command{Sprite: unit, Transform: at(2)}),
		)

		assert.Equal(t, targets(frame), []draw.TextureID{7, 0})
	})
	t.Run("centers the corners on the origin, clockwise from the top-left", func(t *testing.T) {
		transform := geom.IdentityMatrix[float32]().Translate(10, 20).Scale(2, 3)
		frame := flushed(nil, sprite(draw.Command{Sprite: draw.SolidSprite(geom.Sz(4, 5)), Transform: transform}))

		assert.Equal(t, positions(frame), []geom.Point[float32]{
			geom.Pt[float32](6, 12.5), geom.Pt[float32](14, 12.5), geom.Pt[float32](14, 27.5), geom.Pt[float32](6, 27.5),
		})
	})
	t.Run("puts the origin of the sprite on the origin of the transform", func(t *testing.T) {
		corner := draw.SolidSprite(geom.Sz(4, 5))
		corner.Origin = geom.Pt(2, 2.5)
		frame := flushed(nil, sprite(draw.Command{Sprite: corner, Transform: geom.IdentityMatrix[float32]().Translate(10, 20)}))

		assert.Equal(t, positions(frame), []geom.Point[float32]{
			geom.Pt[float32](6, 15), geom.Pt[float32](10, 15), geom.Pt[float32](10, 20), geom.Pt[float32](6, 20),
		})
	})
	t.Run("maps the corners onto the pixels of the scale", func(t *testing.T) {
		transform := geom.IdentityMatrix[float32]().Translate(10, 20)
		frame := flushedAt(2, nil, sprite(draw.Command{Sprite: draw.SolidSprite(geom.Sz(4, 5)), Transform: transform}))

		assert.Equal(t, positions(frame), []geom.Point[float32]{
			geom.Pt[float32](16, 35), geom.Pt[float32](24, 35), geom.Pt[float32](24, 45), geom.Pt[float32](16, 45),
		})
	})
	t.Run("spans the size of the region wherever it starts", func(t *testing.T) {
		region := draw.Sprite{Region: geom.BoxFromSize(geom.Sz(4, 5)).Translate(geom.Vec(7, 7))}
		frame := flushed(nil, sprite(draw.Command{Sprite: region, Transform: geom.IdentityMatrix[float32]()}))

		assert.Equal(t, positions(frame)[2], geom.Pt[float32](2, 2.5))
	})
	t.Run("gives every corner the texel of the region at it", func(t *testing.T) {
		region := draw.Sprite{Texture: sheet, Region: geom.BoxFromMin(geom.Pt(4, 8), geom.Sz(4, 2))}
		frame := flushed(nil, sprite(draw.Command{Sprite: region, Transform: at(0)}))

		assert.Equal(t, texels(frame), []geom.Point[float32]{
			geom.Pt[float32](4, 8), geom.Pt[float32](8, 8), geom.Pt[float32](8, 10), geom.Pt[float32](4, 10),
		})
	})
	t.Run("colors every corner with the tint, premultiplied", func(t *testing.T) {
		frame := flushed(nil, sprite(draw.Command{Sprite: unit, Transform: at(0), Style: draw.Style{Tint: draw.NRGBA(128, 0, 0, 64)}}))

		assert.Equal(t, colors(frame), []color.RGBA{faintPremultiplied, faintPremultiplied, faintPremultiplied, faintPremultiplied})
	})
	t.Run("draws white untinted", func(t *testing.T) {
		frame := flushed(nil, sprite(draw.Command{Sprite: unit, Transform: at(0)}))

		assert.Equal(t, colors(frame), []color.RGBA{white, white, white, white})
	})
	t.Run("runs the sprites in one draw of two triangles each", func(t *testing.T) {
		frame := flushed(nil, sprite(draw.Command{Sprite: unit, Transform: at(0)}), sprite(draw.Command{Sprite: unit, Transform: at(1)}))

		assert.Equal(t, frame.Draws, []driver.Draw{{Clip: screen, Vertices: driver.Span{Count: 8}, Indices: driver.Span{Count: 12}}})
		assert.Equal(t, frame.Indices, []uint16{0, 1, 2, 0, 2, 3, 4, 5, 6, 4, 6, 7})
	})
	t.Run("runs the sprites of one texture in one draw of it", func(t *testing.T) {
		frame := flushed(nil, sprite(draw.Command{Sprite: sheet.Sprite(), Transform: at(0)}), sprite(draw.Command{Sprite: sheet.Sprite(), Transform: at(1)}))

		assert.Equal(t, frame.Draws, []driver.Draw{{Texture: 1, Clip: screen, Vertices: driver.Span{Count: 8}, Indices: driver.Span{Count: 12}}})
	})
	t.Run("starts a draw where the texture changes, keeping the order", func(t *testing.T) {
		frame := flushed(nil,
			sprite(draw.Command{Sprite: sheet.Sprite(), Transform: at(0)}),
			sprite(draw.Command{Sprite: other.Sprite(), Transform: at(1)}),
			sprite(draw.Command{Sprite: sheet.Sprite(), Transform: at(2)}),
		)

		assert.Equal(t, frame.Draws, []driver.Draw{
			{Texture: 1, Clip: screen, Vertices: driver.Span{Count: 4}, Indices: driver.Span{Count: 6}},
			{Texture: 2, Clip: screen, Vertices: driver.Span{First: 4, Count: 4}, Indices: driver.Span{First: 6, Count: 6}},
			{Texture: 1, Clip: screen, Vertices: driver.Span{First: 8, Count: 4}, Indices: driver.Span{First: 12, Count: 6}},
		})
	})
	t.Run("starts a draw where the vertices of one are full", func(t *testing.T) {
		commands := make([]drawn, 1<<14+1)
		for i := range commands {
			commands[i] = sprite(draw.Command{Sprite: unit, Transform: at(0)})
		}
		frame := flushed(nil, commands...)

		assert.Equal(t, frame.Draws, []driver.Draw{
			{Clip: screen, Vertices: driver.Span{Count: 1 << 16}, Indices: driver.Span{Count: 6 << 14}},
			{Clip: screen, Vertices: driver.Span{First: 1 << 16, Count: 4}, Indices: driver.Span{First: 6 << 14, Count: 6}},
		})
		assert.Equal(t, frame.Indices[len(frame.Indices)-6:], []uint16{0, 1, 2, 0, 2, 3})
	})
	t.Run("gives a draw the filter, the effect and the blend of its style", func(t *testing.T) {
		style := draw.Style{Filter: draw.FilterLinear, Effect: draw.Effect{Desaturation: 0.25}, Blend: draw.BlendMultiply}
		frame := flushed(nil, sprite(draw.Command{Sprite: sheet.Sprite(), Transform: at(0), Style: style}))

		assert.Equal(t, frame.Draws, []driver.Draw{{
			Texture:  1,
			Filter:   draw.FilterLinear,
			Effect:   draw.Effect{Desaturation: 0.25},
			Blend:    draw.BlendMultiply,
			Clip:     screen,
			Vertices: driver.Span{Count: 4},
			Indices:  driver.Span{Count: 6},
		}})
	})
	t.Run("clamps the desaturation to zero and one, NaN read as zero", func(t *testing.T) {
		for desaturation, expected := range map[float64]float64{-1: 0, 2: 1, math.NaN(): 0, 0.5: 0.5} {
			style := draw.Style{Effect: draw.Effect{Desaturation: desaturation}}

			assert.Equal(t, flushed(nil, sprite(draw.Command{Sprite: unit, Style: style})).Draws[0].Effect.Desaturation, expected)
		}
	})
	t.Run("starts a draw where the style changes but for the order and the tint", func(t *testing.T) {
		frame := flushed(nil,
			sprite(draw.Command{Sprite: unit, Transform: at(0)}),
			sprite(draw.Command{Sprite: unit, Transform: at(1), Style: draw.Style{Order: 1, Tint: dark}}),
			sprite(draw.Command{Sprite: unit, Transform: at(2), Style: draw.Style{Order: 1, Blend: draw.BlendAdd}}),
			filled(square, draw.Command{Transform: at(3), Style: draw.Style{Order: 1, Blend: draw.BlendAdd}}),
			sprite(draw.Command{Sprite: unit, Transform: at(4), Style: draw.Style{Order: 1, Filter: draw.FilterLinear}}),
			sprite(draw.Command{Sprite: unit, Transform: at(5), Style: draw.Style{Order: 1, Clip: draw.ClipTo(geom.Bx(geom.Pt(0, 0), geom.Pt(8, 8)))}}),
			sprite(draw.Command{Sprite: unit, Transform: at(6), Style: draw.Style{Order: 1, Effect: draw.Effect{Desaturation: 1}}}),
		)

		assert.Equal(t, firsts(frame), []uint32{0, 8, 20, 24, 28})
	})
	t.Run("keeps the clip of a target in its texels, whatever the scale", func(t *testing.T) {
		clip := geom.Bx(geom.Pt(1, 2), geom.Pt(3, 4))
		frame := flushedAt(1.5, nil, sprite(draw.Command{Target: 7, Sprite: unit, Style: draw.Style{Clip: draw.ClipTo(clip)}}))

		assert.Equal(t, frame.Draws[0].Clip, clip)
	})
	t.Run("maps the clip of the screen onto the pixels whose centers lie in it", func(t *testing.T) {
		clip := draw.ClipTo(geom.Bx(geom.Pt(1, 2), geom.Pt(3, 4)))

		assert.Equal(t, flushedAt(2, nil, sprite(draw.Command{Sprite: unit, Style: draw.Style{Clip: clip}})).Draws[0].Clip, geom.Bx(geom.Pt(2, 4), geom.Pt(6, 8)))
		assert.Equal(t, flushedAt(1.5, nil, sprite(draw.Command{Sprite: unit, Style: draw.Style{Clip: clip}})).Draws[0].Clip, geom.Bx(geom.Pt(1, 3), geom.Pt(4, 6)))
	})
	t.Run("clips the zero clip to the whole target, the screen in its pixels", func(t *testing.T) {
		frame := flushedAt(1.5, nil, sprite(draw.Command{Sprite: unit}), sprite(draw.Command{Target: 7, Sprite: unit}))

		assert.Equal(t, clips(frame), []geom.Box[int]{geom.BoxFromSize(geom.Sz(16, 16)), screen})
	})
	t.Run("cuts a clip reaching past its target to the target", func(t *testing.T) {
		frame := flushed(nil,
			sprite(draw.Command{Sprite: unit, Style: draw.Style{Clip: draw.ClipTo(geom.Bx(geom.Pt(-4, -4), geom.Pt(100, 8)))}}),
			sprite(draw.Command{Target: 7, Sprite: unit, Style: draw.Style{Clip: draw.ClipTo(geom.Bx(geom.Pt(8, 8), geom.Pt(32, 32)))}}),
		)

		assert.Equal(t, clips(frame), []geom.Box[int]{geom.Bx(geom.Pt(8, 8), geom.Pt(16, 16)), geom.Bx(geom.Pt(0, 0), geom.Pt(64, 8))})
	})
	t.Run("draws nothing of a command whose clip holds no pixel of its target", func(t *testing.T) {
		frame := flushedAt(0.25, nil,
			sprite(draw.Command{Sprite: unit, Style: draw.Style{Clip: draw.ClipTo(geom.Bx(geom.Pt(4, 4), geom.Pt(5, 5)))}}),
			filled(square, draw.Command{Style: draw.Style{Clip: draw.ClipTo(geom.Box[int]{Min: geom.Pt(4, 0), Max: geom.Pt(4, 8)})}}),
			sprite(draw.Command{Target: 7, Sprite: unit, Style: draw.Style{Clip: draw.ClipTo(geom.Box[int]{Min: geom.Pt(8, 8), Max: geom.Pt(0, 0)})}}),
			sprite(draw.Command{Target: 7, Sprite: unit, Style: draw.Style{Clip: draw.ClipTo(geom.Bx(geom.Pt(20, 0), geom.Pt(24, 4)))}}),
		)

		assert.Equal(t, frame, driver.Frame{})
	})
	t.Run("draws nothing into a target the targets do not give", func(t *testing.T) {
		assert.Equal(t, flushed(nil, sprite(draw.Command{Target: 9, Sprite: unit})), driver.Frame{})
	})
	t.Run("fills a convex contour as a fan from its first point, pulled in half a pixel", func(t *testing.T) {
		frame := flushed(nil, filled(square, draw.Command{Transform: at(10)}))

		assert.Equal(t, positions(frame)[:4], []geom.Point[float32]{
			geom.Pt[float32](10.5, 0.5), geom.Pt[float32](13.5, 0.5), geom.Pt[float32](13.5, 3.5), geom.Pt[float32](10.5, 3.5),
		})
		assert.Equal(t, frame.Indices[:6], []uint16{0, 1, 2, 0, 2, 3})
	})
	t.Run("fades every edge of a fill to half a pixel past it", func(t *testing.T) {
		frame := flushed(nil, filled(square, draw.Command{Transform: at(10)}))

		assert.Equal(t, positions(frame)[4:], []geom.Point[float32]{
			geom.Pt[float32](9.5, -0.5), geom.Pt[float32](14.5, -0.5), geom.Pt[float32](14.5, 4.5), geom.Pt[float32](9.5, 4.5),
		})
		assert.Equal(t, frame.Indices[6:], []uint16{0, 4, 5, 0, 5, 1, 1, 5, 6, 1, 6, 2, 2, 6, 7, 2, 7, 3, 3, 7, 4, 3, 4, 0})
		assert.EqualDelta(t, coverage(frame), 16, 0.5)
	})
	t.Run("fades the edges over a pixel of the screen however the path is scaled", func(t *testing.T) {
		frame := flushed(nil, filled(square, draw.Command{Transform: geom.ScaleMatrix[float32](10, 10)}))

		assert.Equal(t, bounds(frame), geom.BoxFromMinMax(geom.Pt[float32](-0.5, -0.5), geom.Pt[float32](40.5, 40.5)))
		assert.EqualDelta(t, coverage(frame), 1600, 0.5)
	})
	t.Run("fades the edges over a pixel of the frame at the scale", func(t *testing.T) {
		frame := flushedAt(2, nil, filled(square, draw.Command{Transform: at(0)}))

		assert.Equal(t, bounds(frame), geom.BoxFromMinMax(geom.Pt[float32](-0.5, -0.5), geom.Pt[float32](8.5, 8.5)))
		assert.EqualDelta(t, coverage(frame), 64, 0.5)
	})
	t.Run("fills a concave contour by its triangulation", func(t *testing.T) {
		notch := geom.Pol([]geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(6.0, 0.0), geom.Pt(6.0, 6.0), geom.Pt(3.0, 2.0), geom.Pt(0.0, 6.0)})
		frame := flushed(nil, filled(pathOf(func(path *draw.Path) {
			path.Polygon(notch)
		}), draw.Command{Transform: at(0)}))

		assert.Equal(t, frame.Indices[:9], []uint16{1, 2, 3, 0, 1, 3, 4, 0, 3})
		assert.EqualDelta(t, coverage(frame), notch.Area(), 1)
	})
	t.Run("fills a curve within the tolerance on the screen however it is scaled", func(t *testing.T) {
		disc := pathOf(func(path *draw.Path) {
			path.Circle(geom.Circ(geom.Pt(0.0, 0.0), 1.0))
		})
		near := flushed(nil, filled(disc, draw.Command{Transform: geom.ScaleMatrix[float32](40, 40)}))
		far := flushed(nil, filled(disc, draw.Command{Transform: geom.ScaleMatrix[float32](4, 4)}))

		assert.Greater(t, len(near.Vertices), len(far.Vertices))
		assert.EqualDelta(t, coverage(near), geom.Pi*40*40, 2*geom.Pi*40*0.25)
		assert.EqualDelta(t, coverage(far), geom.Pi*4*4, 2*geom.Pi*4*0.25)
	})
	t.Run("flattens a curve by the most its transform stretches it", func(t *testing.T) {
		disc := pathOf(func(path *draw.Path) {
			path.Circle(geom.Circ(geom.Pt(0.0, 0.0), 1.0))
		})
		sheared := flushed(nil, filled(disc, draw.Command{Transform: geom.ScaleMatrix[float32](1, 40).Shear(1, 0)}))
		stretched := flushed(nil, filled(disc, draw.Command{Transform: geom.ScaleMatrix[float32](1, 40)}))

		assert.GreaterOrEqual(t, len(sheared.Vertices), len(stretched.Vertices))
		assert.Greater(t, len(stretched.Vertices), len(flushed(nil, filled(disc, draw.Command{Transform: geom.ScaleMatrix[float32](1, 1)})).Vertices))
	})
	t.Run("spreads a fill thinner than a pixel over a pixel, as faint as it is thinner", func(t *testing.T) {
		sliver := flushed(nil, filled(pathOf(func(path *draw.Path) {
			path.Box(geom.BoxFromSize(geom.Sz(20.0, 0.05)))
		}), draw.Command{Transform: at(0)}))
		speck := flushed(nil, filled(pathOf(func(path *draw.Path) {
			path.Box(geom.BoxFromSize(geom.Sz(0.1, 0.1)))
		}), draw.Command{Transform: at(0)}))

		assert.EqualDelta(t, coverage(sliver), 1, 0.01)
		assert.EqualDelta(t, bounds(sliver).Size().Height, 2, 1e-3)
		assert.EqualDelta(t, coverage(speck), 0.01, 0.005)
	})
	t.Run("draws nothing of a path its transform collapses", func(t *testing.T) {
		disc := pathOf(func(path *draw.Path) {
			path.Circle(geom.Circ(geom.Pt(0.0, 0.0), 1e6))
		})

		assert.Equal(t, flushed(nil, filled(disc, draw.Command{Transform: geom.ScaleMatrix[float32](0, 0)})), driver.Frame{})
		assert.Equal(t, flushed(nil, stroked(disc, draw.Stroke{Width: 2}, draw.Command{Transform: geom.ScaleMatrix[float32](0, 0)})), driver.Frame{})
	})
	t.Run("fills every contour on its own, an open one as though closed", func(t *testing.T) {
		frame := flushed(nil, filled(pathOf(func(path *draw.Path) {
			path.Box(geom.BoxFromSize(geom.Sz(2.0, 2.0)))
			path.PointXY(10, 0)
			path.PointXY(14, 0)
			path.PointXY(10, 4)
		}), draw.Command{Transform: at(0)}))

		assert.Equal(t, frame.Draws, []driver.Draw{{Clip: screen, Vertices: driver.Span{Count: 2 * 7}, Indices: driver.Span{Count: 9 + 6*7}}})
		assert.EqualDelta(t, coverage(frame), 12, 1)
	})
	t.Run("fills nothing of a contour enclosing no area", func(t *testing.T) {
		frame := flushed(nil, filled(pathOf(func(path *draw.Path) {
			path.PointXY(0, 0)
			path.PointXY(5, 0)
			path.PointXY(9, 0)
			path.Close()
		}), draw.Command{Transform: at(0)}))

		assert.Equal(t, frame, driver.Frame{})
	})
	t.Run("colors every point of a path within its edges with the tint, premultiplied, and every other transparent", func(t *testing.T) {
		frame := flushed(nil, filled(square, draw.Command{Transform: at(0), Style: draw.Style{Tint: faint}}))

		assert.Equal(t, colors(frame), []color.RGBA{faintPremultiplied, faintPremultiplied, faintPremultiplied, faintPremultiplied, {}, {}, {}, {}})
	})
	t.Run("draws a path with the zero texture, after a sprite of another", func(t *testing.T) {
		frame := flushed(nil, sprite(draw.Command{Sprite: sheet.Sprite(), Transform: at(0)}), filled(square, draw.Command{Transform: at(0), Style: draw.Style{Order: 1}}))

		assert.Equal(t, frame.Draws, []driver.Draw{
			{Texture: 1, Clip: screen, Vertices: driver.Span{Count: 4}, Indices: driver.Span{Count: 6}},
			{Clip: screen, Vertices: driver.Span{First: 4, Count: 8}, Indices: driver.Span{First: 6, Count: 30}},
		})
	})
	t.Run("strokes an edge with a band of the width centred on it, its butt ends faded too", func(t *testing.T) {
		frame := flushed(nil, stroked(segment, draw.Stroke{Width: 2}, draw.Command{Transform: at(0)}))

		assert.Equal(t, positions(frame), []geom.Point[float32]{
			geom.Pt[float32](0.5, 0.5), geom.Pt[float32](9.5, 0.5), geom.Pt[float32](9.5, -0.5), geom.Pt[float32](0.5, -0.5),
			geom.Pt[float32](-0.5, 1.5), geom.Pt[float32](10.5, 1.5), geom.Pt[float32](10.5, -1.5), geom.Pt[float32](-0.5, -1.5),
		})
		assert.Length(t, frame.Indices, 6+4*6)
		assert.EqualDelta(t, coverage(frame), 20, 0.5)
	})
	t.Run("fades only the sides of an edge that goes on into a cap", func(t *testing.T) {
		frame := flushed(nil, stroked(segment, draw.Stroke{Width: 2, Cap: draw.CapSquare}, draw.Command{Transform: at(0)}))

		assert.Equal(t, positions(frame)[:4], []geom.Point[float32]{
			geom.Pt[float32](0, 0.5), geom.Pt[float32](10, 0.5), geom.Pt[float32](10, -0.5), geom.Pt[float32](0, -0.5),
		})
	})
	t.Run("draws a stroke thinner than a pixel a pixel wide, as faint as it is thinner", func(t *testing.T) {
		frame := flushed(nil, stroked(segment, draw.Stroke{Width: 0.25}, draw.Command{Transform: at(0), Style: draw.Style{Tint: faint}}))

		assert.Equal(t, bounds(frame), geom.BoxFromMinMax(geom.Pt[float32](-0.5, -1), geom.Pt[float32](10.5, 1)))
		assert.Equal(t, colors(frame)[0], color.RGBA{R: 8, A: 16})
		assert.EqualDelta(t, coverage(frame), 10*0.25*64.0/255, 0.1)
	})
	t.Run("squares the ends half the width past them", func(t *testing.T) {
		frame := flushed(nil, stroked(segment, draw.Stroke{Width: 2, Cap: draw.CapSquare}, draw.Command{Transform: at(0)}))

		assert.Equal(t, bounds(frame), geom.BoxFromMinMax(geom.Pt[float32](-1.5, -1.5), geom.Pt[float32](11.5, 1.5)))
		assert.EqualDelta(t, coverage(frame), 24, 0.5)
	})
	t.Run("rounds the ends with half circles of half the width", func(t *testing.T) {
		frame := flushed(nil, stroked(segment, draw.Stroke{Width: 2, Cap: draw.CapRound}, draw.Command{Transform: geom.ScaleMatrix[float32](10, 10)}))

		assert.EqualDelta(t, bounds(frame).Min.X, -10.5, 0.05)
		assert.EqualDelta(t, bounds(frame).Max.X, 110.5, 0.05)
		assert.EqualDelta(t, bounds(frame).Max.Y, 10.5, 0.05)
		assert.EqualDelta(t, coverage(frame)/100, 20+geom.Pi, 0.1)
	})
	t.Run("miters a corner within the limit", func(t *testing.T) {
		frame := flushed(nil, stroked(corner, draw.Stroke{Width: 2}, draw.Command{Transform: at(0)}))

		assert.Equal(t, bounds(frame), geom.BoxFromMinMax(geom.Pt[float32](-0.5, -1.5), geom.Pt[float32](11.5, 10.5)))
		assert.EqualDelta(t, coverage(frame), 41, 0.5)
	})
	t.Run("bevels a corner past the limit", func(t *testing.T) {
		frame := flushed(nil, stroked(corner, draw.Stroke{Width: 2, MiterLimit: 1.4}, draw.Command{Transform: at(0)}))

		assert.EqualDelta(t, coverage(frame), 40.5, 0.5)
	})
	t.Run("reads a limit below one as one", func(t *testing.T) {
		assert.Equal(t, flushed(nil, stroked(corner, draw.Stroke{Width: 2, MiterLimit: -3}, draw.Command{Transform: at(0)})), flushed(nil, stroked(corner, draw.Stroke{Width: 2, MiterLimit: 1}, draw.Command{Transform: at(0)})))
	})
	t.Run("bevels a corner asked to", func(t *testing.T) {
		frame := flushed(nil, stroked(corner, draw.Stroke{Width: 2, Join: draw.JoinBevel}, draw.Command{Transform: at(0)}))

		assert.EqualDelta(t, coverage(frame), 40.5, 0.5)
	})
	t.Run("bevels a corner turning almost straight back within half a pixel of its sides", func(t *testing.T) {
		back := pathOf(func(path *draw.Path) {
			path.Polyline(geom.PolLn([]geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(10.0, 0.0), geom.Pt(0.0, 1.0)}))
		})
		frame := flushed(nil, stroked(back, draw.Stroke{Width: 2, Join: draw.JoinBevel}, draw.Command{Transform: at(0)}))

		assert.LessOrEqual(t, bounds(frame).Max.X, float32(11.5))
	})
	t.Run("adds nothing of a round corner too slight to turn", func(t *testing.T) {
		slight := pathOf(func(path *draw.Path) {
			path.Polyline(geom.PolLn([]geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(10.0, 0.0), geom.Pt(20.0, 1e-15)}))
		})
		frame := flushed(nil, stroked(slight, draw.Stroke{Width: 2, Join: draw.JoinRound}, draw.Command{Transform: at(0)}))

		assert.Length(t, frame.Vertices, 2*8)
	})
	t.Run("rounds a corner with an arc of half the width about it", func(t *testing.T) {
		frame := flushed(nil, stroked(corner, draw.Stroke{Width: 2, Join: draw.JoinRound}, draw.Command{Transform: geom.ScaleMatrix[float32](10, 10)}))

		assert.EqualDelta(t, bounds(frame).Max.X, 110.5, 0.05)
		assert.EqualDelta(t, bounds(frame).Max.Y, 100.5, 0.05)
		assert.EqualDelta(t, coverage(frame)/100, 40+geom.Pi/4, 0.05)
	})
	t.Run("rounds a corner turning either way", func(t *testing.T) {
		mirrored := pathOf(func(path *draw.Path) {
			path.Polyline(geom.PolLn([]geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(10.0, 0.0), geom.Pt(10.0, -10.0)}))
		})
		frame := flushed(nil, stroked(mirrored, draw.Stroke{Width: 2, Join: draw.JoinRound}, draw.Command{Transform: geom.ScaleMatrix[float32](10, 10)}))

		assert.EqualDelta(t, bounds(frame).Max.X, 110.5, 0.05)
		assert.EqualDelta(t, bounds(frame).Min.Y, -100.5, 0.05)
	})
	t.Run("rounds a turn straight back with a half circle, which no other join covers", func(t *testing.T) {
		back := pathOf(func(path *draw.Path) {
			path.Polyline(geom.PolLn([]geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(10.0, 0.0), geom.Pt(5.0, 0.0)}))
		})

		assert.Greater(t, bounds(flushed(nil, stroked(back, draw.Stroke{Width: 2, Join: draw.JoinRound}, draw.Command{Transform: at(0)}))).Max.X, float32(10.5))
		assert.Equal(t, bounds(flushed(nil, stroked(back, draw.Stroke{Width: 2}, draw.Command{Transform: at(0)}))).Max.X, float32(10))
	})
	t.Run("joins the bands on the outer side of a turn either way", func(t *testing.T) {
		mirrored := pathOf(func(path *draw.Path) {
			path.Polyline(geom.PolLn([]geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(10.0, 0.0), geom.Pt(10.0, -10.0)}))
		})
		frame := flushed(nil, stroked(mirrored, draw.Stroke{Width: 2}, draw.Command{Transform: at(0)}))

		assert.Equal(t, bounds(frame), geom.BoxFromMinMax(geom.Pt[float32](-0.5, -10.5), geom.Pt[float32](11.5, 1.5)))
	})
	t.Run("joins a closed contour where its end meets its start too", func(t *testing.T) {
		frame := flushed(nil, stroked(square, draw.Stroke{Width: 2, Cap: draw.CapSquare}, draw.Command{Transform: at(0)}))

		assert.Equal(t, bounds(frame), geom.BoxFromMinMax(geom.Pt[float32](-1.5, -1.5), geom.Pt[float32](5.5, 5.5)))
		assert.EqualDelta(t, coverage(frame), 4*8+4, 0.5)
	})
	t.Run("goes straight on through a point on the line", func(t *testing.T) {
		straight := pathOf(func(path *draw.Path) {
			path.Polyline(geom.PolLn([]geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(4.0, 0.0), geom.Pt(10.0, 0.0)}))
		})
		frame := flushed(nil, stroked(straight, draw.Stroke{Width: 2}, draw.Command{Transform: at(0)}))

		assert.Length(t, frame.Vertices, 2*8)
		assert.EqualDelta(t, coverage(frame), 20, 0.5)
	})
	t.Run("strokes nothing of a contour of one point", func(t *testing.T) {
		dot := pathOf(func(path *draw.Path) {
			path.PointXY(3, 3)
			path.Close()
		})

		assert.Equal(t, flushed(nil, stroked(dot, draw.Stroke{Width: 2, Cap: draw.CapSquare}, draw.Command{Transform: at(0)})), driver.Frame{})
	})
	t.Run("maps the corners of a target onto its texels, whatever the scale", func(t *testing.T) {
		transform := geom.IdentityMatrix[float32]().Translate(10, 20)
		frame := flushedAt(2, nil, sprite(draw.Command{Target: 7, Sprite: draw.SolidSprite(geom.Sz(4, 5)), Transform: transform}))

		assert.Equal(t, positions(frame), []geom.Point[float32]{
			geom.Pt[float32](8, 17.5), geom.Pt[float32](12, 17.5), geom.Pt[float32](12, 22.5), geom.Pt[float32](8, 22.5),
		})
	})
	t.Run("keeps the target of every clear", func(t *testing.T) {
		frame := flushed([]draw.Clear{{Color: dark}, {Target: 7, Color: faint}})

		assert.Equal(t, frame.Clears, []driver.Clear{{Color: darkPremultiplied}, {Target: 7, Color: faintPremultiplied}})
	})
	t.Run("goes on into the next draw with a contour too large for one", func(t *testing.T) {
		disc := geom.RegPol(geom.Pt(0.0, 0.0), geom.Sz(2e4, 2e4), 70000, 0, 0)
		frame := flushed(nil, filled(pathOf(func(path *draw.Path) {
			path.RegularPolygon(disc)
		}), draw.Command{Transform: geom.IdentityMatrix[float32]()}))

		assert.Length(t, frame.Draws, 4)
		for _, run := range frame.Draws {
			assert.LessOrEqual(t, run.Vertices.Count, uint32(1<<16))
		}
		assert.Length(t, frame.Indices, 3*(70000-2)+6*70000)
		assert.EqualDelta(t, coverage(frame), disc.Area(), disc.Area()*1e-6)
	})
	t.Run("leaves the frame empty for nothing", func(t *testing.T) {
		assert.Equal(t, flushed(nil), driver.Frame{})
	})
	t.Run("allocates nothing once the frame has room", func(t *testing.T) {
		var renderer render.Renderer
		var frame driver.Frame
		clears := []draw.Clear{{Color: dark}}
		commands, shapes := recorded(
			sprite(draw.Command{Sprite: unit, Transform: at(0), Style: draw.Style{Order: 1}}),
			sprite(draw.Command{Sprite: unit, Transform: at(1)}),
			sprite(draw.Command{Sprite: unit, Transform: at(1), Style: draw.Style{Filter: draw.FilterLinear, Effect: draw.Effect{Desaturation: 1}, Blend: draw.BlendAdd, Clip: draw.ClipTo(geom.Bx(geom.Pt(0, 0), geom.Pt(8, 8)))}}),
			sprite(draw.Command{Target: 7, Sprite: unit, Transform: at(1)}),
			filled(square, draw.Command{Target: 3, Transform: at(1)}),
			filled(square, draw.Command{Transform: at(2)}),
			stroked(corner, draw.Stroke{Width: 2, Cap: draw.CapSquare}, draw.Command{Transform: at(0)}),
			stroked(corner, draw.Stroke{Width: 2, Join: draw.JoinRound, Cap: draw.CapRound}, draw.Command{Transform: at(0)}),
			filled(pathOf(func(path *draw.Path) {
				path.Ellipse(geom.Ell(geom.Pt(0.0, 0.0), geom.Sz(30.0, 10.0), 0.3))
			}), draw.Command{Transform: geom.ScaleMatrix[float32](3, 3)}),
		)
		flush := func() {
			frame.Reset()
			renderer.Flush(clears, commands, shapes, textures, 1, &frame)
		}
		flush()

		assert.Allocates(t, flush, 0)
	})
}

func BenchmarkRenderer_Flush(b *testing.B) {
	for _, c := range []struct {
		name   string
		orders int32
	}{{"one order", 1}, {"many orders", 1 << 20}} {
		b.Run("sprites of "+c.name, func(b *testing.B) {
			random := rand.New(rand.NewPCG(1, 2))
			commands := make([]drawn, 10000)
			for i := range commands {
				commands[i] = sprite(draw.Command{
					Sprite:    unit,
					Transform: geom.TranslationMatrix(float32(i), 0),
					Style:     draw.Style{Order: random.Int32N(c.orders)},
					Layer:     uint32(random.IntN(4)),
				})
			}
			benchmarkFlush(b, commands)
		})
	}
	b.Run("glyphs", func(b *testing.B) {
		commands := make([]drawn, 10000)
		for i := range commands {
			glyph := draw.Sprite{Texture: sheet, Region: geom.BoxFromSize(geom.Sz(4, 6)).Translate(geom.Vec(i%4*4, 0))}
			commands[i] = sprite(draw.Command{Sprite: glyph, Transform: geom.TranslationMatrix(float32(i%100*6), float32(i/100*8)), Style: draw.Style{Tint: faint}})
		}
		benchmarkFlush(b, commands)
	})
	b.Run("fills", func(b *testing.B) {
		commands := make([]drawn, 200)
		for i := range commands {
			commands[i] = filled(rounded, draw.Command{Transform: geom.TranslationMatrix(float32(i), 0)})
		}
		benchmarkFlush(b, commands)
	})
	b.Run("strokes", func(b *testing.B) {
		commands := make([]drawn, 200)
		for i := range commands {
			commands[i] = stroked(rounded, draw.Stroke{Width: 2, Join: draw.JoinRound}, draw.Command{Transform: geom.TranslationMatrix(float32(i), 0)})
		}
		benchmarkFlush(b, commands)
	})
}

// drawn is a command as a test gives it, with the shape of a fill or a stroke beside it.
type drawn struct {
	command draw.Command
	shape   draw.Shape
}

// sprite returns the command of a sprite.
func sprite(command draw.Command) drawn {
	return drawn{command: command}
}

// filled returns the command of a fill of the path.
func filled(path draw.Path, command draw.Command) drawn {
	command.Kind = draw.KindFill

	return drawn{command: command, shape: draw.Shape{Path: path}}
}

// stroked returns the command of a stroke of the path.
func stroked(path draw.Path, stroke draw.Stroke, command draw.Command) drawn {
	command.Kind = draw.KindStroke

	return drawn{command: command, shape: draw.Shape{Path: path, Stroke: stroke}}
}

// recorded returns the commands of what is drawn and the shapes of its fills and strokes, each
// command holding the place of its shape, as a screen records them.
func recorded(drawing ...drawn) ([]draw.Command, []draw.Shape) {
	var commands []draw.Command
	var shapes []draw.Shape
	for _, d := range drawing {
		if d.command.Kind != draw.KindSprite {
			d.command.Shape = len(shapes)
			shapes = append(shapes, d.shape)
		}
		commands = append(commands, d.command)
	}

	return commands, shapes
}

// benchmarkFlush runs the benchmark over a flush of what is drawn into a frame reused.
func benchmarkFlush(b *testing.B, drawing []drawn) {
	commands, shapes := recorded(drawing...)
	var renderer render.Renderer
	var frame driver.Frame
	for b.Loop() {
		frame.Reset()
		renderer.Flush(nil, commands, shapes, textures, 1, &frame)
	}
}

// flushed returns the frame a renderer flushes the clears and what is drawn into, a pixel to a
// point.
func flushed(clears []draw.Clear, drawing ...drawn) driver.Frame {
	return flushedAt(1, clears, drawing...)
}

// flushedAt returns the frame a renderer flushes the clears and what is drawn into at the scale.
func flushedAt(scale float64, clears []draw.Clear, drawing ...drawn) driver.Frame {
	var renderer render.Renderer
	var frame driver.Frame
	commands, shapes := recorded(drawing...)
	renderer.Flush(clears, commands, shapes, textures, scale, &frame)

	return frame
}

func at(x float32) geom.Matrix[float32] {
	return geom.TranslationMatrix[float32](x, 0)
}

// clips returns the clip of every draw of the frame.
func clips(frame driver.Frame) []geom.Box[int] {
	var result []geom.Box[int]
	for _, run := range frame.Draws {
		result = append(result, run.Clip)
	}

	return result
}

// firsts returns the first vertex of every draw of the frame.
func firsts(frame driver.Frame) []uint32 {
	var result []uint32
	for _, run := range frame.Draws {
		result = append(result, run.Vertices.First)
	}

	return result
}

func targets(frame driver.Frame) []draw.TextureID {
	var ids []draw.TextureID
	for _, run := range frame.Draws {
		ids = append(ids, run.Target)
	}

	return ids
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

// bounds returns the box of the positions of the vertices of the frame.
func bounds(frame driver.Frame) geom.Box[float32] {
	return geom.Pol(positions(frame)).Bounds()
}

// coverage returns the sum of the areas of the triangles of the frame, each weighted by the mean
// alpha of its corners, those that overlap counted once each.
func coverage(frame driver.Frame) float64 {
	sum := 0.0
	for _, run := range frame.Draws {
		vertices := frame.Vertices[run.Vertices.First:]
		indices := frame.Indices[run.Indices.First : run.Indices.First+run.Indices.Count]
		for i := 0; i < len(indices); i += 3 {
			a, b, c := vertices[indices[i]], vertices[indices[i+1]], vertices[indices[i+2]]
			triangle := geom.Pol([]geom.Point[float32]{a.Position, b.Position, c.Position})
			sum += triangle.Area() * (float64(a.Color.A) + float64(b.Color.A) + float64(c.Color.A)) / (3 * 255)
		}
	}

	return sum
}

// pathOf returns the path the build makes.
func pathOf(build func(path *draw.Path)) draw.Path {
	var path draw.Path
	build(&path)

	return path
}

func colors(frame driver.Frame) []color.RGBA {
	var result []color.RGBA
	for _, vertex := range frame.Vertices {
		result = append(result, vertex.Color)
	}

	return result
}

var (
	dark               = draw.RGB(24, 24, 40)
	darkPremultiplied  = color.RGBA{R: 24, G: 24, B: 40, A: 255}
	faint              = draw.NRGBA(128, 0, 0, 64)
	faintPremultiplied = color.RGBA{R: 32, A: 64}
	white              = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	unit               = draw.UnitSprite()
	square             = pathOf(func(path *draw.Path) {
		path.Box(geom.BoxFromSize(geom.Sz(4.0, 4.0)))
	})
	segment = pathOf(func(path *draw.Path) {
		path.Segment(geom.Seg(geom.Pt(0.0, 0.0), geom.Pt(10.0, 0.0)))
	})
	corner = pathOf(func(path *draw.Path) {
		path.Polyline(geom.PolLn([]geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(10.0, 0.0), geom.Pt(10.0, 10.0)}))
	})
	rounded = pathOf(func(path *draw.Path) {
		path.Capsule(geom.Cap(geom.Pt(0.0, 0.0), geom.Pt(40.0, 0.0), 10))
	})
	textures = []draw.Texture{{Size: geom.Sz(64, 48)}, {ID: 3, Size: geom.Sz(32, 32), Target: true}, {ID: 7, Size: geom.Sz(16, 16), Target: true}}
	screen   = geom.BoxFromSize(geom.Sz(64, 48))
	sheet    = draw.Texture{ID: 1, Size: geom.Sz(16, 16)}
	other    = draw.Texture{ID: 2, Size: geom.Sz(8, 8)}
)
