package ui

import geom "github.com/gravitton/geometry"

// Popup is one child above the rest of the interface, drawn over it and hit before it, beside a box
// and within the screen: a tooltip, a card about what is pointed at, a menu. It stands on its side
// of the box, or on the opposite one where the screen has no room for it there but has on the
// other, and is then moved the least that keeps it within the screen. It takes no room where it
// sits in the tree and no scroll holding it clips it; a popup within a popup lies above it.
type Popup struct {
	// Child is the widget above the rest, at the size it asks for.
	Child Widget
	// Beside is the box the child stands beside, in the coordinates of the screen, such as that of
	// a thing of the scene under the interface; the zero box is the bounds the popup is given,
	// which an Overlay makes those of a widget next to it.
	Beside geom.Box[float64]
	// Side is the side of the box the child stands on, the right one for zero, with the middle of
	// the child at that of the side, or a corner of it; geom.DirectionNone centers the child over
	// the box.
	Side geom.Direction
	// Gap is the space between the box and the child.
	Gap float64
	// Margin is the space kept between the child and the edges of the screen.
	Margin float64
	// PassThrough is whether the pointer passes through the child to what lies under it, so a
	// tooltip over the widget it tells about does not take the pointer from it.
	PassThrough bool
}

// Measure returns no size: a popup takes no room among its siblings.
//
//engine:simulation
func (p *Popup) Measure(*Layout, geom.Size[float64]) geom.Size[float64] {
	return geom.Size[float64]{}
}

// Arrange leaves the child to the layout, which places it once the rest of the tree is.
//
//engine:simulation
func (p *Popup) Arrange(layout *Layout, _ geom.Box[float64]) {
	if p.Child != nil {
		layout.raise(p)
	}
}

// VisitChildren passes visit the child, where there is one.
//
//engine:simulation
func (p *Popup) VisitChildren(visit func(widget Widget)) {
	if p.Child != nil {
		visit(p.Child)
	}
}

// Draw records nothing: a popup is only where its child is.
func (p *Popup) Draw(*Painter, geom.Box[float64], State) {
}

// arrange places the child beside the box within the screen, given the bounds of the popup.
//
//engine:simulation
func (p *Popup) arrange(layout *Layout, bounds, screen geom.Box[float64]) {
	room := screen.Inset(geom.PadU(p.Margin))
	child := geom.BoxFromSize(layout.Measure(p.Child, room.Size().AtLeastZero()))

	beside := p.Beside
	if beside == (geom.Box[float64]{}) {
		beside = bounds
	}
	beside = beside.Outset(geom.PadU(p.Gap))

	side, other := p.Side, p.Side.Opposite()
	placed, opposite := child.AlignTo(other, beside.Anchor(side)), child.AlignTo(side, beside.Anchor(other))
	if p.passes(placed, room, side) && !p.passes(opposite, room, other) {
		placed = opposite
	}
	placed = placed.Clamp(room)

	layout.Arrange(p.Child, geom.BoxFromMin(placed.Min.Round(), child.Size()))
}

// passes reports whether the box passes the edge of the room on the side.
//
//engine:simulation
func (p *Popup) passes(box, room geom.Box[float64], side geom.Direction) bool {
	return box.Center().Subtract(box.Clamp(room).Center()).Dot(side.Unit[float64]()) > 0
}
