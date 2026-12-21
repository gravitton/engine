package engine

import "github.com/gravitton/engine/snapshot"

// Hash returns the hash of the values state passes its visitor, hashed as the engine hashes the
// state of a tick: the same for equal values on every architecture, so a part of a game that
// replays itself from its own input checks each tick of it as the engine checks a replay. It
// allocates. It panics with snapshot.ErrNotPointer and snapshot.ErrNotPlain for a value passed that
// is no pointer or no plain data.
//
//engine:simulation
func Hash(state func(visit func(pointer any))) uint64 {
	var stream snapshot.Stream
	state(stream.Visit)

	return stream.Sum()
}
