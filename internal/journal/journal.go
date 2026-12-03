// Package journal records the ticks of a run: the seed it ran with, the input and the screen of
// every tick, kept as runs of equal ticks, and the hash of the state each tick left, played back
// tick by tick and written to bytes the same on every architecture.
package journal

import (
	"math"

	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// Journal is the ticks of a run, kept as runs of equal ticks, with the hash of the state each left.
// The zero value holds no tick, of seed zero.
type Journal struct {
	seed   uint64
	runs   []run
	hashes []uint64
}

// Seed returns the seed the run ran with.
func (j *Journal) Seed() uint64 {
	return j.seed
}

// Len returns the number of ticks recorded.
func (j *Journal) Len() int {
	return len(j.hashes)
}

// Reset empties the journal for a run of the seed, keeping its capacity.
func (j *Journal) Reset(seed uint64) {
	j.seed = seed
	j.runs = j.runs[:0]
	j.hashes = j.hashes[:0]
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
	// Screen is the size of the screen in pixels.
	Screen geom.Size[int]
	// State is the state of input.
	State input.State
}

// equal reports whether the ticks are given the same bit for bit, so that a run never takes a
// negative zero for a zero.
func (t Tick) equal(other Tick) bool {
	return t.Screen == other.Screen &&
		t.State.Keys == other.State.Keys &&
		t.State.Mouse.Buttons == other.State.Mouse.Buttons &&
		t.bits() == other.bits()
}

// bits returns the bits of the numbers of the mouse.
func (t Tick) bits() [8]uint64 {
	m := t.State.Mouse
	numbers := [8]float64{m.Cursor.X, m.Cursor.Y, m.PressedAt.X, m.PressedAt.Y, m.Delta.X, m.Delta.Y, m.Wheel.X, m.Wheel.Y}
	var bits [8]uint64
	for i, number := range numbers {
		bits[i] = math.Float64bits(number)
	}

	return bits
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
