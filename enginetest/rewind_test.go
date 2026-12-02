package enginetest_test

import (
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/snapshot"
)

func TestCheckRewind(t *testing.T) {
	t.Run("passes a game whose state its snapshot holds whole", func(t *testing.T) {
		failing := &failures{TB: t}

		enginetest.CheckRewind(failing, engine.Config{Seed: 3}, setupRewinding(rewinding{}), func(g *enginetest.Game) {
			g.Press(input.KeySpace)
			g.Step(3)
		})
		assert.Empty(t, failing.messages)
	})
	t.Run("fails a game whose scene keeps a value its snapshot does not, naming it", func(t *testing.T) {
		failing := &failures{TB: t}

		enginetest.CheckRewind(failing, engine.Config{}, setupRewinding(rewinding{forgets: true}), func(g *enginetest.Game) {
			g.Step(2)
		})
		assert.Equal(t, failing.messages, []string{
			"enginetest: the scene rewound ends with another *enginetest_test.rewinding.unsnapshotted than run on",
		})
	})
	t.Run("keeps no history, so a scene that reads it passes", func(t *testing.T) {
		failing := &failures{TB: t}

		enginetest.CheckRewind(failing, engine.Config{Rewind: time.Second}, setupRewinding(rewinding{readsHistory: true}), func(g *enginetest.Game) {
			g.Step(2)
		})
		assert.Empty(t, failing.messages)
	})
	t.Run("fails a game whose restore fails", func(t *testing.T) {
		failing := &failures{TB: t}

		enginetest.CheckRewind(failing, engine.Config{}, setupRewinding(rewinding{shifts: true}), func(g *enginetest.Game) {
			g.Step(2)
		})
		assert.Equal(t, failing.messages[0], `enginetest: the game failed: err="snapshot: values other than captured"`)
	})
}

// rewinding is a scene of a count it raises from its random source and by a press of Space and
// snapshots; it raises a count it does not snapshot when it forgets, visits its count as another
// type after its first tick when it shifts, and keeps the length of the history when it reads it.
type rewinding struct {
	count         int64
	unsnapshotted int64
	forgets       bool
	shifts        bool
	readsHistory  bool
	ticks         int
	kept          int
}

func (r *rewinding) Snapshot(stream *snapshot.Stream) {
	if r.shifts && r.ticks > 1 {
		shifted := int32(r.count)
		stream.Value(&shifted)
		return
	}

	stream.Value(&r.count)
}

func (r *rewinding) Tick(context *engine.Context) {
	r.count += int64(context.Random.IntN(10))
	if context.Input.Keys.Pressed.Contains(input.KeySpace) {
		r.count += 100
	}
	if r.forgets {
		r.unsnapshotted++
	}
	if r.shifts {
		r.ticks++
	}
	if r.readsHistory {
		r.kept = context.Timeline.Len()
	}
}

func (r *rewinding) Draw(*engine.Screen, float64) {
}

// setupRewinding returns the setup of a new rewinding scene of the settings of the given one.
func setupRewinding(settings rewinding) engine.Setup {
	return func(engine.Services) (engine.Scene, error) {
		r := settings

		return &r, nil
	}
}
