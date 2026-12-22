//engine:simulation

package ui

import (
	"reflect"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/snapshot"
)

const (
	// treeOffset and treePrime are the offset basis and the prime of 64-bit FNV-1a, which hashes
	// the shape of a tree.
	treeOffset = 14695981039346656037
	treePrime  = 1099511628211
)

// tree walks the widgets of a root for its snapshot: it passes on the state of each, and measures
// the shape they make. The zero value is ready to use.
type tree struct {
	hash      uint64
	measuring bool
	layout    snapshot.Stream
	shaping   func(pointer any)
	visiting  func(pointer any)
	walking   func(widget Widget)
	owner     *tree
}

// shapeOf returns the hash of the shape of the tree under the top widget: the type of every widget,
// how many it holds, and the layout of the values each passes.
func (t *tree) shapeOf(top Widget) uint64 {
	t.bind()
	t.layout, t.hash, t.measuring = snapshot.HashLayout(), treeOffset, true
	t.visit(top, t.shaping)
	t.measuring = false

	return t.hash ^ t.layout.Sum()
}

// visit passes visit the state of every widget under the top one that is a Snapshotter, the top one
// among them, each before those it holds.
func (t *tree) visit(top Widget, visit func(pointer any)) {
	t.bind()
	if top == nil {
		return
	}

	t.visiting = visit
	t.walk(top)
	t.visiting = nil
}

// bind binds the walk and the stream of the shape to this tree, once and again for a copy of
// another, so a visit allocates nothing after the first.
func (t *tree) bind() {
	if t.owner == t {
		return
	}

	t.owner, t.walking, t.shaping = t, t.walk, t.layout.Visit
}

// walk passes the widget to the visit of the walk where it is a Snapshotter, then walks every
// widget it holds, mixing the type of the widget and the bounds of what it holds into the shape of
// the tree as it measures it.
func (t *tree) walk(widget Widget) {
	if t.measuring {
		t.mix(reflect.TypeOf(widget).String())
	}
	if snapshotter, ok := widget.(engine.Snapshotter); ok {
		snapshotter.Snapshot(t.visiting)
	}
	if container, ok := widget.(Container); ok {
		t.mixIfMeasuring("(")
		container.VisitChildren(t.walking)
		t.mixIfMeasuring(")")
	}
}

// mixIfMeasuring mixes the text into the shape of the tree while the walk measures it.
func (t *tree) mixIfMeasuring(text string) {
	if t.measuring {
		t.mix(text)
	}
}

// mix mixes the bytes of the text into the shape of the tree, by 64-bit FNV-1a, the same on every
// architecture.
func (t *tree) mix(text string) {
	for i := range len(text) {
		t.hash = (t.hash ^ uint64(text[i])) * treePrime
	}
}
