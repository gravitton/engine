package debug_test

import (
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/debug"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/snapshot"
)

var _ engine.Scene = (*debug.Loop)(nil)

func TestLoop_Tick(t *testing.T) {
	t.Run("plays the history round from its oldest tick while it loops, a press and its release a tick each", func(t *testing.T) {
		g, play, _ := startLoop(t, 10*tick)
		g.Step(20)

		g.Press(input.KeyF5)
		counts := []int64{play.count}
		for range 11 {
			g.Step(1)
			counts = append(counts, play.count)
		}
		assert.Equal(t, counts, []int64{12, 13, 14, 15, 16, 17, 18, 19, 20, 11, 12, 13})
	})
	t.Run("goes on live from where it stood once it stops", func(t *testing.T) {
		g, play, loop := startLoop(t, 10*tick)
		g.Step(20)

		g.Press(input.KeyF5)
		g.Step(3)
		g.Press(input.KeyF5)
		assert.False(t, loop.IsLooping())
		g.Step(1)
		assert.Equal(t, play.count, int64(18))
	})
	t.Run("is toggled by a key of its own", func(t *testing.T) {
		g, _, loop := startLoop(t, 10*tick)
		loop.Toggle = input.KeyF6

		g.Press(input.KeyF5)
		assert.False(t, loop.IsLooping())
		g.Press(input.KeyF6)
		assert.True(t, loop.IsLooping())
	})
	t.Run("plays nothing with no history", func(t *testing.T) {
		g, play, _ := startLoop(t, 0)
		g.Step(5)

		g.Press(input.KeyF5)
		g.Step(2)
		assert.Equal(t, play.count, int64(9))
	})
}

func TestLoop_Draw(t *testing.T) {
	g, _, _ := startLoop(t, 0)

	g.Step(1)
	assert.Empty(t, g.Commands())
}

// tick is the duration of one tick.
const tick = time.Second / engine.TickRate

// startLoop returns a game of a counting play under a loop, keeping the history.
func startLoop(t *testing.T, history time.Duration) (*enginetest.Game, *counting, *debug.Loop) {
	t.Helper()
	loop := &debug.Loop{}
	play := &counting{loop: loop}
	g := enginetest.Start(t, engine.Config{Rewind: history}, func(engine.Services) (engine.Scene, error) {
		return play, nil
	})

	return g, play, loop
}

// counting is a play of a count raised every tick, which pushes the loop over it as it enters.
type counting struct {
	loop  *debug.Loop
	count int64
}

func (c *counting) Enter(context *engine.Context) error {
	context.Scenes.Push(c.loop, engine.KeepBelowTicking|engine.KeepBelowDrawn)

	return nil
}

func (c *counting) Snapshot(stream *snapshot.Stream) {
	stream.Value(&c.count)
}

func (c *counting) Tick(*engine.Context) {
	c.count++
}

func (c *counting) Draw(*engine.Screen, float64) {
}
