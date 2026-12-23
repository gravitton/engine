package ui

import (
	"slices"

	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// Layout is what a widget measures and arranges its children through: the theme of the root, and
// the bounds the tree is given in this tick, which the root draws and hit-tests.
type Layout struct {
	theme   *Theme
	entries []entry
	parent  int
	lengths []float64
	clip    geom.Box[float64]
	clipped bool
	popups  []raised
	passing bool
	centers []geom.Point[float64]
	focuses []int
}

// Theme returns the theme of the root.
//
//engine:simulation
func (l *Layout) Theme() *Theme {
	return l.theme
}

// Measure returns the size the widget asks for within the available size.
//
//engine:simulation
func (l *Layout) Measure(widget Widget, available geom.Size[float64]) geom.Size[float64] {
	return widget.Measure(l, available)
}

// Arrange records the bounds of the widget, and an arranger then arranges its children within
// them. A widget is drawn in the order it is arranged, so a child above the widget holding it.
//
//engine:simulation
func (l *Layout) Arrange(widget Widget, bounds geom.Box[float64]) {
	index := len(l.entries)
	l.entries = append(l.entries, entry{widget: widget, bounds: bounds, parent: l.parent, clip: l.clip, clipped: l.clipped, passed: l.passing})

	if arranger, ok := widget.(Arranger); ok {
		parent := l.parent
		l.parent = index
		arranger.Arrange(l, bounds)
		l.parent = parent
	}
}

// arrange lays the tree under the top widget out over the screen in place of the tick before, then
// the popups it holds above it, in the order they are held, each within its popup. A nil top widget
// lays out nothing.
//
//engine:simulation
func (l *Layout) arrange(top Widget, theme *Theme, screen geom.Box[float64]) {
	l.reset(theme)
	if top == nil {
		return
	}

	l.Arrange(top, screen)
	for n := 0; n < len(l.popups); n++ {
		popup, index := l.popups[n].popup, l.popups[n].index
		holder := l.entries[index]
		l.parent, l.passing = index, holder.passed || popup.PassThrough
		popup.arrange(l, holder.bounds, screen)
	}
}

// reset empties the bounds of the tick before, keeping their room.
//
//engine:simulation
func (l *Layout) reset(theme *Theme) {
	l.theme = theme
	l.entries = l.entries[:0]
	l.parent = -1
	l.clip, l.clipped = geom.Box[float64]{}, false
	l.popups, l.passing = l.popups[:0], false
}

// raise keeps the popup whose bounds were recorded last, for its child to be arranged above the
// rest of the tree.
//
//engine:simulation
func (l *Layout) raise(popup *Popup) {
	l.entries[l.parent].raised = true
	l.popups = append(l.popups, raised{popup: popup, index: l.parent})
}

// clipTo clips what is arranged from now on to the bounds, within the clip before, and returns the
// clip before and whether there was one, for restore.
//
//engine:simulation
func (l *Layout) clipTo(bounds geom.Box[float64]) (geom.Box[float64], bool) {
	clip, clipped := l.clip, l.clipped
	l.clip, l.clipped = bounds, true

	if clipped {
		common, ok := clip.ClipBox(bounds)
		if !ok {
			common = geom.BoxFromMin(bounds.Min, geom.Size[float64]{})
		}
		l.clip = common
	}

	return clip, clipped
}

// restore clips what is arranged from now on as clipTo found it.
//
//engine:simulation
func (l *Layout) restore(clip geom.Box[float64], clipped bool) {
	l.clip, l.clipped = clip, clipped
}

// focusableAfter returns the widget that takes the focus after the given one in the order laid out,
// or before it backward, round from the end to the start: the first, or the last backward, for a
// widget not laid out, and nil where none takes it.
//
//engine:simulation
func (l *Layout) focusableAfter(widget Widget, backward bool) Widget {
	count := len(l.entries)
	start, step := l.indexOf(widget), 1

	if backward {
		step = -1
		if start < 0 {
			start = count
		}
	}

	for n := 1; n <= count; n++ {
		entry := l.entries[((start+step*n)%count+count)%count]

		if l.isFocusable(entry.widget) {
			return entry.widget
		}
	}

	return nil
}

// focusableToward returns the widget that takes the focus nearest the given one in the direction,
// as Toward finds it among the centers of those laid out, kept in the scratch of the layout: the
// first that takes it for a widget not laid out, and the given one where none lies that way.
//
//engine:simulation
func (l *Layout) focusableToward(widget Widget, direction geom.Vector[float64]) Widget {
	from := l.indexOf(widget)
	if from < 0 {
		return l.focusableAfter(nil, false)
	}

	l.centers, l.focuses = l.centers[:0], l.focuses[:0]
	for i, entry := range l.entries {
		if i != from && l.isFocusable(entry.widget) {
			l.centers = append(l.centers, entry.bounds.Center())
			l.focuses = append(l.focuses, i)
		}
	}

	nearest := Toward(l.entries[from].bounds.Center(), l.centers, direction)
	if nearest < 0 {
		return widget
	}

	return l.entries[l.focuses[nearest]].widget
}

// reveal scrolls every scroll holding the widget, from the nearest out, the least that shows the
// widget with the margin around it, from the next tick on; it does nothing for a widget not laid
// out, and stops at a popup, which no scroll moves.
//
//engine:simulation
func (l *Layout) reveal(widget Widget, margin float64) {
	index := l.indexOf(widget)
	if index < 0 {
		return
	}

	box := l.entries[index].bounds.Outset(geom.PadU(margin))
	for parent := l.entries[index].parent; parent >= 0; parent = l.entries[parent].parent {
		if l.entries[parent].raised {
			return
		}
		if scroll, ok := l.entries[parent].widget.(*Scroll); ok {
			box = scroll.reveal(box, l.entries[parent].bounds, l.entries[parent+1].bounds.Min.Y)
		}
	}
}

// isFocusable reports whether the widget takes the focus now: a handler that is focusable.
//
//engine:simulation
func (l *Layout) isFocusable(widget Widget) bool {
	focusable, ok := widget.(Focusable)
	_, handles := widget.(Handler)

	return ok && handles && focusable.IsFocusable()
}

// reserve returns the index of the first of the given number of lengths of zero put at the end of
// the scratch of the layout, kept until the release of that index; a widget measuring or arranging
// within reserves after it, so the lengths are read by their index.
//
//engine:simulation
func (l *Layout) reserve(count int) int {
	base := len(l.lengths)
	l.lengths = append(l.lengths, make([]float64, count)...)

	return base
}

// release drops the lengths reserved from the index on, keeping their room.
//
//engine:simulation
func (l *Layout) release(base int) {
	l.lengths = l.lengths[:base]
}

// handlerAt returns the index of the entry of the handler drawn topmost at the point, or -1 where
// none is.
//
//engine:simulation
func (l *Layout) handlerAt(point geom.Point[float64]) int {
	for i, entry := range slices.Backward(l.entries) {
		if _, ok := entry.widget.(Handler); ok && !entry.passed && entry.bounds.Contains(point) && entry.shows(point) {
			return i
		}
	}

	return -1
}

// indexOf returns the index of the entry of the widget, or -1 where the tick laid out no such
// widget.
//
//engine:simulation
func (l *Layout) indexOf(widget Widget) int {
	for i, entry := range l.entries {
		if entry.widget == widget {
			return i
		}
	}

	return -1
}

// entry is a widget, the bounds it was given, the index of the entry of the widget holding it, or
// -1 for the top widget, the box it is clipped to where a scroll holds it, whether the pointer
// passes through it, and whether it is a popup, its child arranged above the rest.
type entry struct {
	widget  Widget
	bounds  geom.Box[float64]
	parent  int
	clip    geom.Box[float64]
	clipped bool
	passed  bool
	raised  bool
}

// raised is a popup and the index of its entry.
type raised struct {
	popup *Popup
	index int
}

// shows reports whether the point lies where the entry is shown: anywhere unclipped, and within its
// clip otherwise.
//
//engine:simulation
func (e entry) shows(point geom.Point[float64]) bool {
	return !e.clipped || e.clip.Contains(point)
}

// clipOf returns the clip of the entry in whole points, the whole target for none.
func (e entry) clipOf() draw.Clip {
	if !e.clipped {
		return draw.Clip{}
	}

	return draw.ClipTo(e.clip.Int())
}

// isHidden reports whether the entry is clipped to no area at all.
func (e entry) isHidden() bool {
	return e.clipped && (e.clip.Width() <= 0 || e.clip.Height() <= 0)
}
