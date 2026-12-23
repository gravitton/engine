package enginetest_test

import (
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/debug"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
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

		enginetest.CheckRewind(failing, engine.Config{History: time.Second}, setupRewinding(rewinding{readsHistory: true}), func(g *enginetest.Game) {
			g.Step(2)
		})
		assert.Empty(t, failing.messages)
	})
	t.Run("leaves out the screen, the views and the canvases a scene draws through", func(t *testing.T) {
		failing := &failures{TB: t}

		enginetest.CheckRewind(failing, engine.Config{}, setupRewinding(rewinding{draws: true}), func(g *enginetest.Game) {
			g.Step(2)
		})
		assert.Empty(t, failing.messages)
	})
	t.Run("leaves out the services of the engine and the tools of debug a scene keeps", func(t *testing.T) {
		failing := &failures{TB: t}

		enginetest.CheckRewind(failing, engine.Config{}, setupRewinding(rewinding{plays: true}), func(g *enginetest.Game) {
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
// type after its first tick when it shifts, keeps the length of the history when it reads it, and
// keeps the screen, a view and a canvas it draws through when it draws, and plays a clip and runs a
// line of a console every tick when it plays.
type rewinding struct {
	count         int64
	unsnapshotted int64
	forgets       bool
	shifts        bool
	readsHistory  bool
	draws         bool
	plays         bool
	ticks         int
	kept          int
	target        draw.Texture
	screen        *engine.Screen
	view          engine.View
	canvas        engine.Canvas
	audio         *engine.Audio
	clip          audio.Clip
	console       debug.Console
}

func (r *rewinding) Snapshot(visit func(pointer any)) {
	if r.shifts && r.ticks > 1 {
		shifted := int32(r.count)
		visit(&shifted)
		return
	}

	visit(&r.count)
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
	if r.plays {
		r.audio.Play(r.clip, audio.Playback{})
		r.console.Run(context, "help")
	}
}

func (r *rewinding) Draw(screen *engine.Screen, _ float64) {
	if !r.draws {
		return
	}

	r.screen = screen
	r.view.Look(screen, draw.Camera{})
	r.canvas.Aim(screen, r.target)
	r.view.Draw(draw.UnitSprite(), geom.IdentityMatrix[float64](), draw.Style{})
	r.canvas.Draw(draw.UnitSprite(), geom.IdentityMatrix[float64](), draw.Style{})
}

// setupRewinding returns the setup of a new rewinding scene of the settings of the given one.
func setupRewinding(settings rewinding) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		r := settings
		if r.draws {
			r.target = services.Textures.CreateTarget(geom.SzU(4))
		}
		if r.plays {
			r.audio = services.Audio
			r.clip = services.Audio.Load(audio.Buffer{Samples: make([]float32, 4800), SampleRate: 48000, Channels: 1})
		}

		return &r, nil
	}
}
