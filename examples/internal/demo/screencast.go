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

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	// frameTicks is how many frames of the game make one frame of a screencast by default.
	frameTicks = 2
	// paletteColors is how many colors a GIF holds beside the one left transparent.
	paletteColors = 255
)

// Screencast is the frames of a scripted run of a game, written as a looping GIF: one of every few
// frames the game runs, each shown for as long as they last. It watches the game, so the script
// runs the frames through the game, its steps and gestures, and through the glides of the
// screencast.
type Screencast struct {
	game   *enginetest.Game
	every  int
	frames []*image.RGBA
	ticks  int
}

// NewScreencast returns an empty screencast watching the game, in place of any watch it had, that
// keeps one of every two frames the game runs.
func NewScreencast(g *enginetest.Game) *Screencast {
	return NewScreencastEvery(g, frameTicks)
}

// NewScreencastEvery returns an empty screencast watching the game, in place of any watch it had,
// that keeps one of every given number of frames the game runs, every frame for a number below one.
func NewScreencastEvery(g *enginetest.Game, frames int) *Screencast {
	s := &Screencast{game: g, every: max(frames, 1)}
	g.Watch = s.keep

	return s
}

// Glide moves the cursor from where it is to the point in a straight line over the given number of
// frames.
func (s *Screencast) Glide(to geom.Point[float64], frames int) {
	from := s.game.Input.Cursor
	for i := range frames {
		s.game.Input.Cursor = from.Lerp(to, float64(i+1)/float64(frames))
		s.game.Step(1)
	}
}

// Drag holds the mouse button where the cursor is, glides the cursor to the point over the given
// number of frames and lets the button go for the next.
func (s *Screencast) Drag(button input.MouseButton, to geom.Point[float64], frames int) {
	s.game.Input.MouseButtons = s.game.Input.MouseButtons.Add(button)
	s.Glide(to, frames)
	s.game.Input.MouseButtons = s.game.Input.MouseButtons.Difference(input.SetOf(button))
	s.game.Step(1)
}

// Encode writes the screencast to the writer as a GIF looping forever, in the colors it shows most,
// a frame equal to the one before it shown longer in its place, or returns ErrEnded for a
// screencast of no frame.
func (s *Screencast) Encode(w io.Writer) error {
	if len(s.frames) == 0 {
		return ErrEnded
	}

	changes := s.changes()
	palette := s.palette(changes)
	picture := &gif.GIF{}
	for i, frame := range s.frames {
		if changes[i].Empty() {
			picture.Delay[len(picture.Delay)-1] += s.delay(i)

			continue
		}

		picture.Image = append(picture.Image, palette.paletted(frame, s.previous(i), changes[i]))
		picture.Delay = append(picture.Delay, s.delay(i))
		picture.Disposal = append(picture.Disposal, gif.DisposalNone)
	}

	return gif.EncodeAll(w, picture)
}

// keep keeps the picture of one of every few frames the game runs.
func (s *Screencast) keep(picture *image.RGBA) {
	s.ticks++
	if s.ticks%s.every == 0 {
		s.frames = append(s.frames, picture)
	}
}

// previous returns the frame before the one at the index, nil before the first.
func (s *Screencast) previous(index int) *image.RGBA {
	if index == 0 {
		return nil
	}

	return s.frames[index-1]
}

// changes returns the part of each frame that differs from the frame before it, the whole of the
// first.
func (s *Screencast) changes() []image.Rectangle {
	changes := make([]image.Rectangle, len(s.frames))
	for i, frame := range s.frames {
		if i == 0 {
			changes[i] = frame.Bounds()

			continue
		}

		changes[i] = s.changed(s.frames[i-1], frame)
	}

	return changes
}

// changed returns the smallest rectangle holding every pixel the frames differ in, empty where
// they differ in none.
func (s *Screencast) changed(before, after *image.RGBA) image.Rectangle {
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
func (s *Screencast) palette(changes []image.Rectangle) palette {
	counts := map[color.RGBA]int{}
	for i, frame := range s.frames {
		for y := changes[i].Min.Y; y < changes[i].Max.Y; y++ {
			for x := changes[i].Min.X; x < changes[i].Max.X; x++ {
				counts[frame.RGBAAt(x, y)]++
			}
		}
	}

	shown := slices.SortedFunc(maps.Keys(counts), func(first, second color.RGBA) int {
		return cmp.Or(cmp.Compare(counts[second], counts[first]), cmp.Compare(s.value(first), s.value(second)))
	})
	colors := make(color.Palette, 0, min(len(shown), paletteColors))
	for _, c := range shown[:min(len(shown), paletteColors)] {
		colors = append(colors, c)
	}

	return palette{colors: colors, indices: map[color.RGBA]uint8{}}
}

// value returns the color packed into one number, which orders colors shown as often.
func (s *Screencast) value(c color.RGBA) uint32 {
	return uint32(c.R)<<24 | uint32(c.G)<<16 | uint32(c.B)<<8 | uint32(c.A)
}

// delay returns how long the frame at the index is shown, in hundredths of a second: from where
// the frame before it ends to where it ends, each rounded, so the delays add up to the time the
// frames last.
func (s *Screencast) delay(index int) int {
	return s.end(index) - s.end(index-1)
}

// end returns the hundredth of a second the frame at the index ends at, rounded.
func (s *Screencast) end(index int) int {
	return ((index+1)*s.every*100 + clock.TickRate/2) / clock.TickRate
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
