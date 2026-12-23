package engine_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/snapshot"
	"github.com/gravitton/errors/errorstest"
)

func TestTimeline_Len(t *testing.T) {
	t.Run("counts the ticks kept, up to the history", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 4 * tick}, s)
		for _, length := range []int{0, 1, 2, 3, 4, 4} {
			assert.Equal(t, g.engine.Timeline().Len(), length)
			g.step(1)
		}
	})
	t.Run("keeps the ticks ahead of the cursor until a live tick", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 10 * tick}, s)
		g.step(5)
		s.every = stepping(-2)
		g.step(1)
		assert.Equal(t, g.engine.Timeline().Len(), 5)
		s.every = nil
		g.step(1)
		assert.Equal(t, g.engine.Timeline().Len(), 4)
	})
	t.Run("is zero with no history", func(t *testing.T) {
		g := start(t, countedOf(nil))
		g.step(3)

		assert.Equal(t, g.engine.Timeline().Len(), 0)
	})
}

func TestTimeline_Cap(t *testing.T) {
	t.Run("is the whole ticks of the rewind of the config", func(t *testing.T) {
		g := startWith(t, engine.Config{History: 4*tick + tick/2}, countedOf(nil))

		assert.Equal(t, g.engine.Timeline().Cap(), 4)
	})
	t.Run("is zero with no history", func(t *testing.T) {
		g := start(t, countedOf(nil))

		assert.Equal(t, g.engine.Timeline().Cap(), 0)
	})
}

func TestTimeline_Cursor(t *testing.T) {
	t.Run("is at the newest tick while the game runs live", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 4 * tick}, s)
		for _, cursor := range []int{0, 0, 1, 2, 3, 3} {
			assert.Equal(t, g.engine.Timeline().Cursor(), cursor)
			g.step(1)
		}
	})
	t.Run("follows the steps", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 10 * tick}, s)
		g.step(5)
		for _, c := range []struct{ ticks, cursor int }{{-3, 1}, {1, 2}, {0, 2}, {-9, 0}} {
			s.every = stepping(c.ticks)
			g.step(1)
			assert.Equal(t, g.engine.Timeline().Cursor(), c.cursor)
		}
	})
}

func TestTimeline_IsRerun(t *testing.T) {
	t.Run("is true of the ticks run again after a step alone", func(t *testing.T) {
		var reruns []bool
		s := countedOf(nil)
		back := false
		s.every = func(context *engine.Context) {
			reruns = append(reruns, context.Timeline.IsRerun())
			if back {
				back = false
				context.Timeline.Step(-1)
			}
		}
		g := startWith(t, engine.Config{History: time.Second}, s)
		g.step(4)
		back = true
		g.step(1)

		assert.Equal(t, reruns, []bool{false, false, false, false, false, true, true})
	})
}

func TestTimeline_Capture(t *testing.T) {
	t.Run("fills the capture with the state the tick leaves", func(t *testing.T) {
		var c engine.Capture
		s := countedOf(script{2: capturing(&c), 6: restoring(&c)})
		g := start(t, s)
		g.step(6)

		assert.Equal(t, s.count, int64(2))
	})
	t.Run("fills it after the restore the tick asks for", func(t *testing.T) {
		var first, second engine.Capture
		s := countedOf(script{2: capturing(&first), 4: both(restoring(&first), capturing(&second)), 7: restoring(&second)})
		g := start(t, s)
		g.step(7)

		assert.Equal(t, s.count, int64(2))
	})
	t.Run("fills it with the stack the tick leaves", func(t *testing.T) {
		var c engine.Capture
		var events []string
		b := toldOf("b", &events)
		a := toldOf("a", &events)
		a.script = script{2: both(push(b, engine.KeepNone), capturing(&c)), 3: restoring(&c)}
		b.script = script{1: pop}
		g := start(t, a)
		g.step(5)

		assert.Equal(t, b.ticks, 2)
		assert.Equal(t, a.ticks, 3)
	})
}

func TestTimeline_Restore(t *testing.T) {
	t.Run("puts back the values of the scenes and the random source", func(t *testing.T) {
		var c engine.Capture
		var drawn []int
		s := countedOf(script{2: capturing(&c), 4: restoring(&c)})
		s.every = func(context *engine.Context) {
			drawn = append(drawn, context.Random.IntN(1<<30))
		}
		g := start(t, s)
		g.step(5)

		assert.Equal(t, drawn[4], drawn[2])
		assert.Equal(t, s.count, int64(3))
	})
	t.Run("drops the changes of the stack the tick queued, telling no scene of them", func(t *testing.T) {
		var c engine.Capture
		var events []string
		s := countedOf(script{2: capturing(&c), 3: both(push(toldOf("b", &events), engine.KeepNone), restoring(&c))})
		g := start(t, s)
		g.step(4)

		assert.Empty(t, events)
		assert.Equal(t, s.ticks, 4)
	})
	t.Run("takes the scenes pushed since off the stack, telling none", func(t *testing.T) {
		var c engine.Capture
		var events []string
		b := toldOf("b", &events)
		a := toldOf("a", &events)
		a.script = script{1: capturing(&c), 2: push(b, engine.KeepNone)}
		b.script = script{1: restoring(&c)}
		g := start(t, a)
		g.step(4)

		assert.Equal(t, undrawn(events), []string{
			"a enter", "a tick", "a tick", "a pause", "b enter", "b tick", "a tick",
		})
	})
	t.Run("puts back the scenes popped since, telling none", func(t *testing.T) {
		var c engine.Capture
		var events []string
		b := toldOf("b", &events)
		a := toldOf("a", &events)
		a.script = script{1: push(b, engine.KeepNone), 2: restoring(&c)}
		b.script = script{1: capturing(&c), 2: pop}
		g := start(t, a)
		g.step(5)

		assert.Equal(t, undrawn(events), []string{
			"a enter", "a tick", "a pause", "b enter", "b tick", "b tick", "b exit", "a resume", "a tick", "b tick",
		})
	})
	t.Run("draws the scenes restored at their state until they tick again", func(t *testing.T) {
		var c engine.Capture
		s := countedOf(script{1: capturing(&c), 3: restoring(&c)})
		g := start(t, s)
		g.step(3)
		assert.Equal(t, s.alpha, 1.0)
		g.step(1)
		assert.Equal(t, s.alpha, 0.0)
	})
	t.Run("keeps the actions of the tick, so a key held across it is not pressed again", func(t *testing.T) {
		var c engine.Capture
		s := countedOf(script{1: capturing(&c), 3: restoring(&c)})
		s.bindings = bindingsOf(jump, input.KeySpace)
		g := start(t, s)
		g.step(1)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.step(3)

		assert.True(t, s.actions[1].Pressed.Contains(jump))
		assert.False(t, s.actions[3].Pressed.Contains(jump))
		assert.True(t, s.actions[3].Held.Contains(jump))
	})
	t.Run("keeps the actions of the tick, so a key let go before it is not released again", func(t *testing.T) {
		var c engine.Capture
		s := countedOf(script{2: capturing(&c), 4: restoring(&c)})
		s.bindings = bindingsOf(jump, input.KeySpace)
		g := start(t, s)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.step(2)
		g.Input.Keys = input.Set[input.Key]{}
		g.step(3)

		assert.True(t, s.actions[2].Released.Contains(jump))
		assert.False(t, s.actions[4].Released.Contains(jump))
	})
	t.Run("restores nothing of an empty capture, applying the changes of the stack", func(t *testing.T) {
		var events []string
		s := countedOf(script{2: both(restoring(&engine.Capture{}), push(toldOf("b", &events), engine.KeepNone))})
		g := start(t, s)
		g.step(2)

		assert.Equal(t, s.count, int64(2))
		assert.Equal(t, undrawn(events), []string{"b enter"})
	})
	t.Run("applies the last restore asked for", func(t *testing.T) {
		var first, second engine.Capture
		s := countedOf(script{2: capturing(&first), 3: capturing(&second), 5: both(restoring(&first), restoring(&second))})
		g := start(t, s)
		g.step(5)

		assert.Equal(t, s.count, int64(3))
	})
	t.Run("keeps the tick in the history as a live one", func(t *testing.T) {
		var c engine.Capture
		s := countedOf(script{2: capturing(&c), 5: restoring(&c), 6: stepping(-1)})
		g := startWith(t, engine.Config{History: 10 * tick}, s)
		g.step(6)

		assert.Equal(t, s.count, int64(4))
	})
	t.Run("gives a scene in another place the actions the topmost of its bindings read", func(t *testing.T) {
		var capture engine.Capture
		bindings := bindingsOf(jump, input.KeySpace)
		first, second := countedOf(nil), countedOf(nil)
		first.bindings, second.bindings = bindings, bindings
		first.script = script{1: capturing(&capture), 2: replace(&scripted{script: script{1: push(second, engine.KeepNone)}}, engine.KeepNone)}
		second.script = script{2: restoring(&capture)}
		g := startWith(t, engine.Config{}, first)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.step(5)
		g.Input.Keys = input.Set[input.Key]{}
		g.step(1)

		assert.True(t, first.actions[len(first.actions)-1].Released.Contains(jump))
	})
	t.Run("gives a scene whose bindings no scene on the stack had no actions", func(t *testing.T) {
		var capture engine.Capture
		first, second := countedOf(nil), countedOf(script{2: restoring(&capture)})
		first.bindings, second.bindings = bindingsOf(jump, input.KeySpace), bindingsOf(jump, input.KeySpace)
		first.script = script{1: capturing(&capture), 2: replace(second, engine.KeepNone)}
		g := startWith(t, engine.Config{}, first)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.step(4)
		g.Input.Keys = input.Set[input.Key]{}
		g.step(1)

		assert.False(t, first.actions[len(first.actions)-1].Released.Contains(jump))
	})
	t.Run("stops every voice played since the capture, numbering the next after its last again", func(t *testing.T) {
		var c engine.Capture
		var voices []audio.Voice
		var sounds *engine.Audio
		var quiet, loud audio.Clip
		ticks := 0
		s := countedOf(nil)
		s.every = func(context *engine.Context) {
			ticks++
			switch ticks {
			case 1:
				voices = append(voices, sounds.Play(quiet, audio.Playback{Loop: true}))
			case 2:
				context.Timeline.Capture(&c)
			case 3:
				voices = append(voices, sounds.Play(loud, audio.Playback{Loop: true}))
			case 4:
				context.Timeline.Restore(&c)
			case 5:
				voices = append(voices, sounds.Play(quiet, audio.Playback{}))
			}
		}
		e, err := engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			sounds = services.Audio
			quiet, loud = sounds.Load(mono(0.25)), sounds.Load(mono(0.5))

			return s, nil
		}, driver.Features{})
		assert.NoError(t, err)
		g := &game{Driver: headless.New(), t: t, engine: e}

		g.step(4)
		assert.Equal(t, mixed(e, 2), []float32{0.25, 0.25})
		g.step(1)
		assert.Equal(t, voices, []audio.Voice{1, 2, 2})
	})
	t.Run("fails the frame with ErrMismatch for scenes that visit other values than captured", func(t *testing.T) {
		var c engine.Capture
		var events []string
		s := &shifty{told: *toldOf("shifty", &events), shiftsAt: 3}
		s.script = script{2: capturing(&c), 4: restoring(&c)}
		g := startWith(t, engine.Config{}, s)
		g.step(3)

		assert.ErrorIs(t, g.Step(g.engine, 1), snapshot.ErrMismatch)
		assert.Equal(t, events[len(events)-1], "shifty exit")
	})
}

func TestTimeline_Step(t *testing.T) {
	t.Run("runs the game backwards a tick in every tick that steps back one", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 10 * tick}, s)
		g.step(5)

		s.every = stepping(-1)
		for _, count := range []int64{4, 3, 2} {
			g.step(1)
			assert.Equal(t, s.count, count)
		}
	})
	t.Run("keeps the actions of the tick, so a key let go before it is not released again", func(t *testing.T) {
		s := countedOf(script{5: stepping(-3)})
		s.bindings = bindingsOf(jump, input.KeySpace)
		g := startWith(t, engine.Config{History: 10 * tick}, s)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.step(3)
		g.Input.Keys = input.Set[input.Key]{}
		g.step(3)

		assert.True(t, s.actions[3].Released.Contains(jump))
		assert.False(t, s.actions[len(s.actions)-1].Released.Contains(jump))
	})
	t.Run("stops the voices played after the tick it moves to, and none played before", func(t *testing.T) {
		var sounds *engine.Audio
		var quiet, loud audio.Clip
		s := countedOf(nil)
		s.every = func(context *engine.Context) {
			switch {
			case s.count == 3:
				sounds.Play(quiet, audio.Playback{Loop: true})
			case s.count == 7:
				sounds.Play(loud, audio.Playback{Loop: true})
			case s.count == 9:
				context.Timeline.Step(-3)
			}
		}
		e, err := engine.New(engine.Config{History: time.Second}, func(services engine.Services) (engine.Scene, error) {
			sounds = services.Audio
			quiet, loud = sounds.Load(mono(0.25, 0.25)), sounds.Load(mono(0.5, 0.5))

			return s, nil
		}, driver.Features{})
		assert.NoError(t, err)
		g := &game{Driver: headless.New(), t: t, engine: e}

		g.step(8)
		assert.Equal(t, g.Samples[len(g.Samples)-1], float32(0.75))
		g.step(1)
		assert.Equal(t, s.count, int64(5))
		g.step(1)
		assert.Equal(t, g.Samples[len(g.Samples)-1], float32(0.25))
	})
	t.Run("gives the scenes that share bindings each the actions it read", func(t *testing.T) {
		bindings := bindingsOf(jump, input.KeySpace)
		below, top := countedOf(nil), countedOf(script{6: stepping(-1)})
		below.bindings, top.bindings = bindings, bindings
		below.script = script{1: push(top, engine.KeepBelowDrawn)}
		g := startWith(t, engine.Config{History: 10 * tick}, below)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.step(7)
		g.Input.Keys = input.Set[input.Key]{}
		g.step(1)

		assert.True(t, top.actions[len(top.actions)-1].Released.Contains(jump))
	})
	t.Run("moves forward along the ticks gone back from, up to the newest", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 10 * tick}, s)
		g.step(5)
		s.every = stepping(-1)
		g.step(3)

		s.every = stepping(1)
		for _, count := range []int64{3, 4, 5, 5} {
			g.step(1)
			assert.Equal(t, s.count, count)
		}
	})
	t.Run("holds the game at the tick of the cursor for zero, keeping the ticks ahead", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 10 * tick}, s)
		g.step(5)
		s.every = stepping(-1)
		g.step(2)

		s.every = stepping(0)
		g.step(3)
		assert.Equal(t, s.count, int64(3))
		s.every = stepping(1)
		g.step(2)
		assert.Equal(t, s.count, int64(5))
	})
	t.Run("moves by every tick of the number, stopping at the ends", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 10 * tick}, s)
		g.step(8)

		for _, c := range []struct {
			ticks int
			count int64
		}{{-3, 5}, {2, 7}, {math.MinInt, 1}, {math.MaxInt, 8}} {
			s.every = stepping(c.ticks)
			g.step(1)
			assert.Equal(t, s.count, c.count)
		}
	})
	t.Run("stays at the oldest tick kept", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 3 * tick}, s)
		g.step(6)

		s.every = stepping(-1)
		for _, count := range []int64{5, 4, 4, 4} {
			g.step(1)
			assert.Equal(t, s.count, count)
		}
	})
	t.Run("keeps the whole ticks of the history", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 3*tick + tick/2}, s)
		g.step(6)

		s.every = stepping(-1)
		g.step(3)
		assert.Equal(t, s.count, int64(4))
	})
	t.Run("drops the ticks ahead after a live tick", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 10 * tick}, s)
		g.step(5)
		s.every = stepping(-1)
		g.step(2)
		s.every = nil
		g.step(1)

		s.every = stepping(1)
		g.step(1)
		assert.Equal(t, s.count, int64(4))
		s.every = stepping(-1)
		g.step(1)
		assert.Equal(t, s.count, int64(3))
	})
	t.Run("does nothing with no history, applying the changes of the stack", func(t *testing.T) {
		var events []string
		s := countedOf(script{3: both(stepping(-1), push(toldOf("b", &events), engine.KeepNone))})
		g := startWith(t, engine.Config{History: -tick}, s)
		g.step(3)

		assert.Equal(t, s.count, int64(3))
		assert.Equal(t, undrawn(events), []string{"b enter"})
	})
	t.Run("plays back a run that stepped back as it ran", func(t *testing.T) {
		recording := engine.Config{History: 10 * tick, RecordTo: &engine.Replay{}}
		recorded := steppingBackOnSpace()
		g := startWith(t, recording, recorded)
		g.step(4)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.step(2)
		g.Input.Keys = input.Set[input.Key]{}
		g.step(3)

		played := steppingBackOnSpace()
		g = startWith(t, engine.Config{History: 10 * tick, PlayFrom: recording.RecordTo}, played)
		g.step(9)
		g.quits(1)
		assert.Equal(t, played.count, recorded.count)
		assert.Equal(t, played.count, int64(5))
	})
	t.Run("puts back a tick between two checkpoints, running the ticks after the one before again", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 2 * time.Second}, s)
		g.step(100)

		s.every = stepping(-37)
		g.step(1)
		assert.Equal(t, s.count, int64(63))
		s.every = stepping(20)
		g.step(1)
		assert.Equal(t, s.count, int64(83))
	})
	t.Run("puts back the tick of a restore as it left it, not as the ticks before would", func(t *testing.T) {
		var capture engine.Capture
		s := countedOf(script{5: capturing(&capture), 20: restoring(&capture)})
		g := startWith(t, engine.Config{History: 2 * time.Second}, s)
		g.step(22)
		assert.Equal(t, s.count, int64(7))

		s.every = stepping(-2)
		g.step(1)
		assert.Equal(t, s.count, int64(5))
	})
	t.Run("keeps the oldest ticks of a full history its checkpoints need", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 20 * tick}, s)
		g.step(50)
		assert.Equal(t, g.engine.Timeline().Len(), 20)

		s.every = stepping(math.MinInt)
		g.step(1)
		assert.Equal(t, s.count, int64(31))
	})
	t.Run("plays no sound of the ticks it runs again", func(t *testing.T) {
		var sounds *engine.Audio
		var clip audio.Clip
		s := countedOf(nil)
		s.every = func(*engine.Context) {
			sounds.Play(clip, audio.Playback{})
		}
		recording := &engine.LastFrame{}
		e, err := engine.New(engine.Config{History: time.Second}, func(services engine.Services) (engine.Scene, error) {
			services.Watchers.Add(recording)
			sounds = services.Audio
			clip = sounds.Load(mono(0.5))

			return s, nil
		}, driver.Features{})
		assert.NoError(t, err)
		g := &game{Driver: headless.New(), t: t, engine: e, recording: recording}
		g.step(30)

		s.every = stepping(-10)
		g.step(1)
		assert.Empty(t, recording.Plays)
	})
	t.Run("fails the frame with ErrMismatch for a checkpoint of scenes that visit other values now", func(t *testing.T) {
		var events []string
		s := &shifty{told: *toldOf("shifty", &events), shiftsAt: 3}
		g := startWith(t, engine.Config{History: time.Second}, s)
		g.step(4)

		s.every = stepping(-2)
		assert.ErrorIs(t, g.Step(g.engine, 1), snapshot.ErrMismatch)
	})
	t.Run("fails the frame with the error of a scene a tick run again fails to enter", func(t *testing.T) {
		var events []string
		b := toldOf("b", &events)
		a := countedOf(nil)
		a.bindings = bindingsOf(jump, input.KeySpace)
		back := false
		a.every = func(context *engine.Context) {
			if context.Actions.Pressed.Contains(jump) {
				context.Scenes.Push(b, engine.KeepBelowTicking)
			}
			if back {
				context.Timeline.Step(-1)
			}
		}
		g := startWith(t, engine.Config{History: time.Second}, a)
		g.step(2)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.step(1)
		g.Input.Keys = input.Set[input.Key]{}
		g.step(2)

		b.failure = errSetup
		back = true
		assert.ErrorIs(t, g.Step(g.engine, 1), errSetup)
	})
	t.Run("fills the captures a tick run again asks for with the state it leaves", func(t *testing.T) {
		var c engine.Capture
		s := countedOf(nil)
		s.bindings = bindingsOf(jump, input.KeySpace)
		back, restore := false, false
		s.every = func(context *engine.Context) {
			if context.Actions.Pressed.Contains(jump) {
				context.Timeline.Capture(&c)
			}
			if back {
				context.Timeline.Step(-2)
			}
			if restore {
				context.Timeline.Restore(&c)
			}
		}
		g := startWith(t, engine.Config{History: time.Second}, s)
		g.step(9)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.step(1)
		g.Input.Keys = input.Set[input.Key]{}
		g.step(4)

		back = true
		g.step(1)
		back, restore = false, true
		g.step(1)
		assert.Equal(t, s.count, int64(10))
	})
	t.Run("allocates nothing once the history is full", func(t *testing.T) {
		s := countedOf(nil)
		g := startWith(t, engine.Config{History: 4 * tick}, s)
		g.step(8)
		s.inputs = make([]input.State, 0, 512)
		s.actions = make([]input.Actions, 0, 512)
		live := true
		s.every = func(context *engine.Context) {
			if !live {
				context.Timeline.Step(-1)
			}
			live = !live
		}

		assert.Allocates(t, func() {
			g.step(2)
		}, 0)
	})
}

func TestConfig_CheckHistory(t *testing.T) {
	t.Run("runs a history whose ticks do again what they did live", func(t *testing.T) {
		g := startWith(t, engine.Config{History: time.Second, CheckHistory: true}, countedOf(nil))

		g.step(100)
	})
	t.Run("fails the frame with ErrRerunDiverged for a tick that reads state its snapshot leaves out", func(t *testing.T) {
		s := &hiding{}
		g := startWith(t, engine.Config{History: time.Second, CheckHistory: true}, s)

		g.step(15)
		err := g.Step(g.engine, 1)
		assert.ErrorIs(t, err, engine.ErrRerunDiverged)
		errorstest.AssertFields(t, err, map[string]any{"tick": 1})
	})
	t.Run("checks no tick of a restore against the ticks before it", func(t *testing.T) {
		var capture engine.Capture
		s := countedOf(nil)
		s.bindings = bindingsOf(jump, input.KeySpace)
		s.every = func(context *engine.Context) {
			if s.count == 5 {
				context.Timeline.Capture(&capture)
			}
			if context.Actions.Pressed.Contains(jump) {
				context.Timeline.Restore(&capture)
			}
		}
		g := startWith(t, engine.Config{History: time.Second, CheckHistory: true}, s)
		g.step(19)
		g.Input.Keys = input.SetOf(input.KeySpace)
		g.step(1)
		g.Input.Keys = input.Set[input.Key]{}

		g.step(40)
		assert.Equal(t, s.count, int64(45))
	})
	t.Run("checks no tick before a file was loaded again against the value made of it", func(t *testing.T) {
		var capture engine.Capture
		files := files()
		s := countedOf(script{7: capturing(&capture), 8: restoring(&capture)})
		var level engine.Asset[[]string]
		var assets *engine.Assets
		s.every = func(*engine.Context) {
			s.count += int64(len(level.Get(assets)))
		}
		e, err := engine.New(engine.Config{History: time.Second, CheckHistory: true, Files: files, HotReload: true}, func(services engine.Services) (engine.Scene, error) {
			assets = services.Assets
			loaded, err := assets.Load("level.txt", lines)
			level = loaded

			return s, err
		}, driver.Features{})
		assert.NoError(t, err)
		g := &game{Driver: headless.New(), t: t, engine: e}

		g.step(40)
		touch(files, "level.txt", []byte("#\n#\n#\n#"))
		g.step(80)
		assert.Equal(t, level.Get(assets), []string{"#", "#", "#", "#"})
	})
	t.Run("keeps the sounds playing and the scenes drawn between their ticks", func(t *testing.T) {
		var sounds *engine.Audio
		var clip audio.Clip
		s := countedOf(script{1: func(*engine.Context) {
			sounds.Play(clip, audio.Playback{Loop: true})
		}})
		e, err := engine.New(engine.Config{History: time.Second, CheckHistory: true}, func(services engine.Services) (engine.Scene, error) {
			sounds = services.Audio
			clip = sounds.Load(mono(0.5, 0.5))

			return s, nil
		}, driver.Features{})
		assert.NoError(t, err)
		g := &game{Driver: headless.New(), t: t, engine: e}

		for range 20 {
			g.step(1)
			assert.Equal(t, s.alpha, 0.0)
		}
		assert.NotEqual(t, g.Samples[len(g.Samples)-1], float32(0))
	})
}

func TestCapture_IsEmpty(t *testing.T) {
	t.Run("is true of the zero value", func(t *testing.T) {
		assert.True(t, (&engine.Capture{}).IsEmpty())
	})
	t.Run("is false of a capture of a stack", func(t *testing.T) {
		var c engine.Capture
		start(t, countedOf(script{1: capturing(&c)})).step(1)

		assert.False(t, c.IsEmpty())
	})
	t.Run("is true of a capture of a tick that popped the last scene", func(t *testing.T) {
		var c engine.Capture
		start(t, countedOf(script{1: both(capturing(&c), pop)})).quits(1)

		assert.True(t, c.IsEmpty())
	})
}

// counted is a scripted scene of a count, raised by one in each of its ticks, the one value it
// snapshots.
type counted struct {
	scripted
	count int64
}

func (s *counted) Snapshot(visit func(pointer any)) {
	visit(&s.count)
}

func (s *counted) Tick(context *engine.Context) {
	s.count++
	s.scripted.Tick(context)
}

// countedOf returns the counted scene of the script.
func countedOf(script script) *counted {
	return &counted{scripted: scripted{script: script}}
}

// steppingBackOnSpace returns a counted scene that steps back a tick in every tick Space is held.
func steppingBackOnSpace() *counted {
	s := countedOf(nil)
	s.bindings = bindingsOf(jump, input.KeySpace)
	s.every = func(context *engine.Context) {
		if context.Actions.Held.Contains(jump) {
			context.Timeline.Step(-1)
		}
	}

	return s
}

// hiding is a scene of a count it snapshots, raised every tick by a step it keeps out of its
// snapshot and raises too.
type hiding struct {
	scripted
	count int64
	step  int64
}

func (s *hiding) Snapshot(visit func(pointer any)) {
	visit(&s.count)
}

func (s *hiding) Tick(context *engine.Context) {
	s.step++
	s.count += s.step
	s.scripted.Tick(context)
}

// shifty is a told scene of a count that it visits as a number of another type from its tick of
// the number shiftsAt on.
type shifty struct {
	told
	count    int64
	shiftsAt int
}

func (s *shifty) Snapshot(visit func(pointer any)) {
	if s.ticks >= s.shiftsAt {
		shifted := int32(s.count)
		visit(&shifted)
		return
	}

	visit(&s.count)
}

// undrawn returns the events but those of a draw.
func undrawn(events []string) []string {
	return slices.DeleteFunc(slices.Clone(events), func(event string) bool {
		return strings.HasSuffix(event, " draw")
	})
}

func capturing(c *engine.Capture) action {
	return func(context *engine.Context) {
		context.Timeline.Capture(c)
	}
}

func restoring(c *engine.Capture) action {
	return func(context *engine.Context) {
		context.Timeline.Restore(c)
	}
}

// stepping returns the action that steps the timeline the number of ticks.
func stepping(ticks int) action {
	return func(context *engine.Context) {
		context.Timeline.Step(ticks)
	}
}

// both returns the action that runs the actions in order.
func both(actions ...action) action {
	return func(context *engine.Context) {
		for _, a := range actions {
			a(context)
		}
	}
}
