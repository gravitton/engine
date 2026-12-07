//engine:simulation

package engine

import (
	"github.com/gravitton/container"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/snapshot"
)

// Timeline is the history of a game: a capture of each of its last ticks, as many as
// Config.Rewind holds, and a cursor at the tick the game is at, which Step moves along them. Its
// changes are asked in a tick and applied after it, as those of the stack, and a change asked
// outside a tick is applied after the next one. A live tick, one that asks for no Step, is captured
// after it, dropping the ticks ahead of the cursor first and the oldest once the history is full;
// a tick that asks for a Step is not, since it restores one already kept, so the ticks ahead stay
// until a live tick drops them. With no history it keeps nothing, and still captures and restores
// the captures a game keeps.
type Timeline struct {
	ring     container.Deque[*Capture]
	capacity int
	cursor   int
	kept     int
	restored *Capture
	stepped  bool
	captures []*Capture
}

// Len returns the number of ticks the history keeps, those ahead of the cursor included.
func (t *Timeline) Len() int {
	return t.kept
}

// Cap returns the number of ticks the history keeps at most, those of Config.Rewind.
func (t *Timeline) Cap() int {
	return t.capacity
}

// Cursor returns the index of the tick the game is at among those the history keeps, the oldest
// at zero, and zero with none kept. The ticks past it are those a forward step returns to.
func (t *Timeline) Cursor() int {
	return t.cursor
}

// Capture fills the capture with the state the tick leaves, after any restore it asks for.
func (t *Timeline) Capture(capture *Capture) {
	t.captures = append(t.captures, capture)
}

// Restore puts the state of the capture back after the tick, which leaves nothing of its own: the
// changes of the stack it queued are dropped. No scene is told of the scenes that leave the stack
// or return to it, and each scene of the capture is drawn at its state restored until it ticks
// again. Every voice numbered after the capture stops, and the next clip played takes the number
// after its last voice again; a sound that ended since is not played again. The tick is captured into the history as a live one. An empty capture restores nothing.
// Of the restores a tick asks for, the last is applied.
func (t *Timeline) Restore(capture *Capture) {
	if capture.IsEmpty() {
		return
	}

	t.restored, t.stepped = capture, false
}

// Step moves the cursor the given number of ticks along the history and restores the tick it is
// at after the tick that asks, as Restore does: back for a negative number and forward along the
// ticks gone back from for a positive one, stopping at the oldest and the newest kept, and staying
// at the tick of the cursor for zero. A tick that asks for a step in every tick runs the game
// backwards, forwards or holds it still. With no tick kept it does nothing.
func (t *Timeline) Step(ticks int) {
	if t.kept == 0 {
		return
	}

	t.cursor = min(max(t.cursor+ticks, 0), t.kept-1)
	t.restored, t.stepped = t.ring.At(t.cursor), true
}

// isLive reports whether the history keeps the tick asked of it: it keeps ticks, and the tick asks
// for no step.
func (t *Timeline) isLive() bool {
	return t.capacity > 0 && !t.stepped
}

// next returns the capture of a live tick, put after the cursor: a capture of a tick dropped from
// ahead of the cursor, a new one while the history is not full, and the oldest once it is.
func (t *Timeline) next() *Capture {
	at := min(t.cursor+1, t.kept)
	if at == t.capacity {
		oldest, _ := t.ring.PopFront()
		t.ring.PushBack(oldest)
		at--
	}
	if at == t.ring.Len() {
		t.ring.PushBack(&Capture{})
	}
	t.cursor, t.kept = at, at+1

	return t.ring.At(at)
}

// settle forgets what the tick asked, once applied.
func (t *Timeline) settle() {
	clear(t.captures)
	t.captures = t.captures[:0]
	t.restored, t.stepped = nil, false
}

// Capture is the state a tick left: the scenes on the stack, in order with the flags each was
// pushed with, the random source, what every scene that is a Snapshotter passes its stream, and
// the last voice Audio numbered. The actions are left out: they follow the input, which no restore
// takes back. It is held by the
// same process alone, since it holds the scenes themselves and the memory of their values; a
// scene popped since stays alive in it. A game keeps captures of its own, filled and restored
// through the Timeline, and reuses each, which allocates nothing once it has room. The zero value
// is empty.
type Capture struct {
	entries []sceneEntry
	values  snapshot.Capture
	voice   audio.Voice
}

// IsEmpty reports whether the capture holds no scene: one never filled, or filled by a tick that
// popped the last scene.
func (c *Capture) IsEmpty() bool {
	return len(c.entries) == 0
}
