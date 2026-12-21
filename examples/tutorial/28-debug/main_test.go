package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestPlay(t *testing.T) {
	t.Run("puts ten balls in the box as it enters", func(t *testing.T) {
		_, p := started(t)

		assert.Length(t, p.balls, spawned)
	})
	t.Run("keeps every ball within the box", func(t *testing.T) {
		g, p := started(t)

		for range 10 {
			g.Step(30)
			for _, b := range p.balls {
				assert.True(t, field.Inset(geom.PadU(float64(radius))).Contains(b.center))
			}
		}
	})
	t.Run("spawns balls, sets the gravity and clears the box by the console", func(t *testing.T) {
		g, p := started(t)

		typed(g, "spawn 5")
		assert.Length(t, p.balls, spawned+5)
		assert.Equal(t, p.tools.console.Lines()[1], "spawned 5")
		typed(g, "gravity 0.5")
		assert.Equal(t, p.gravity, 0.5)
		typed(g, "clear")
		assert.Empty(t, p.balls)
		assert.Equal(t, p.tools.console.Lines()[len(p.tools.console.Lines())-1], "cleared")
	})
	t.Run("answers a command it cannot read", func(t *testing.T) {
		g, p := started(t)

		typed(g, "spawn many")
		typed(g, "gravity")
		typed(g, "gravity up")
		lines := p.tools.console.Lines()
		assert.Equal(t, lines[1], "spawn takes a number of balls")
		assert.Equal(t, lines[3], "gravity takes a number")
		assert.Equal(t, lines[5], "gravity takes a number")
	})
	t.Run("shows the balls and the gravity on the overlay", func(t *testing.T) {
		g, p := started(t)

		g.Press(input.KeyF3)
		g.Step(1)
		lines := slices.Collect(p.font.Texts(g.Annotations(), g.Commands()))
		assert.True(t, slices.Contains(lines, "balls 10"))
		assert.True(t, slices.Contains(lines, "gravity 0.2"))
	})
	t.Run("plays the last seconds again and again on F5", func(t *testing.T) {
		g, p := started(t)
		g.Step(60)
		start := p.balls[0].center

		g.Press(input.KeyF5)
		looped := false
		for range 400 {
			g.Step(1)
			looped = looped || p.balls[0].center == start
		}
		assert.True(t, looped)
	})
	t.Run("loops on after a rebuild under code that plays otherwise", func(t *testing.T) {
		run := config
		run.RecordTo = &engine.Replay{}
		g := enginetest.Start(t, run, newTools(run.RecordTo).setup)
		g.Step(100)
		g.Press(input.KeyF5)
		g.Step(100)

		resumed := config
		resumed.PlayFrom, resumed.FastForward, resumed.Resume = run.RecordTo, true, true
		rebuilt := newTools(&engine.Replay{})
		enginetest.Start(t, resumed, func(services engine.Services) (engine.Scene, error) {
			first, err := rebuilt.setup(services)
			first.(*play).gravity = 0.3

			return first, err
		}).Step(2)
		assert.True(t, rebuilt.loop.IsLooping())
	})
	t.Run("writes a bug report on F8, saying where on the screen", func(t *testing.T) {
		t.Chdir(t.TempDir())
		g, p := started(t)

		g.Press(input.KeyF8)
		g.Step(1)
		written := func() bool {
			return slices.ContainsFunc(slices.Collect(p.font.Texts(g.Annotations(), g.Commands())), func(line string) bool {
				return strings.HasPrefix(line, "bug report written to ")
			})
		}
		for deadline := time.Now().Add(time.Minute); !written() && time.Now().Before(deadline); {
			time.Sleep(time.Millisecond)
			g.Step(1)
		}
		entries, err := os.ReadDir("bugs")
		assert.NoError(t, err)
		assert.Length(t, entries, 2)
		assert.True(t, written())
	})
	t.Run("replays a run the console changed", func(t *testing.T) {
		fresh := func(services engine.Services) (engine.Scene, error) {
			return newTools(&engine.Replay{}).setup(services)
		}
		enginetest.CheckReplay(t, config, fresh, func(g *enginetest.Game) {
			g.Step(20)
			typed(g, "spawn 30")
			typed(g, "gravity -0.1")
			g.Step(60)
		})
	})
	t.Run("runs its ticks again as they ran, the console's commands among them", func(t *testing.T) {
		checked := config
		checked.CheckHistory = true
		g := enginetest.Start(t, checked, newTools(&engine.Replay{}).setup)

		g.Step(20)
		typed(g, "spawn 20")
		typed(g, "gravity 0.4")
		g.Step(60)
		g.Press(input.KeyF5)
		g.Step(60)
	})
	t.Run("allocates nothing in a tick once the box and the history are full", func(t *testing.T) {
		g, _ := started(t)
		typed(g, "spawn 300")
		g.Step(int(config.Rewind / (time.Second / clock.TickRate)))

		assert.Allocates(t, func() {
			g.Step(1)
		}, 0)
	})
}

// started returns a game of the play with its tools, stepped to its first tick.
func started(t *testing.T) (*enginetest.Game, *play) {
	t.Helper()
	var opened *play
	tools := newTools(&engine.Replay{})
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		first, err := tools.setup(services)
		opened, _ = first.(*play)

		return first, err
	})
	g.Step(2)

	return g, opened
}

// typed shows the console, types the line into it, runs it and hides the console again.
func typed(g *enginetest.Game, line string) {
	g.Input.Keys = input.SetOf(input.KeyBackquote)
	g.Input.Text = input.Text{}
	g.Step(1)
	g.Input.Keys, g.Input.Text = input.Set[input.Key]{}, input.Text{}
	g.Type(line)
	g.Press(input.KeyEnter)
	g.Press(input.KeyBackquote)
	g.Step(1)
}
