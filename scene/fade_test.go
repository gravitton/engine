package scene_test

import (
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/scene"
	"github.com/gravitton/engine/snapshot"
)

// tick is the duration of a tick of the engine.
const tick = time.Second / 60

func TestFade_Tick(t *testing.T) {
	t.Run("replaces the scene below once faded out and pops itself once faded back in, neither scene ticking meanwhile", func(t *testing.T) {
		var events []string
		g := fading(t, &events, 2)

		g.Step(6)
		assert.Equal(t, events, []string{
			"menu enter", "menu tick", "menu pause", "menu draw",
			"menu draw",
			"menu exit", "game enter", "game pause", "game draw",
			"game draw",
			"game resume", "game draw",
			"game tick", "game draw",
		})
	})
	t.Run("replaces the scene below at its first tick with no ticks", func(t *testing.T) {
		var events []string
		g := fading(t, &events, 0)

		g.Step(4)
		assert.Equal(t, events, []string{
			"menu enter", "menu tick", "menu pause", "menu draw",
			"menu exit", "game enter", "game pause", "game draw",
			"game resume", "game draw",
			"game tick", "game draw",
		})
	})
}

func TestFade_Draw(t *testing.T) {
	t.Run("covers the screen with the color out, then back in", func(t *testing.T) {
		g := fading(t, nil, 2)

		assert.Equal(t, covers(g, 5), []int{-1, 128, 255, 128, -1})
	})
	t.Run("covers the screen by the fraction of a tick past the last", func(t *testing.T) {
		g := fading(t, nil, 2)
		g.Step(1)
		g.Input.Elapsed = tick / 2

		assert.Equal(t, covers(g, 1), []int{64})
	})
	t.Run("covers the screen at most by the alpha of the color", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupFade(nil, 1, draw.NRGBA(0, 0, 0, 100)))

		assert.Equal(t, covers(g, 2), []int{-1, 100})
	})
	t.Run("draws nothing with no ticks", func(t *testing.T) {
		g := fading(t, nil, 0)

		assert.Equal(t, covers(g, 3), []int{-1, -1, -1})
	})
}

func TestFade_Snapshot(t *testing.T) {
	t.Run("passes the progress of the fade", func(t *testing.T) {
		fade := &scene.Fade{Next: &marker{}, Ticks: 2}
		context := &engine.Context{Scenes: &engine.Scenes{}}
		var sums []uint64
		for range 3 {
			var stream snapshot.Stream
			fade.Snapshot(stream.Visit)
			sums = append(sums, stream.Sum())
			fade.Tick(context)
		}

		assert.NotEqual(t, sums[1], sums[0])
		assert.NotEqual(t, sums[2], sums[0], "faded out and back to the start, the fade is fading in: ")
	})
	t.Run("plays back as it was recorded", func(t *testing.T) {
		enginetest.CheckReplay(t, engine.Config{}, setupFade(nil, 3, black), func(g *enginetest.Game) {
			g.Step(10)
		})
	})
}

// fading returns the game of a menu that pushes a fade of the ticks to black into the game on its
// first tick, the calls of both noted in the events when given them.
func fading(t *testing.T, events *[]string, ticks int) *enginetest.Game {
	t.Helper()

	return enginetest.Start(t, engine.Config{}, setupFade(events, ticks, black))
}

func TestFade_IsSettled(t *testing.T) {
	fade := &scene.Fade{Next: &marker{name: "game"}, Ticks: 3}
	menu := &marker{name: "menu", first: func(context *engine.Context) {
		context.Scenes.Push(fade, engine.KeepBelowDrawn)
	}}
	g := enginetest.Start(t, engine.Config{}, func(engine.Services) (engine.Scene, error) {
		return menu, nil
	})

	g.Step(1 + 5)
	assert.False(t, fade.IsSettled())
	g.Step(1)
	assert.True(t, fade.IsSettled())
}

// marker is a scene that notes its calls in its events when given them, runs first on its first
// tick, and draws nothing.
type marker struct {
	name   string
	events *[]string
	first  func(context *engine.Context)
	ticks  int
}

func (m *marker) Enter(*engine.Context) error {
	m.note("enter")

	return nil
}

func (m *marker) Exit(*engine.Context) {
	m.note("exit")
}

func (m *marker) Pause(*engine.Context) {
	m.note("pause")
}

func (m *marker) Resume(*engine.Context) {
	m.note("resume")
}

func (m *marker) Tick(context *engine.Context) {
	m.ticks++
	m.note("tick")
	if m.ticks == 1 && m.first != nil {
		m.first(context)
	}
}

func (m *marker) Draw(*engine.Screen, float64) {
	m.note("draw")
}

func (m *marker) note(event string) {
	if m.events != nil {
		*m.events = append(*m.events, m.name+" "+event)
	}
}

// setupFade returns the setup of a menu that pushes a fade of the ticks through the color into the
// game on its first tick, the calls of both noted in the events when given them.
func setupFade(events *[]string, ticks int, color draw.Color) engine.Setup {
	return func(engine.Services) (engine.Scene, error) {
		fade := &scene.Fade{Next: &marker{name: "game", events: events}, Ticks: ticks, Color: color}
		menu := &marker{name: "menu", events: events, first: func(context *engine.Context) {
			context.Scenes.Push(fade, engine.KeepBelowDrawn)
		}}

		return menu, nil
	}
}

// covers returns the alpha of the color the fade covers the screen with in each of the given number
// of frames, -1 where it draws nothing.
func covers(g *enginetest.Game, frames int) []int {
	alphas := make([]int, 0, frames)
	for range frames {
		g.Step(1)
		commands := g.CommandsOfOrder(0)
		if len(commands) == 0 {
			alphas = append(alphas, -1)
			continue
		}
		alphas = append(alphas, int(commands[0].Style.Tint.NRGBA().A))
	}

	return alphas
}

var black = draw.RGB(0, 0, 0)
