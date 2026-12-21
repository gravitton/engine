package engine

// Shared is the state the scenes of a game share, such as a profile read from a save: a service of
// the engine, tracked in the setup, so a scene passes its own state alone and the state it shares
// with others is passed once, however many of them are on the stack.
type Shared struct {
	values []Snapshotter
	open   bool
}

// Track adds the value to the state shared: the engine passes it to its stream after the random
// source and before the stack, after the values tracked before it, and restores it with the rest.
// It panics with ErrNotInSetup asked once the setup has returned.
func (s *Shared) Track(value Snapshotter) {
	if !s.open {
		panic(ErrNotInSetup)
	}

	s.values = append(s.values, value)
}

// visit passes visit every value tracked, in the order tracked.
//
//engine:simulation
func (s *Shared) visit(visit func(pointer any)) {
	for _, value := range s.values {
		value.Snapshot(visit)
	}
}
