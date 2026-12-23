package ui

import (
	"math"

	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// Scroll is one child seen through the scroll, moved up by the offset, and the bar beside it while
// the child is longer than the scroll: a list or a log longer than the room it has. The wheel over
// it scrolls it, and so does the focus given to a widget it holds, but by a press, to show the
// widget. It is exactly its size on each axis where that is positive, and what the child asks for,
// with the bar beside it, on an axis of zero.
type Scroll struct {
	// Child is the widget scrolled.
	Child Widget
	// Size is the size of the scroll on each axis where it is positive.
	Size geom.Size[float64]
	// Offset is how far the child is scrolled up, in points, kept by the tick between nothing and
	// how far the child passes the scroll.
	Offset float64
	// Style replaces the scroll style of the theme.
	Style *ScrollStyle

	extent float64
	height float64
}

// Measure returns the size on each axis where it is positive, and on the others the size the child
// asks for within the width the bar leaves it, with the bar beside it.
//
//engine:simulation
func (s *Scroll) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	bar := s.style(layout.Theme()).Width
	width := s.fixed(s.Size.Width, available.Width)

	var size geom.Size[float64]
	if s.Child != nil {
		size = layout.Measure(s.Child, geom.Sz(max(width-bar, 0), math.Inf(1))).GrowXY(bar, 0)
	}

	return geom.Sz(s.fixed(s.Size.Width, size.Width), s.fixed(s.Size.Height, size.Height))
}

// Arrange places the child at the width the bar leaves and the height it asks for, moved up by the
// offset kept within how far the child passes the scroll, and clips it to the bounds of the
// scroll.
//
//engine:simulation
func (s *Scroll) Arrange(layout *Layout, bounds geom.Box[float64]) {
	s.height = bounds.Height()
	if s.Child == nil {
		s.extent = 0
		return
	}

	width := max(bounds.Width()-s.style(layout.Theme()).Width, 0)
	s.extent = layout.Measure(s.Child, geom.Sz(width, math.Inf(1))).Height
	s.Offset = s.clamp(s.Offset)

	clip, clipped := layout.clipTo(bounds)
	layout.Arrange(s.Child, geom.BoxFromMin(bounds.Min.AddXY(0, -s.Offset).Round(), geom.Sz(width, s.extent)))
	layout.restore(clip, clipped)
}

// VisitChildren passes visit the child, where there is one.
//
//engine:simulation
func (s *Scroll) VisitChildren(visit func(widget Widget)) {
	if s.Child != nil {
		visit(s.Child)
	}
}

// Draw records the bar along the right edge of the bounds and the thumb over the part of it the
// scroll shows, while the child is longer than the scroll.
func (s *Scroll) Draw(painter *Painter, bounds geom.Box[float64], _ State) {
	if s.extent <= bounds.Height() {
		return
	}

	style := s.style(painter.Theme())
	bar := geom.BoxFromMinMax(geom.Pt(bounds.Max.X-style.Width, bounds.Min.Y), bounds.Max)
	shown := bounds.Height() / s.extent
	top := float64(bar.Height()*(s.Offset/s.extent)) + bar.Min.Y
	thumb := geom.BoxFromMin(geom.Pt(bar.Min.X, top), geom.Sz(bar.Width(), float64(bar.Height()*shown)))

	painter.NineSlice(style.Bar, bar, painter.Style(draw.Color{}))
	painter.NineSlice(style.Thumb, thumb, painter.Style(draw.Color{}))
}

// Handle scrolls the child by the wheel, a step a notch, and stops the scroll where it moved the
// child, leaving it to the scrolls holding this one at either end.
//
//engine:simulation
func (s *Scroll) Handle(event *Event) {
	if event.Kind != EventScroll {
		return
	}

	step := s.style(event.Theme()).Step
	offset := s.clamp(s.Offset - float64(event.Wheel.Y*step))
	if offset == s.Offset {
		return
	}

	event.Stop()
	s.Offset = offset
}

// Snapshot passes visit how far the child is scrolled.
//
//engine:simulation
func (s *Scroll) Snapshot(visit func(pointer any)) {
	visit(&s.Offset)
}

// reveal scrolls the child the least that brings the box, within the child arranged at the top, into
// view, its top where it is taller than the scroll, and returns the box moved to where it then lies
// in the bounds of the scroll.
//
//engine:simulation
func (s *Scroll) reveal(box, bounds geom.Box[float64], top float64) geom.Box[float64] {
	from, to := box.Min.Y-top, box.Max.Y-top
	s.Offset = s.clamp(min(max(s.Offset, to-s.height), from))

	return box.Translate(geom.Vec(0, bounds.Min.Y-s.Offset-top))
}

// style returns the style of the scroll, its own or the theme's.
//
//engine:simulation
func (s *Scroll) style(theme *Theme) *ScrollStyle {
	if s.Style != nil {
		return s.Style
	}

	return &theme.Scroll
}

// clamp returns the offset kept between nothing and how far the child passes the scroll as the
// tick arranged it, whichever handler under it the wheel went to.
//
//engine:simulation
func (s *Scroll) clamp(offset float64) float64 {
	return min(max(offset, 0), max(s.extent-s.height, 0))
}

// fixed returns the length of the size on an axis where it is positive, and the other length
// otherwise.
//
//engine:simulation
func (s *Scroll) fixed(length, other float64) float64 {
	if length > 0 {
		return length
	}

	return other
}
