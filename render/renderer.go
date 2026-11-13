package render

import "github.com/gravitton/engine/driver"

// Renderer owns a list and flushes it into the frame of a driver. Whatever runs the frame loop
// keeps the renderer and hands the list alone to what draws. The zero value is a renderer with an
// empty list, ready to use.
type Renderer struct {
	list List
}

// List returns the list the frame records into, the same one every frame.
func (r *Renderer) List() *List {
	return &r.list
}

// Flush appends what the list recorded to the frame, in the order recorded, and empties the
// list, keeping its capacity.
func (r *Renderer) Flush(frame *driver.Frame) {
	frame.Clears = append(frame.Clears, r.list.clears...)

	r.list.reset()
}
