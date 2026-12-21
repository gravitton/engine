package journal_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/internal/journal"
	geom "github.com/gravitton/geometry"
)

func TestJournal_Seed(t *testing.T) {
	t.Run("is zero for the zero journal", func(t *testing.T) {
		var j journal.Journal

		assert.Equal(t, j.Seed(), uint64(0))
	})
	t.Run("is the seed of the last reset", func(t *testing.T) {
		var j journal.Journal
		j.Reset(3, 0)

		j.Reset(9, 0)
		assert.Equal(t, j.Seed(), uint64(9))
	})
}

func TestJournal_History(t *testing.T) {
	t.Run("is zero for the zero journal", func(t *testing.T) {
		var j journal.Journal

		assert.Equal(t, j.History(), 0)
	})
	t.Run("is the history of the last reset", func(t *testing.T) {
		var j journal.Journal
		j.Reset(3, 600)

		j.Reset(3, 30)
		assert.Equal(t, j.History(), 30)
	})
}

func TestJournal_Layout(t *testing.T) {
	t.Run("is zero for the zero journal", func(t *testing.T) {
		var j journal.Journal

		assert.Equal(t, j.Layout(), uint64(0))
	})
	t.Run("is the layout last stored", func(t *testing.T) {
		var j journal.Journal
		j.SetLayout(3)

		j.SetLayout(9)
		assert.Equal(t, j.Layout(), uint64(9))
	})
	t.Run("is zero again after a reset", func(t *testing.T) {
		var j journal.Journal
		j.SetLayout(3)

		j.Reset(1, 0)
		assert.Equal(t, j.Layout(), uint64(0))
	})
}

func TestJournal_Len(t *testing.T) {
	t.Run("counts every tick appended, runs of equal ticks included", func(t *testing.T) {
		j := journalOf(idle, idle, pressed, idle)

		assert.Equal(t, j.Len(), 4)
	})
	t.Run("is zero for the zero journal", func(t *testing.T) {
		var j journal.Journal

		assert.Equal(t, j.Len(), 0)
	})
}

func TestJournal_Reset(t *testing.T) {
	t.Run("drops every tick", func(t *testing.T) {
		j := journalOf(idle, pressed)

		j.Reset(1, 0)
		assert.Equal(t, j.Len(), 0)
		player := j.Player()
		assert.True(t, player.IsDone())
	})
	t.Run("drops every file", func(t *testing.T) {
		j := journalOf(idle)
		j.AppendFiles([]journal.File{level})

		j.Reset(1, 0)
		j.Append(idle, 0)
		player := j.Player()
		assert.Empty(t, player.Files())
	})
	t.Run("allocates nothing to record again what it held", func(t *testing.T) {
		j := journalOf(idle, pressed, idle, pressed)

		assert.Allocates(t, func() {
			j.Reset(1, 0)
			for _, tick := range []journal.Tick{idle, pressed, idle, pressed} {
				j.Append(tick, 7)
			}
		}, 0)
	})
}

func TestJournal_Append(t *testing.T) {
	t.Run("keeps a run of equal ticks as one", func(t *testing.T) {
		short, _ := journalOf(idle).Encoder().AppendBinary(nil)
		long, _ := journalOf(idle, idle, idle).Encoder().AppendBinary(nil)

		assert.Length(t, long, len(short)+2*8)
	})
	t.Run("keeps ticks that differ by the sign of a zero apart", func(t *testing.T) {
		negative := journal.Tick{State: input.State{Mouse: input.Mouse{Cursor: geom.Pt(math.Copysign(0, -1), 0)}}}
		j := journalOf(negative, idle)

		ticks := played(j)
		assert.True(t, math.Signbit(ticks[0].State.Mouse.Cursor.X))
		assert.False(t, math.Signbit(ticks[1].State.Mouse.Cursor.X))
	})
	t.Run("keeps ticks of other input apart, of any device", func(t *testing.T) {
		scrolled := journal.Tick{Screen: idle.Screen, State: input.State{Mouse: input.Mouse{Wheel: geom.Vec(0.0, 1)}}}
		j := journalOf(idle, scrolled, scrolled, pressed)

		assert.Equal(t, played(j), []journal.Tick{idle, scrolled, scrolled, pressed})
		data, _ := j.Encoder().AppendBinary(nil)
		short, _ := journalOf(idle, scrolled, pressed).Encoder().AppendBinary(nil)
		assert.Length(t, data, len(short)+8)
	})
	t.Run("keeps ticks of other screens apart", func(t *testing.T) {
		wide := journal.Tick{Screen: geom.Sz(200, 100)}
		j := journalOf(idle, wide)

		assert.Equal(t, played(j), []journal.Tick{idle, wide})
	})
}

func TestJournal_AppendFiles(t *testing.T) {
	t.Run("records the files before the next tick, in the order given", func(t *testing.T) {
		var j journal.Journal
		j.Append(idle, 0)
		j.AppendFiles([]journal.File{level, {Path: "b"}})
		j.Append(idle, 1)

		player := j.Player()
		player.Next()
		assert.Equal(t, player.Files(), []journal.File{{Tick: 1, Path: "level.txt", Data: level.Data}, {Tick: 1, Path: "b"}})
	})
	t.Run("records files before the first tick", func(t *testing.T) {
		var j journal.Journal
		j.AppendFiles([]journal.File{level})
		j.Append(idle, 0)

		player := j.Player()
		assert.Length(t, player.Files(), 1)
	})
}

func TestJournal_Player(t *testing.T) {
	t.Run("plays the ticks back in the order appended, across runs", func(t *testing.T) {
		ticks := []journal.Tick{idle, idle, pressed, idle, pressed, pressed}

		assert.Equal(t, played(journalOf(ticks...)), ticks)
	})
	t.Run("plays every tick with the hash it was appended with", func(t *testing.T) {
		var j journal.Journal
		j.Append(idle, 1)
		j.Append(idle, 2)
		j.Append(pressed, 3)

		player := j.Player()
		var hashes []uint64
		for !player.IsDone() {
			_, hash := player.Next()
			hashes = append(hashes, hash)
		}
		assert.Equal(t, hashes, []uint64{1, 2, 3})
	})
	t.Run("plays from the first tick on every player", func(t *testing.T) {
		j := journalOf(idle, pressed)
		first := j.Player()
		first.Next()

		second := j.Player()
		tick, _ := second.Next()
		assert.Equal(t, tick, idle)
	})
	t.Run("plays back allocating nothing", func(t *testing.T) {
		j := journalOf(idle, pressed, pressed, idle, idle, pressed, idle, pressed)
		player := j.Player()

		assert.AllocatesRuns(t, func() {
			tickSink, _ = player.Next()
		}, 0, 4)
	})
}

func TestPlayer_Played(t *testing.T) {
	j := journalOf(idle, idle, pressed)
	player := j.Player()

	player.Next()
	player.Next()
	assert.Equal(t, player.Played(), 2)
}

func TestPlayer_IsDone(t *testing.T) {
	t.Run("is done once every tick played", func(t *testing.T) {
		j := journalOf(idle, pressed)
		player := j.Player()

		player.Next()
		assert.False(t, player.IsDone())
		player.Next()
		assert.True(t, player.IsDone())
	})
	t.Run("is done at once for a journal of no tick", func(t *testing.T) {
		var j journal.Journal
		player := j.Player()

		assert.True(t, player.IsDone())
	})
	t.Run("is done for the zero player", func(t *testing.T) {
		var player journal.Player

		assert.True(t, player.IsDone())
	})
}

func TestPlayer_Files(t *testing.T) {
	t.Run("hands the files of each tick once, before it", func(t *testing.T) {
		var j journal.Journal
		j.AppendFiles([]journal.File{level})
		j.Append(idle, 0)
		j.Append(idle, 1)
		j.AppendFiles([]journal.File{{Path: "b"}})
		j.Append(pressed, 2)

		player := j.Player()
		var handed [][]journal.File
		for !player.IsDone() {
			handed = append(handed, player.Files())
			player.Next()
		}
		assert.Equal(t, handed, [][]journal.File{{{Path: "level.txt", Data: level.Data}}, {}, {{Tick: 2, Path: "b"}}})
	})
	t.Run("hands the files after the last tick once it is done", func(t *testing.T) {
		var j journal.Journal
		j.Append(idle, 0)
		j.AppendFiles([]journal.File{level})

		player := j.Player()
		player.Next()
		assert.Length(t, player.Files(), 1)
		assert.Empty(t, player.Files())
	})
	t.Run("hands none of the zero player", func(t *testing.T) {
		var player journal.Player

		assert.Empty(t, player.Files())
	})
}

// played returns every tick of the journal, played back.
func played(j *journal.Journal) []journal.Tick {
	player := j.Player()
	var ticks []journal.Tick
	for !player.IsDone() {
		tick, _ := player.Next()
		ticks = append(ticks, tick)
	}

	return ticks
}

// journalOf returns the journal of the ticks, each appended with the hash of its index.
func journalOf(ticks ...journal.Tick) *journal.Journal {
	j := &journal.Journal{}
	for i, tick := range ticks {
		j.Append(tick, uint64(i))
	}

	return j
}

// The sink of the ticks played, a file of a level, and the ticks of the tests: one given nothing,
// and one with Space pressed.
var (
	tickSink journal.Tick

	level   = journal.File{Path: "level.txt", Data: []byte("#.#")}
	idle    = journal.Tick{Screen: geom.Sz(64, 32)}
	pressed = journal.Tick{Screen: geom.Sz(64, 32), State: input.State{Keys: input.Buttons[input.Key]{
		Held:    input.SetOf(input.KeySpace),
		Pressed: input.SetOf(input.KeySpace),
	}}}
)
