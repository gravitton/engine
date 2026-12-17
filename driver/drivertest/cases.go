package drivertest

import (
	"fmt"
	"image/color"
	"math"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// missing names a texture no case creates.
const missing draw.TextureID = 1 << 31

var (
	black = color.RGBA{A: 255}
	red   = color.RGBA{R: 255, A: 255}
	green = color.RGBA{G: 255, A: 255}
	blue  = color.RGBA{B: 255, A: 255}
	white = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	gray  = color.RGBA{R: 128, G: 128, B: 128, A: 128}
)

// testCase is one rule of the contract: the frames that draw it, the last captured, and the check
// of the pixels it captured.
type testCase struct {
	name   string
	frames []func(c *canvas)
	check  func(p *pixels)
}

// failures checks the screenshot the input of the frame after the case brought back: one of the
// screen it reports, large enough to hold the cases and the window at the scale it reports.
func (c testCase) failures(input *driver.Input) []string {
	screenshot := input.Screenshot
	switch {
	case len(screenshot.Pixels) == 0:
		return []string{"the screenshot asked for did not arrive with the next frame"}
	case screenshot.Size != input.Screen:
		return []string{fmt.Sprintf("the screenshot is of %v, not of the screen of %v", screenshot.Size, input.Screen)}
	case len(screenshot.Pixels) != 4*screenshot.Size.Area():
		return []string{fmt.Sprintf("the screenshot of %v holds %d bytes, not %d", screenshot.Size, len(screenshot.Pixels), 4*screenshot.Size.Area())}
	case screenshot.Size.Width < side || screenshot.Size.Height < side:
		return []string{fmt.Sprintf("the screen of %v is smaller than the %d by %d pixels the cases draw in", screenshot.Size, side, side)}
	case input.Screen != c.window(input.Scale):
		return []string{fmt.Sprintf("the screen of %v is not the window at the scale of %v, %v", input.Screen, input.Scale, c.window(input.Scale))}
	}

	p := &pixels{screenshot: screenshot}
	c.check(p)

	return p.failures
}

// window returns the size in pixels of the window the suite opens at the scale, one where it is not
// positive, rounded up.
func (c testCase) window(scale float64) geom.Size[int] {
	if scale <= 0 || math.IsNaN(scale) {
		scale = 1
	}

	return geom.SzU(window).Float().Scale(scale).Ceil().Int()
}

// cases returns the cases of the suite, in the order they run.
func cases() []testCase {
	return []testCase{
		{
			name: "clears fill the whole screen in order",
			frames: []func(c *canvas){func(c *canvas) {
				c.clear(red)
				c.clear(color.RGBA{R: 10, G: 20, B: 30, A: 255})
			}},
			check: func(p *pixels) {
				p.expect("the top-left", 0, 0, color.RGBA{R: 10, G: 20, B: 30, A: 255})
				p.expect("the middle of the cases", side/2, side/2, color.RGBA{R: 10, G: 20, B: 30, A: 255})
				p.expectLast("the bottom-right of the screen", color.RGBA{R: 10, G: 20, B: 30, A: 255})
			},
		},
		{
			name: "the screen starts every frame transparent black",
			frames: []func(c *canvas){
				func(c *canvas) {
					c.quad(quad{box: box(0, 0, float32(c.screen.Width), float32(c.screen.Height)), color: red})
				},
				func(c *canvas) {},
			},
			check: func(p *pixels) {
				p.expect("drawn red a frame ago", side/2, side/2, black)
				p.expectLast("the bottom-right, drawn red a frame ago", black)
			},
		},
		{
			name: "the origin is the top-left and a pixel is covered at its center",
			frames: []func(c *canvas){func(c *canvas) {
				c.quad(quad{box: box(0, 0, 8, 16), color: red})
			}},
			check: func(p *pixels) {
				p.expect("inside, at the top-left", 0, 0, red)
				p.expect("the last pixel covered", 7, 15, red)
				p.expect("the first column not covered", 8, 15, black)
				p.expect("the first row not covered", 7, 16, black)
				p.expect("the bottom-left stays clear", 2, 60, black)
				p.expect("the top-right stays clear", 60, 2, black)
			},
		},
		{
			name: "both windings are drawn",
			frames: []func(c *canvas){func(c *canvas) {
				c.quad(quad{box: box(0, 0, 16, 16), color: red})
				c.quad(quad{box: box(32, 0, 48, 16), color: green, reverse: true})
			}},
			check: func(p *pixels) {
				p.expect("clockwise", 8, 8, red)
				p.expect("counter-clockwise", 40, 8, green)
			},
		},
		{
			name: "draws are drawn in order",
			frames: []func(c *canvas){func(c *canvas) {
				c.quad(quad{box: box(0, 0, 32, 16), color: red})
				c.quad(quad{box: box(16, 0, 48, 16), color: green})
			}},
			check: func(p *pixels) {
				p.expect("the first alone", 8, 8, red)
				p.expect("the second over the first", 24, 8, green)
				p.expect("the second alone", 40, 8, green)
			},
		},
		{
			name: "a draw indexes every vertex of the most it may span",
			frames: []func(c *canvas){func(c *canvas) {
				c.quad(quad{box: box(0, 0, 16, 16), color: red})
				c.quad(quad{box: box(32, 0, 48, 16), color: green, after: 1<<16 - 4})
			}},
			check: func(p *pixels) {
				p.expect("a draw of four", 8, 8, red)
				p.expect("the last four of the most", 40, 8, green)
			},
		},
		{
			name: "the zero texture is white whatever the texels, tinted by premultiplied colors",
			frames: []func(c *canvas){func(c *canvas) {
				c.quad(quad{box: box(0, 0, 16, 16), texels: box(0, 0, 500, 500), color: color.RGBA{R: 40, G: 80, B: 120, A: 160}})
			}},
			check: func(p *pixels) {
				p.expect("tinted white", 8, 8, color.RGBA{R: 40, G: 80, B: 120, A: 160})
			},
		},
		{
			name: "texels count from the top-left of the texture, in texels",
			frames: []func(c *canvas){func(c *canvas) {
				texture := c.create(geom.Sz(2, 2))
				c.upload(texture, red, green, blue, white)
				c.quad(quad{texture: texture, box: box(0, 0, 32, 32), texels: box(0, 0, 2, 2), color: white})
				c.quad(quad{texture: texture, box: box(32, 32, 64, 64), texels: box(1, 0, 2, 1), color: white})
			}},
			check: func(p *pixels) {
				p.expect("the first texel, top-left", 8, 8, red)
				p.expect("the second texel, top-right", 24, 8, green)
				p.expect("the third texel, bottom-left", 8, 24, blue)
				p.expect("the fourth texel, bottom-right", 24, 24, white)
				p.expect("a region of one texel", 48, 48, green)
			},
		},
		{
			name: "a texture starts transparent black",
			frames: []func(c *canvas){func(c *canvas) {
				texture := c.create(geom.Sz(1, 1))
				c.clear(blue)
				c.quad(quad{texture: texture, box: box(0, 0, 16, 16), texels: box(0, 0, 1, 1), color: white})
			}},
			check: func(p *pixels) {
				p.expect("the screen beneath it", 8, 8, blue)
			},
		},
		{
			name: "a texture keeps its pixels from frame to frame",
			frames: []func(c *canvas){
				func(c *canvas) {
					texture := c.create(geom.Sz(1, 1))
					c.upload(texture, green)
				},
				func(c *canvas) {
					c.quad(quad{texture: c.created(), box: box(0, 0, 16, 16), texels: box(0, 0, 1, 1), color: white})
				},
			},
			check: func(p *pixels) {
				p.expect("uploaded a frame ago", 8, 8, green)
			},
		},
		{
			name: "an upload replaces the whole texture",
			frames: []func(c *canvas){
				func(c *canvas) {
					texture := c.create(geom.Sz(2, 1))
					c.upload(texture, red, red)
				},
				func(c *canvas) {
					c.upload(c.created(), green, blue)
					c.quad(quad{texture: c.created(), box: box(0, 0, 32, 16), texels: box(0, 0, 2, 1), color: white})
				},
			},
			check: func(p *pixels) {
				p.expect("the first texel", 8, 8, green)
				p.expect("the second texel", 24, 8, blue)
			},
		},
		{
			name: "an upload and a draw of a texture never created are skipped",
			frames: []func(c *canvas){func(c *canvas) {
				c.clear(blue)
				c.upload(missing, red)
				c.quad(quad{texture: missing, box: box(0, 0, 16, 16), texels: box(0, 0, 1, 1), color: white})
				c.quad(quad{box: box(32, 0, 48, 16), color: green})
			}},
			check: func(p *pixels) {
				p.expect("the screen beneath the draw skipped", 8, 8, blue)
				p.expect("the draw after it", 40, 8, green)
			},
		},
		{
			name: "a target is drawn into in its own pixels and drawn from in texels from its top-left",
			frames: []func(c *canvas){func(c *canvas) {
				target := c.createTarget(geom.Sz(4, 4))
				c.quad(quad{target: target, box: box(0, 0, 2, 2), color: red})
				c.quad(quad{target: target, box: box(2, 0, 4, 2), color: green})
				c.quad(quad{target: target, box: box(0, 2, 2, 4), color: blue})
				c.quad(quad{texture: target, box: box(0, 0, 32, 32), texels: box(0, 0, 4, 4), color: white})
			}},
			check: func(p *pixels) {
				p.expect("its top-left quarter", 8, 8, red)
				p.expect("its top-right quarter", 24, 8, green)
				p.expect("its bottom-left quarter", 8, 24, blue)
				p.expect("its bottom-right quarter, never drawn into", 24, 24, black)
			},
		},
		{
			name: "a draw into a target leaves the screen as it was",
			frames: []func(c *canvas){func(c *canvas) {
				target := c.createTarget(geom.Sz(16, 16))
				c.clear(blue)
				c.quad(quad{target: target, box: box(0, 0, 16, 16), color: red})
			}},
			check: func(p *pixels) {
				p.expect("the screen where the target was drawn into", 8, 8, blue)
			},
		},
		{
			name: "a target starts transparent black",
			frames: []func(c *canvas){func(c *canvas) {
				target := c.createTarget(geom.Sz(1, 1))
				c.clear(blue)
				c.quad(quad{texture: target, box: box(0, 0, 16, 16), texels: box(0, 0, 1, 1), color: white})
			}},
			check: func(p *pixels) {
				p.expect("the screen beneath it", 8, 8, blue)
			},
		},
		{
			name: "a target keeps its pixels from frame to frame",
			frames: []func(c *canvas){
				func(c *canvas) {
					target := c.createTarget(geom.Sz(1, 1))
					c.quad(quad{target: target, box: box(0, 0, 1, 1), color: green})
				},
				func(c *canvas) {
					c.quad(quad{texture: c.created(), box: box(0, 0, 16, 16), texels: box(0, 0, 1, 1), color: white})
				},
			},
			check: func(p *pixels) {
				p.expect("drawn into a frame ago", 8, 8, green)
			},
		},
		{
			name: "a clear of a target fills it alone, before the draws into it",
			frames: []func(c *canvas){
				func(c *canvas) {
					target := c.createTarget(geom.Sz(2, 1))
					c.quad(quad{target: target, box: box(0, 0, 2, 1), color: blue})
				},
				func(c *canvas) {
					c.clear(blue)
					c.quad(quad{target: c.created(), box: box(1, 0, 2, 1), color: green})
					c.clearTarget(c.created(), red)
					c.quad(quad{texture: c.created(), box: box(0, 0, 32, 16), texels: box(0, 0, 2, 1), color: white})
				},
			},
			check: func(p *pixels) {
				p.expect("the texel cleared", 8, 8, red)
				p.expect("the texel drawn into after the clear", 24, 8, green)
				p.expect("the screen beside it", 48, 8, blue)
			},
		},
		{
			name: "a clear and a draw into a texture never created as a target are skipped",
			frames: []func(c *canvas){func(c *canvas) {
				texture := c.create(geom.Sz(1, 1))
				c.upload(texture, green)
				c.clearTarget(texture, red)
				c.quad(quad{target: texture, box: box(0, 0, 1, 1), color: red})
				c.clearTarget(missing, red)
				c.quad(quad{target: missing, box: box(0, 0, 1, 1), color: red})
				c.quad(quad{texture: texture, box: box(0, 0, 16, 16), texels: box(0, 0, 1, 1), color: white})
			}},
			check: func(p *pixels) {
				p.expect("the texture as uploaded", 8, 8, green)
			},
		},
		{
			name: "a texture and a target freed are drawn from in the frame that frees them",
			frames: []func(c *canvas){func(c *canvas) {
				texture := c.create(geom.Sz(1, 1))
				c.upload(texture, green)
				target := c.createTarget(geom.Sz(1, 1))
				c.clearTarget(target, red)
				c.quad(quad{texture: texture, box: box(0, 0, 16, 16), texels: box(0, 0, 1, 1), color: white})
				c.quad(quad{texture: target, box: box(32, 0, 48, 16), texels: box(0, 0, 1, 1), color: white})
				c.free(texture, target)
			}},
			check: func(p *pixels) {
				p.expect("the texture", 8, 8, green)
				p.expect("the target", 40, 8, red)
			},
		},
		{
			name: "a draw of a texture or a target freed is skipped, as is a free of the zero texture or of one never created",
			frames: []func(c *canvas){
				func(c *canvas) {
					texture := c.create(geom.Sz(1, 1))
					c.upload(texture, green)
					target := c.createTarget(geom.Sz(1, 1))
					c.clearTarget(target, green)
					c.free(texture, target, 0, missing)
				},
				func(c *canvas) {
					texture, target := c.created()-1, c.created()
					c.clear(blue)
					c.quad(quad{texture: texture, box: box(0, 0, 16, 16), texels: box(0, 0, 1, 1), color: white})
					c.quad(quad{texture: target, box: box(16, 0, 32, 16), texels: box(0, 0, 1, 1), color: white})
					c.quad(quad{box: box(32, 0, 48, 16), color: red})
				},
			},
			check: func(p *pixels) {
				p.expect("the screen beneath the texture freed", 8, 8, blue)
				p.expect("the screen beneath the target freed", 24, 8, blue)
				p.expect("the zero texture", 40, 8, red)
			},
		},
		{
			name: "the colors of the corners blend across a triangle, by how near each is",
			frames: []func(c *canvas){func(c *canvas) {
				c.quad(quad{box: box(0, 0, 64, 16), color: white, fading: true})
			}},
			check: func(p *pixels) {
				p.expect("next to the colored corners", 0, 8, color.RGBA{R: 253, G: 253, B: 253, A: 253})
				p.expect("halfway across", 31, 8, color.RGBA{R: 130, G: 130, B: 130, A: 130})
				p.expect("three quarters of the way across", 47, 8, color.RGBA{R: 66, G: 66, B: 66, A: 66})
				p.expect("next to the transparent corners", 63, 8, color.RGBA{R: 2, G: 2, B: 2, A: 2})
			},
		},
		{
			name: "the tint multiplies the texel",
			frames: []func(c *canvas){func(c *canvas) {
				texture := c.create(geom.Sz(1, 1))
				c.upload(texture, color.RGBA{R: 200, G: 100, B: 50, A: 255})
				c.quad(quad{texture: texture, box: box(0, 0, 16, 16), texels: box(0, 0, 1, 1), color: gray})
			}},
			check: func(p *pixels) {
				p.expect("the texel times the tint", 8, 8, color.RGBA{R: 100, G: 50, B: 25, A: 128})
			},
		},
		{
			name: "a draw is premultiplied source over the screen",
			frames: []func(c *canvas){func(c *canvas) {
				c.clear(blue)
				c.quad(quad{box: box(0, 0, 32, 64), color: gray})
			}},
			check: func(p *pixels) {
				p.expect("the source plus the screen times one minus its alpha", 8, 8, color.RGBA{R: 128, G: 128, B: 255, A: 255})
				p.expect("the screen beside it", 48, 8, blue)
			},
		},
		{
			name: "a draw added adds its colors to the target, each channel at most full",
			frames: []func(c *canvas){func(c *canvas) {
				c.clear(color.RGBA{R: 100, G: 200, A: 255})
				c.quad(quad{box: box(0, 0, 32, 16), color: color.RGBA{R: 100, G: 100, B: 40, A: 255}, blend: draw.BlendAdd})
			}},
			check: func(p *pixels) {
				p.expect("the sum of both", 8, 8, color.RGBA{R: 200, G: 255, B: 40, A: 255})
				p.expect("the target beside it", 48, 8, color.RGBA{R: 100, G: 200, A: 255})
			},
		},
		{
			name: "a draw multiplied multiplies the target by its colors where they are opaque",
			frames: []func(c *canvas){func(c *canvas) {
				c.clear(color.RGBA{R: 200, G: 100, B: 255, A: 255})
				c.quad(quad{box: box(0, 0, 16, 16), color: color.RGBA{R: 128, G: 255, A: 255}, blend: draw.BlendMultiply})
				c.quad(quad{box: box(32, 0, 48, 16), color: color.RGBA{R: 64, G: 64, B: 64, A: 128}, blend: draw.BlendMultiply})
			}},
			check: func(p *pixels) {
				p.expect("opaque, the product", 8, 8, color.RGBA{R: 100, G: 100, A: 255})
				p.expect("translucent, the product plus the target times one minus its alpha", 40, 8, color.RGBA{R: 150, G: 75, B: 191, A: 255})
				p.expect("the target beside them", 56, 8, color.RGBA{R: 200, G: 100, B: 255, A: 255})
			},
		},
		{
			name: "a draw is limited to its clip, the part of it past the target cut off",
			frames: []func(c *canvas){func(c *canvas) {
				c.quad(quad{box: box(0, 0, 64, 16), color: red, clip: geom.Bx(geom.Pt(16, 0), geom.Pt(32, 16))})
				c.quad(quad{box: box(0, 32, 64, 48), color: green, clip: geom.Bx(geom.Pt(-16, 24), geom.Pt(8, 40))})
			}},
			check: func(p *pixels) {
				p.expect("before the clip", 8, 8, black)
				p.expect("within the clip", 24, 8, red)
				p.expect("after the clip", 40, 8, black)
				p.expect("within a clip reaching past the screen", 4, 36, green)
				p.expect("beside a clip reaching past the screen", 12, 36, black)
				p.expect("below a clip reaching past the screen", 4, 44, black)
			},
		},
		{
			name: "a clip of no area draws nothing",
			frames: []func(c *canvas){func(c *canvas) {
				c.clear(blue)
				c.quad(quad{box: box(0, 0, 32, 16), color: red, clip: geom.Box[int]{Min: geom.Pt(16, 0), Max: geom.Pt(16, 16)}})
				c.quad(quad{box: box(32, 0, 64, 16), color: red, clip: geom.Box[int]{Min: geom.Pt(56, 16), Max: geom.Pt(40, 0)}})
			}},
			check: func(p *pixels) {
				p.expect("a clip of no width", 15, 8, blue)
				p.expect("a clip of no width, after it", 16, 8, blue)
				p.expect("a clip of its corners swapped", 48, 8, blue)
			},
		},
		{
			name: "a clip of a draw into a target is in the pixels of the target, from its top-left",
			frames: []func(c *canvas){func(c *canvas) {
				target := c.createTarget(geom.Sz(4, 4))
				c.quad(quad{target: target, box: box(0, 0, 4, 4), color: red, clip: geom.Bx(geom.Pt(0, 0), geom.Pt(2, 1))})
				c.quad(quad{texture: target, box: box(0, 0, 32, 32), texels: box(0, 0, 4, 4), color: white})
			}},
			check: func(p *pixels) {
				p.expect("its first texel", 4, 4, red)
				p.expect("its second texel", 12, 4, red)
				p.expect("its third texel, past the clip", 20, 4, black)
				p.expect("the texel below the first, past the clip", 4, 12, black)
			},
		},
		{
			name: "the linear filter blends the texels whose centers surround a point, the edge standing for what lies past it",
			frames: []func(c *canvas){func(c *canvas) {
				texture := c.create(geom.Sz(2, 1))
				c.upload(texture, red, green)
				c.clear(blue)
				c.quad(quad{texture: texture, box: box(0, 0, 64, 16), texels: box(0, 0, 2, 1), color: white, filter: draw.FilterLinear})
			}},
			check: func(p *pixels) {
				p.expect("before the center of the first texel", 0, 8, red)
				p.expect("a quarter of the way to the second", 24, 8, color.RGBA{R: 187, G: 68, A: 255})
				p.expect("three quarters of the way to the second", 40, 8, color.RGBA{R: 60, G: 195, A: 255})
				p.expect("past the center of the last texel", 63, 8, green)
			},
		},
		{
			name: "an effect desaturates the colors drawn toward the gray of their luma, keeping the texels and their filter",
			frames: []func(c *canvas){func(c *canvas) {
				texture := c.create(geom.Sz(2, 1))
				c.upload(texture, red, green)
				c.quad(quad{box: box(0, 0, 16, 16), color: red, effect: draw.Effect{Desaturation: 1}})
				c.quad(quad{box: box(32, 0, 48, 16), color: green, effect: draw.Effect{Desaturation: 0.5}})
				c.quad(quad{texture: texture, box: box(0, 16, 64, 32), texels: box(0, 0, 2, 1), color: white, effect: draw.Effect{Desaturation: 1}})
				c.quad(quad{texture: texture, box: box(0, 32, 64, 48), texels: box(0, 0, 2, 1), color: white, filter: draw.FilterLinear, effect: draw.Effect{Desaturation: 1}})
			}},
			check: func(p *pixels) {
				p.expect("red, gray", 8, 8, color.RGBA{R: 54, G: 54, B: 54, A: 255})
				p.expect("green, halfway to gray", 40, 8, color.RGBA{R: 91, G: 219, B: 91, A: 255})
				p.expect("the first texel, gray", 8, 24, color.RGBA{R: 54, G: 54, B: 54, A: 255})
				p.expect("the second texel, gray", 40, 24, color.RGBA{R: 182, G: 182, B: 182, A: 255})
				p.expect("the texels blended, gray", 24, 40, color.RGBA{R: 88, G: 88, B: 88, A: 255})
			},
		},
	}
}

// box returns the box of the corners.
func box(left, top, right, bottom float32) geom.Box[float32] {
	return geom.Bx(geom.Pt(left, top), geom.Pt(right, bottom))
}
