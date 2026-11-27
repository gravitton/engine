package demo

import (
	"bytes"
	"cmp"
	"image"
	"image/color"
	"image/gif"
	"io"
	"maps"
	"slices"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	// frameTicks is how many frames of the game make one frame of an animation.
	frameTicks = 2
	// paletteColors is how many colors a GIF holds beside the one left transparent.
	paletteColors = 255
)

// Animation is the frames of a scripted run of a game, written as a looping GIF: one of every two
// frames the game runs, shown for as long as the two last. The script moves the game through the
// methods of the animation, which run its frames, or through the input of the game between them.
type Animation struct {
	game   *enginetest.Game
	frames []*image.RGBA
	ticks  int
}

// NewAnimation returns an empty animation of the game.
func NewAnimation(g *enginetest.Game) *Animation {
	return &Animation{game: g}
}

// Step runs the given number of frames of the game.
func (a *Animation) Step(frames int) {
	for range frames {
		a.ticks++
		if a.ticks%frameTicks == 0 {
			a.capture()

			continue
		}

		a.game.Step(1)
	}
}

// Glide moves the cursor from where it is to the point in a straight line over the given number of
// frames.
func (a *Animation) Glide(to geom.Point[float64], frames int) {
	from := a.game.Input.Cursor
	for i := range frames {
		a.game.Input.Cursor = from.Lerp(to, float64(i+1)/float64(frames))
		a.Step(1)
	}
}

// Press holds the key for a frame and lets it go for the next.
func (a *Animation) Press(key input.Key) {
	a.Hold(key, 1)
}

// Hold holds the key for the given number of frames and lets it go for the next.
func (a *Animation) Hold(key input.Key, frames int) {
	a.game.Input.Keys = a.game.Input.Keys.Add(key)
	a.Step(frames)
	a.game.Input.Keys = a.game.Input.Keys.Difference(input.SetOf(key))
	a.Step(1)
}

// Click moves the cursor to the point, holds the mouse button there for a frame and lets it go for
// the next.
func (a *Animation) Click(button input.MouseButton, point geom.Point[float64]) {
	a.game.Input.Cursor = point
	a.game.Input.MouseButtons = a.game.Input.MouseButtons.Add(button)
	a.Step(1)
	a.game.Input.MouseButtons = a.game.Input.MouseButtons.Difference(input.SetOf(button))
	a.Step(1)
}

// Drag holds the mouse button where the cursor is, glides the cursor to the point over the given
// number of frames and lets the button go for the next.
func (a *Animation) Drag(button input.MouseButton, to geom.Point[float64], frames int) {
	a.game.Input.MouseButtons = a.game.Input.MouseButtons.Add(button)
	a.Glide(to, frames)
	a.game.Input.MouseButtons = a.game.Input.MouseButtons.Difference(input.SetOf(button))
	a.Step(1)
}

// Scroll scrolls the wheel up the notches for a frame, down for a negative number.
func (a *Animation) Scroll(notches float64) {
	a.game.Input.Wheel = geom.Vec(0, notches)
	a.Step(1)
	a.game.Input.Wheel = geom.Vector[float64]{}
}

// Encode writes the animation to the writer as a GIF looping forever, in the colors it shows most,
// a frame equal to the one before it shown longer in its place, or returns ErrEnded for an
// animation of no frame.
func (a *Animation) Encode(w io.Writer) error {
	if len(a.frames) == 0 {
		return ErrEnded
	}

	changes := a.changes()
	palette := a.palette(changes)
	picture := &gif.GIF{}
	for i, frame := range a.frames {
		if changes[i].Empty() {
			picture.Delay[len(picture.Delay)-1] += a.delay(i)

			continue
		}

		picture.Image = append(picture.Image, palette.paletted(frame, a.previous(i), changes[i]))
		picture.Delay = append(picture.Delay, a.delay(i))
		picture.Disposal = append(picture.Disposal, gif.DisposalNone)
	}

	return gif.EncodeAll(w, picture)
}

// capture runs a frame of the game and keeps its picture, none of a game that ended.
func (a *Animation) capture() {
	if frame := a.game.Capture(); frame != nil {
		a.frames = append(a.frames, frame)
	}
}

// previous returns the frame before the one at the index, nil before the first.
func (a *Animation) previous(index int) *image.RGBA {
	if index == 0 {
		return nil
	}

	return a.frames[index-1]
}

// changes returns the part of each frame that differs from the frame before it, the whole of the
// first.
func (a *Animation) changes() []image.Rectangle {
	changes := make([]image.Rectangle, len(a.frames))
	for i, frame := range a.frames {
		if i == 0 {
			changes[i] = frame.Bounds()

			continue
		}

		changes[i] = a.changed(a.frames[i-1], frame)
	}

	return changes
}

// changed returns the smallest rectangle holding every pixel the frames differ in, empty where
// they differ in none.
func (a *Animation) changed(before, after *image.RGBA) image.Rectangle {
	var changed image.Rectangle
	bounds := after.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		start, end := after.PixOffset(bounds.Min.X, y), after.PixOffset(bounds.Max.X, y)
		was, is := before.Pix[start:end], after.Pix[start:end]
		if bytes.Equal(was, is) {
			continue
		}

		first, last := 0, len(is)-1
		for was[first] == is[first] {
			first++
		}
		for was[last] == is[last] {
			last--
		}
		changed = changed.Union(image.Rect(bounds.Min.X+first/4, y, bounds.Min.X+last/4+1, y+1))
	}

	return changed
}

// palette returns the palette of the colors the changes show most, most first, a color shown as
// often as another after it by its value, as many as a GIF holds but the one left transparent.
func (a *Animation) palette(changes []image.Rectangle) palette {
	counts := map[color.RGBA]int{}
	for i, frame := range a.frames {
		for y := changes[i].Min.Y; y < changes[i].Max.Y; y++ {
			for x := changes[i].Min.X; x < changes[i].Max.X; x++ {
				counts[frame.RGBAAt(x, y)]++
			}
		}
	}

	shown := slices.SortedFunc(maps.Keys(counts), func(first, second color.RGBA) int {
		return cmp.Or(cmp.Compare(counts[second], counts[first]), cmp.Compare(a.value(first), a.value(second)))
	})
	colors := make(color.Palette, 0, min(len(shown), paletteColors))
	for _, c := range shown[:min(len(shown), paletteColors)] {
		colors = append(colors, c)
	}

	return palette{colors: colors, indices: map[color.RGBA]uint8{}}
}

// value returns the color packed into one number, which orders colors shown as often.
func (a *Animation) value(c color.RGBA) uint32 {
	return uint32(c.R)<<24 | uint32(c.G)<<16 | uint32(c.B)<<8 | uint32(c.A)
}

// delay returns how long the frame at the index is shown, in hundredths of a second: from where
// the frame before it ends to where it ends, each rounded, so the delays add up to the time the
// frames last.
func (a *Animation) delay(index int) int {
	return a.end(index) - a.end(index-1)
}

// end returns the hundredth of a second the frame at the index ends at, rounded.
func (a *Animation) end(index int) int {
	return ((index+1)*frameTicks*100 + engine.TickRate/2) / engine.TickRate
}

// palette is the colors of a GIF and the index of every color met, of the palette color nearest it.
// The index before the first color is transparent, a pixel the frame before shows unchanged: the
// GIF takes the first color of no alpha for it, which a frame nothing is drawn on also shows.
type palette struct {
	colors  color.Palette
	indices map[color.RGBA]uint8
}

// paletted returns the part of the frame within the bounds in the colors of the palette, a pixel
// equal in the frame before it, if any, transparent.
func (p palette) paletted(frame, previous *image.RGBA, bounds image.Rectangle) *image.Paletted {
	paletted := image.NewPaletted(bounds, append(color.Palette{color.RGBA{}}, p.colors...))
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := frame.RGBAAt(x, y)
			if previous != nil && previous.RGBAAt(x, y) == c {
				paletted.SetColorIndex(x, y, 0)

				continue
			}

			paletted.SetColorIndex(x, y, p.index(c))
		}
	}

	return paletted
}

// index returns the index of the palette color nearest the color, after the transparent one.
func (p palette) index(c color.RGBA) uint8 {
	if index, ok := p.indices[c]; ok {
		return index
	}

	index := uint8(p.colors.Index(c) + 1)
	p.indices[c] = index

	return index
}
