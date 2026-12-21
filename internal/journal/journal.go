// Package journal records the ticks of a run: the seed it ran with, the length of its history, the
// hash of the layout of the state it started from, the input and the screen of every tick, kept as
// runs of equal ticks each holding its input encoded, and the hash of the state each tick left,
// with the files values were made of before a tick, played back tick by tick and written as a save
// the same on every architecture.
package journal

import (
	"bytes"

	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// Journal is the ticks of a run, kept as runs of equal ticks, with the hash of the state each left,
// the seed and the length of the history the run ran with, and the hash of the layout of the state
// it started from. A run holds its input in the bytes input.State encodes it in, so a run takes the
// room of its encoding rather than of a state. The zero value holds no tick, of seed zero, no
// history and a layout of zero.
type Journal struct {
	seed    uint64
	history int
	layout  uint64
	runs    []run
	states  []byte
	hashes  []uint64
	files   []File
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
	j.states = j.states[:0]
	j.hashes = j.hashes[:0]
	clear(j.files)
	j.files = j.files[:0]
}

// SetLayout stores the hash of the layout of the state the run started from.
func (j *Journal) SetLayout(layout uint64) {
	j.layout = layout
}

// Append records a tick: what it was given and the hash of the state it left. A tick of the screen
// and the encoded input of the tick before lengthens its run, so a negative zero differs from a
// zero.
func (j *Journal) Append(tick Tick, hash uint64) {
	var room [input.StateSize]byte
	state, _ := tick.State.AppendBinary(room[:0])
	j.hashes = append(j.hashes, hash)
	if last := len(j.runs) - 1; last >= 0 && j.runs[last].screen == tick.Screen && bytes.Equal(j.stateOf(last), state) {
		j.runs[last].ticks++
		return
	}

	j.runs = append(j.runs, run{screen: tick.Screen, ticks: 1})
	j.states = append(j.states, state...)
}

// AppendFiles records the files values were made of before the next tick, in the order given.
func (j *Journal) AppendFiles(files []File) {
	for _, file := range files {
		file.Tick = len(j.hashes)
		j.files = append(j.files, file)
	}
}

// Player returns a player of the journal from its first tick.
func (j *Journal) Player() Player {
	return Player{journal: j}
}

// stateOf returns the encoded input of the run at the index.
func (j *Journal) stateOf(index int) []byte {
	return j.states[index*input.StateSize : (index+1)*input.StateSize]
}

// Tick is what a tick is given: the screen and the state of input.
type Tick struct {
	// Screen is the size of the screen in points.
	Screen geom.Size[int]
	// State is the state of input.
	State input.State
}

// File is a file a value was made of before a tick: the path and the bytes it held. The journal
// keeps the bytes, which the caller leaves unchanged.
type File struct {
	// Tick is the number of ticks before it, which the journal sets as it records it.
	Tick int
	// Path is the path of the file.
	Path string
	// Data is what the file held.
	Data []byte
}

// run is a run of ticks given the same: the screen, its input the encoding the journal holds at the
// index of the run, and the number of ticks.
type run struct {
	screen geom.Size[int]
	ticks  int
}

// Player plays a journal back, tick by tick: it keeps the ticks played, the run of the next tick
// and the ticks of it played, the tick of that run, decoded once for the run, and the files it
// handed out. The zero value plays no journal and is done.
type Player struct {
	journal *Journal
	played  int
	run     int
	within  int
	tick    Tick
	decoded bool
	file    int
}

// Played returns the number of ticks played.
func (p *Player) Played() int {
	return p.played
}

// IsDone reports whether every tick of the journal played.
func (p *Player) IsDone() bool {
	return p.journal == nil || p.played == p.journal.Len()
}

// Files returns the files values were made of before the next tick, in the order recorded, and
// once the player is done, those recorded after its last tick, and moves past them. The journal
// holds them.
func (p *Player) Files() []File {
	if p.journal == nil {
		return nil
	}

	first := p.file
	for p.file < len(p.journal.files) && p.journal.files[p.file].Tick == p.played {
		p.file++
	}

	return p.journal.files[first:p.file]
}

// Next returns what the next tick is given and the hash of the state it left when recorded, and
// moves past it. It must not be called once the player is done.
func (p *Player) Next() (Tick, uint64) {
	r := p.journal.runs[p.run]
	if !p.decoded {
		_ = p.tick.State.UnmarshalBinary(p.journal.stateOf(p.run))
		p.tick.Screen, p.decoded = r.screen, true
	}

	hash := p.journal.hashes[p.played]
	p.played++
	p.within++
	if p.within == r.ticks {
		p.run, p.within, p.decoded = p.run+1, 0, false
	}

	return p.tick, hash
}
