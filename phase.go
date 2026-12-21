package engine

// phase is the part of a frame the engine runs, which every service points to and reads before
// what a tick or a draw must not ask; a service made elsewhere points to none and is in no phase.
type phase struct {
	ticking bool
	unseen  bool
	drawing bool
}

// isTicking reports whether the engine runs a tick.
func (p *phase) isTicking() bool {
	return p != nil && p.ticking
}

// isUnseen reports whether the ticks the engine runs are unseen, fast forwarded or run again.
func (p *phase) isUnseen() bool {
	return p != nil && p.unseen
}

// isDrawing reports whether the engine draws the scenes or gives the watchers the frame.
func (p *phase) isDrawing() bool {
	return p != nil && p.drawing
}
