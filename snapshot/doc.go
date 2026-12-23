// Package snapshot visits the state of a simulation, value by value, through a [Stream]: whatever
// owns state passes every value of it to the stream in a fixed order, and the stream hashes the
// values, captures them, or restores a capture into them.
//
// State is plain data: booleans and numbers, and arrays and structs of them, with no pointer,
// slice, string, map, interface, channel or function anywhere within, and strings on their own.
// [Stream.Value] visits one value of plain data, [Stream.Slice] a slice of such values, its length
// with its elements, [Stream.Text] a string, its length with its bytes, and [Stream.Visit] any of
// them through a pointer held as any, so a stream is passed as a func(pointer any) to code that
// names no type of this package; each panics with [ErrNotPlain] for a value or elements of any
// other, naming the field that is not, and Visit with [ErrNotPointer] for anything but a pointer.
//
// The hash reads every number in little-endian order, an int or a uint as 64 bits whatever its
// size and every NaN as one, never the bytes between the fields of a struct, so equal state hashes
// the same on every architecture. A [Capture] holds the numbers as they lie in memory, to be restored by the same
// process alone, and the type of every value, so a restore into other values than were captured
// fails with [ErrMismatch].
//
// A [Group] is a run of values whose number and types may change from tick to tick, visited before
// and after them: a restore puts its values back while they are those captured and skips the rest
// of the group, and a stream of the layout hashes it as one value, so state whose shape changes
// between ticks restores and records the same as the rest.
//
// A stream of [HashLayout] hashes what the values are, not what they hold: their types, and the
// kinds and names of the fields within them, the same on every architecture, so state recorded by
// one build can be told apart from that of a build that lays it out otherwise.
//
// A stream allocates nothing as it hashes, nor as it captures once its capture has room, nor as it
// restores, unless it restores a slice longer than its capacity or a string other than the one it
// restores into.
package snapshot
