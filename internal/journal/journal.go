// Package journal records the ticks of a run: the seed it ran with, the length of its history, the
// hash of the layout of the state it started from, the input and the screen of every tick, kept as runs of equal ticks, and the hash of the state each
// tick left, played back tick by tick and written as a save the same on every architecture.
package journal

import (
	"bytes"

	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// Journal is the ticks of a run, kept as runs of equal ticks, with the hash of the state each left,
// the seed and the length of the history the run ran with, and the hash of the layout of the state
// it started from. The zero value holds no tick, of seed zero, no history and a layout of zero.
type Journal struct {
	seed    uint64
	history int
	layout  uint64
	runs    []run
	hashes  []uint64
}

// Seed returns the seed the run ran with.
func (j *Journal) Seed() uint64 {
	return j.seed
}

// History returns the number of ticks of the history the run kept.
func (j *Journal) History() int {
	return j.history
}

// Layout returns the hash of the layout of the state the run started from.
func (j *Journal) Layout() uint64 {
	return j.layout
}

// Len returns the number of ticks recorded.
func (j *Journal) Len() int {
	return len(j.hashes)
}

// Reset empties the journal for a run of the seed and the history of the number of ticks, of a
// layout of zero, keeping its capacity.
func (j *Journal) Reset(seed uint64, history int) {
	j.seed, j.history, j.layout = seed, history, 0
	j.runs = j.runs[:0]
	j.hashes = j.hashes[:0]
}

// SetLayout stores the hash of the layout of the state the run started from.
func (j *Journal) SetLayout(layout uint64) {
	j.layout = layout
}

// Append records a tick: what it was given and the hash of the state it left.
func (j *Journal) Append(tick Tick, hash uint64) {
	j.hashes = append(j.hashes, hash)
	if last := len(j.runs) - 1; last >= 0 && j.runs[last].tick.equal(tick) {
		j.runs[last].ticks++
		return
	}

	j.runs = append(j.runs, run{tick: tick, ticks: 1})
}

// Player returns a player of the journal from its first tick.
func (j *Journal) Player() Player {
	return Player{journal: j}
}

// Tick is what a tick is given: the screen and the state of input.
type Tick struct {
	// Screen is the size of the screen in points.
	Screen geom.Size[int]
	// State is the state of input.
	State input.State
}

// equal reports whether the ticks are given the same: the screen, and the input by the bytes
// input.State encodes it in, so a run never takes a negative zero for a zero and a device added to
// the state needs nothing here. Both are encoded into arrays on the stack, of room for a state.
func (t Tick) equal(other Tick) bool {
	var these, those [input.StateSize]byte
	a, _ := t.State.AppendBinary(these[:0])
	b, _ := other.State.AppendBinary(those[:0])

	return t.Screen == other.Screen && bytes.Equal(a, b)
}

// run is a run of ticks given the same.
type run struct {
	tick  Tick
	ticks int
}

// Player plays a journal back, tick by tick: it keeps the ticks played, and the run of the next
// tick and the ticks of it played. The zero value plays no journal and is done.
type Player struct {
	journal *Journal
	played  int
	run     int
	within  int
}

// Played returns the number of ticks played.
func (p *Player) Played() int {
	return p.played
}

// IsDone reports whether every tick of the journal played.
func (p *Player) IsDone() bool {
	return p.journal == nil || p.played == p.journal.Len()
}

// Next returns what the next tick is given and the hash of the state it left when recorded, and
// moves past it. It must not be called once the player is done.
func (p *Player) Next() (Tick, uint64) {
	r := &p.journal.runs[p.run]
	hash := p.journal.hashes[p.played]
	p.played++
	p.within++
	if p.within == r.ticks {
		p.run, p.within = p.run+1, 0
	}

	return r.tick, hash
}
