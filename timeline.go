//engine:simulation

package engine

import (
	"github.com/gravitton/container"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/clock"
	"github.com/gravitton/engine/internal/journal"
	"github.com/gravitton/engine/snapshot"
)

// checkpointInterval is how many ticks the history keeps between two of its captures: a step
// restores the capture at or before the tick it moves to and runs the ticks after it again.
const checkpointInterval = clock.TickRate / 4

// Timeline is the history of a game: its last ticks, as many as Config.History holds, and a cursor
// at the tick the game is at, which Step moves along them. It keeps the input of every tick and a
// capture of the state every so many ticks, and a step restores the capture at or before the tick
// it moves to and runs the ticks after it again, unseen, on the input they were given, so a long
// history costs the memory of its captures and a step back the ticks between two of them. Its
// changes are asked in a tick and applied after it, as those of the stack, and a change asked
// outside a tick is applied after the next one. A live tick, one that asks for no Step, is kept
// after it, dropping the ticks ahead of the cursor first and the oldest once the history is full; a
// tick that asks for a Step is not, since it goes back to one already kept, so the ticks ahead stay
// until a live tick drops them. With no history it keeps nothing, and still captures and restores
// the captures a game keeps.
type Timeline struct {
	moments  container.Deque[moment]
	spare    []*Capture
	capacity int
	oldest   int
	cursor   int
	restored *Capture
	stepped  bool
	rerun    bool
	checked  bool
	renewed  bool
	captures []*Capture
}

// Len returns the number of ticks the history keeps, those ahead of the cursor included.
func (t *Timeline) Len() int {
	return t.moments.Len() - t.oldest
}

// Cap returns the number of ticks the history keeps at most, those of Config.History.
func (t *Timeline) Cap() int {
	return t.capacity
}

// Cursor returns the index of the tick the game is at among those the history keeps, the oldest at
// zero, and zero with none kept. The ticks past it are those a forward step returns to.
func (t *Timeline) Cursor() int {
	return max(t.cursor-t.oldest, 0)
}

// IsRerun reports whether the tick runs again from the history, after a step, rather than live: it
// ran live once with the state and the input it is given again, and must do what it did then. A
// scene that keeps a mode of its own outside its snapshot, as a player's tool rewinding the game
// does, leaves it alone in a tick run again, which is as it was when the tick first ran.
func (t *Timeline) IsRerun() bool {
	return t.rerun
}

// Capture fills the capture with the state the tick leaves, after any restore it asks for.
func (t *Timeline) Capture(capture *Capture) {
	t.captures = append(t.captures, capture)
}

// Restore puts the state of the capture back after the tick, which leaves nothing of its own: the
// changes of the stack it queued are dropped. No scene is told of the scenes that leave the stack
// or return to it, and each scene of the capture is drawn at its state restored until it ticks
// again. Every voice numbered after the capture stops, and the next clip played takes the number
// after its last voice again; a sound that ended since is not played again. The tick is kept in the
// history as a live one. An empty capture restores nothing. Of the restores a tick asks for, the
// last is applied.
func (t *Timeline) Restore(capture *Capture) {
	if capture.IsEmpty() {
		return
	}

	t.restored, t.stepped = capture, false
}

// Step moves the cursor the given number of ticks along the history and puts the game back at the
// tick it is at after the tick that asks, as Restore does: back for a negative number and forward
// along the ticks gone back from for a positive one, stopping at the oldest and the newest kept,
// and staying at the tick of the cursor for zero. A tick that asks for a step in every tick runs
// the game backwards, forwards or holds it still. With no tick kept it does nothing.
func (t *Timeline) Step(ticks int) {
	if t.Len() == 0 {
		return
	}

	t.cursor = t.oldest + min(max(t.Cursor()+ticks, 0), t.Len()-1)
	t.restored, t.stepped = nil, true
}

// open sizes the history to the number of ticks, checked where each kept is hashed and the ticks
// between two checkpoints run again to check them.
func (t *Timeline) open(capacity int, checked bool) {
	t.capacity, t.checked = capacity, checked
}

// isChecked reports whether the history is checked.
func (t *Timeline) isChecked() bool {
	return t.checked
}

// renew makes the next tick kept a checkpoint, since a value the ticks read was made again and the
// ticks before it, run again, would read the new one.
func (t *Timeline) renew() {
	t.renewed = true
}

// takeRenewed reports whether the history was renewed since it was last asked.
func (t *Timeline) takeRenewed() bool {
	renewed := t.renewed
	t.renewed = false

	return renewed
}

// at returns the place of the cursor among the moments.
func (t *Timeline) at() int {
	return t.cursor
}

// momentAt returns the moment at the place.
func (t *Timeline) momentAt(index int) moment {
	return t.moments.At(index)
}

// relative returns the index of the moment at the place among the ticks the history keeps, as
// Cursor counts them.
func (t *Timeline) relative(index int) int {
	return index - t.oldest
}

// asked returns what the tick asked of the history: the capture to restore, nil for none, and
// whether it stepped.
func (t *Timeline) asked() (*Capture, bool) {
	return t.restored, t.stepped
}

// capturesAsked returns the captures the tick asked to be filled, in the order asked.
func (t *Timeline) capturesAsked() []*Capture {
	return t.captures
}

// beginRerun starts running ticks again from the history, which IsRerun reports.
func (t *Timeline) beginRerun() {
	t.rerun = true
}

// endRerun ends running ticks again.
func (t *Timeline) endRerun() {
	t.rerun = false
}

// mark returns where the asks of a tick run again start.
func (t *Timeline) mark() asks {
	return asks{cursor: t.cursor, captures: len(t.captures)}
}

// unask takes back the step or the restore a tick run again asked since the mark, since the tick
// was live when it first ran.
func (t *Timeline) unask(mark asks) {
	t.cursor, t.restored, t.stepped = mark.cursor, nil, true
}

// takeCaptures returns the captures asked since the mark, to be filled before another is asked,
// and forgets them.
func (t *Timeline) takeCaptures(mark asks) []*Capture {
	captures := t.captures[mark.captures:]
	t.captures = t.captures[:mark.captures]

	return captures
}

// isLive reports whether the history keeps the tick asked of it: it keeps ticks, and the tick asks
// for no step.
func (t *Timeline) isLive() bool {
	return t.capacity > 0 && !t.stepped
}

// keep keeps a live tick after the cursor, given its input and the hash of the state it left,
// dropping the ticks ahead of the cursor first and the oldest once the history is full, and returns
// the capture to fill with the state it left where it is a checkpoint: the first kept, a fresh one,
// whose state the ticks before it do not give, and one every checkpointInterval ticks; nil
// otherwise.
func (t *Timeline) keep(tick journal.Tick, hash uint64, fresh bool) *Capture {
	for t.moments.Len() > t.cursor+1 {
		dropped, _ := t.moments.PopBack()
		t.drop(dropped)
	}

	var checkpoint *Capture
	if fresh || t.moments.Len() == 0 || t.cursor-t.checkpointAt(t.cursor) == checkpointInterval-1 {
		checkpoint = t.spareCapture()
	}
	t.moments.PushBack(moment{tick: tick, hash: hash, checkpoint: checkpoint})
	t.cursor = t.moments.Len() - 1

	t.oldest = max(t.moments.Len()-t.capacity, 0)
	for t.checkpointAt(t.oldest) > 0 {
		dropped, _ := t.moments.PopFront()
		t.drop(dropped)
		t.oldest--
		t.cursor--
	}

	return checkpoint
}

// checkpointAt returns the index of the moment of the last checkpoint at or before the given one.
func (t *Timeline) checkpointAt(index int) int {
	for index > 0 && t.moments.At(index).checkpoint == nil {
		index--
	}

	return index
}

// spareCapture returns a capture to fill: one of a checkpoint dropped, or a new one.
func (t *Timeline) spareCapture() *Capture {
	if len(t.spare) == 0 {
		return &Capture{}
	}

	capture := t.spare[len(t.spare)-1]
	t.spare = t.spare[:len(t.spare)-1]

	return capture
}

// drop keeps the capture of the moment dropped, where it is a checkpoint, for a later one.
func (t *Timeline) drop(dropped moment) {
	if dropped.checkpoint != nil {
		t.spare = append(t.spare, dropped.checkpoint)
	}
}

// settle forgets what the tick asked, once applied.
func (t *Timeline) settle() {
	clear(t.captures)
	t.captures = t.captures[:0]
	t.restored, t.stepped = nil, false
}

// moment is a tick the history keeps: the input it was given, the hash of the state it left where
// the history is checked, and the capture of that state, the actions of its scenes among it, where
// it is a checkpoint.
type moment struct {
	tick       journal.Tick
	hash       uint64
	checkpoint *Capture
}

// asks is where the asks of a tick run again start: the cursor before it, and the number of
// captures asked before it.
type asks struct {
	cursor   int
	captures int
}

// Capture is the state a tick left: the scenes on the stack, in order with the flags each was
// pushed with, the random source, what every scene that is a Snapshotter passes its visitor, and
// the last voice Audio numbered, with the actions each scene read, which a Restore leaves each
// scene as it read them last: they follow the input, which no restore takes back. It is held by the
// same process alone, since it holds the scenes themselves and the memory of their values; a scene
// popped since stays alive in it. A game keeps captures of its own, filled and restored through the
// Timeline, and reuses each, which allocates nothing once it has room. The zero value is empty.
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
