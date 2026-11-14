package render

import (
	"slices"

	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// Renderer owns a list and flushes it into the frame of a driver. Whatever runs the frame loop
// keeps the renderer and hands the list alone to what draws. The zero value is a renderer with an
// empty list, ready to use.
type Renderer struct {
	list List
	keys []sortKey
}

// List returns the list of the renderer, the same one every frame.
func (r *Renderer) List() *List {
	return &r.list
}

// Resize sets the size of the screen the list reports.
func (r *Renderer) Resize(screen geom.Size[int]) {
	r.list.screen = screen
}

// Flush appends what the list recorded to the frame and empties the list, keeping its capacity.
//
// The clears keep the order they were recorded in. The sprites follow their layer, then their
// order, then the order they were recorded in, and run in as few draws as their vertices fit.
func (r *Renderer) Flush(frame *driver.Frame) {
	frame.Clears = append(frame.Clears, r.list.clears...)

	r.keys = slices.Grow(r.keys[:0], len(r.list.commands))[:len(r.list.commands)]
	for i := range r.keys {
		r.keys[i] = r.list.commands[i].sortKey(i)
	}
	slices.SortFunc(r.keys, sortKey.compare)

	for _, k := range r.keys {
		r.list.commands[k.index()].batch(frame)
	}

	r.list.reset()
}
