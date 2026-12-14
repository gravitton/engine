//engine:simulation

package ui

import (
	"slices"

	geom "github.com/gravitton/geometry"
)

// Layout is what a widget measures and arranges its children through: the theme of the root, and
// the bounds the tree is given in this tick, which the root draws and hit-tests.
type Layout struct {
	theme   *Theme
	entries []entry
	parent  int
	lengths []float64
}

// Theme returns the theme of the root.
func (l *Layout) Theme() *Theme {
	return l.theme
}

// Measure returns the size the widget asks for within the available size.
func (l *Layout) Measure(widget Widget, available geom.Size[float64]) geom.Size[float64] {
	return widget.Measure(l, available)
}

// Arrange gives the widget its bounds, and an arranger then arranges its children within them. A
// widget is drawn in the order it is arranged, so a child above the widget holding it.
func (l *Layout) Arrange(widget Widget, bounds geom.Box[float64]) {
	index := len(l.entries)
	l.entries = append(l.entries, entry{widget: widget, bounds: bounds, parent: l.parent})

	if arranger, ok := widget.(Arranger); ok {
		parent := l.parent
		l.parent = index
		arranger.Arrange(l, bounds)
		l.parent = parent
	}
}

// reset empties the bounds of the tick before, keeping their room.
func (l *Layout) reset(theme *Theme) {
	l.theme = theme
	l.entries = l.entries[:0]
	l.parent = -1
}

// reserve returns the index of the first of the given number of lengths of zero put at the end of
// the scratch of the layout, kept until the release of that index; a widget measuring or arranging
// within reserves after it, so the lengths are read by their index.
func (l *Layout) reserve(count int) int {
	base := len(l.lengths)
	l.lengths = append(l.lengths, make([]float64, count)...)

	return base
}

// release drops the lengths reserved from the index on, keeping their room.
func (l *Layout) release(base int) {
	l.lengths = l.lengths[:base]
}

// handlerAt returns the index of the entry of the handler drawn topmost at the point, or -1 where
// none is.
func (l *Layout) handlerAt(point geom.Point[float64]) int {
	for i, entry := range slices.Backward(l.entries) {
		if _, ok := entry.widget.(Handler); ok && entry.bounds.Contains(point) {
			return i
		}
	}

	return -1
}

// indexOf returns the index of the entry of the widget, or -1 where the tick laid out no such
// widget.
func (l *Layout) indexOf(widget Widget) int {
	for i, entry := range l.entries {
		if entry.widget == widget {
			return i
		}
	}

	return -1
}

// entry is a widget, the bounds it was given, and the index of the entry of the widget holding it,
// or -1 for the top widget.
type entry struct {
	widget Widget
	bounds geom.Box[float64]
	parent int
}
