package engine_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/engine/render"
)

func TestScenes_Push(t *testing.T) {
	t.Run("draws a pushed scene in the frame that pushes it, and ticks it from the next", func(t *testing.T) {
		var log []string
		b := &scripted{name: "b", log: &log}
		a := &scripted{name: "a", log: &log, script: map[int]func(*engine.Context){1: push(b, engine.KeepNone)}}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 2))
		assert.Equal(t, log, []string{"a tick", "b draw", "b tick", "b draw"})
	})
	t.Run("draws the scene below beneath one pushed to keep it drawn, whatever their orders", func(t *testing.T) {
		var log []string
		b := &scripted{name: "b", log: &log, order: -5}
		a := &scripted{name: "a", log: &log, order: 5, script: map[int]func(*engine.Context){1: push(b, engine.KeepBelowDrawn)}}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 2))
		assert.Equal(t, log, []string{"a tick", "a draw", "b draw", "b tick", "a draw", "b draw"})
		assert.Equal(t, orders(d.Frame), []float32{5, -5})
	})
	t.Run("draws only as deep as the scenes keep drawn", func(t *testing.T) {
		var log []string
		c := &scripted{name: "c", log: &log}
		b := &scripted{name: "b", log: &log, script: map[int]func(*engine.Context){1: push(c, engine.KeepBelowDrawn)}}
		a := &scripted{name: "a", log: &log, script: map[int]func(*engine.Context){1: push(b, engine.KeepNone)}}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 3))
		assert.Equal(t, log[len(log)-3:], []string{"c tick", "b draw", "c draw"})
	})
	t.Run("ticks the scene below before one pushed to keep it ticking", func(t *testing.T) {
		var log []string
		b := &scripted{name: "b", log: &log}
		a := &scripted{name: "a", log: &log, script: map[int]func(*engine.Context){1: push(b, engine.KeepBelowTicking)}}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 2))
		assert.Equal(t, log, []string{"a tick", "b draw", "a tick", "b tick", "b draw"})
	})
	t.Run("ticks only as deep as the scenes keep ticking", func(t *testing.T) {
		var log []string
		c := &scripted{name: "c", log: &log}
		b := &scripted{name: "b", log: &log, script: map[int]func(*engine.Context){1: push(c, engine.KeepBelowTicking)}}
		a := &scripted{name: "a", log: &log, script: map[int]func(*engine.Context){1: push(b, engine.KeepNone)}}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 3))
		assert.Equal(t, log[len(log)-3:], []string{"b tick", "c tick", "c draw"})
	})
	t.Run("keeps the scene below both ticking and drawn with both flags", func(t *testing.T) {
		var log []string
		b := &scripted{name: "b", log: &log}
		a := &scripted{name: "a", log: &log, script: map[int]func(*engine.Context){1: push(b, engine.KeepBelowDrawn|engine.KeepBelowTicking)}}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 2))
		assert.Equal(t, log, []string{"a tick", "a draw", "b draw", "a tick", "b tick", "a draw", "b draw"})
	})
	t.Run("applies the changes in the order queued", func(t *testing.T) {
		var log []string
		b := &scripted{name: "b", log: &log}
		c := &scripted{name: "c", log: &log}
		a := &scripted{name: "a", log: &log, script: map[int]func(*engine.Context){1: func(context *engine.Context) {
			context.Scenes.Push(b, engine.KeepNone)
			context.Scenes.Pop()
			context.Scenes.Push(c, engine.KeepNone)
		}}}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 1))
		assert.Equal(t, log, []string{"a tick", "c draw"})
	})
	t.Run("applies a push queued outside a tick after the next one", func(t *testing.T) {
		var log []string
		b := &scripted{name: "b", log: &log}
		a := &drawPusher{scripted: scripted{name: "a", log: &log}, next: b}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 3))
		assert.Equal(t, log, []string{"a tick", "a draw", "a tick", "b draw", "b tick", "b draw"})
	})
	t.Run("panics for a nil scene", func(t *testing.T) {
		var scenes engine.Scenes

		assert.PanicsWith(t, func() {
			scenes.Push(nil, engine.KeepNone)
		}, engine.ErrNoScene)
	})
}

// drawPusher is a scripted scene that keeps the stack its tick is given and pushes its next scene
// from its first draw, outside a tick.
type drawPusher struct {
	scripted
	scenes *engine.Scenes
	next   engine.Scene
}

func (p *drawPusher) Tick(context *engine.Context) {
	p.scenes = context.Scenes
	p.scripted.Tick(context)
}

func (p *drawPusher) Draw(list *render.List, alpha float64) {
	p.scripted.Draw(list, alpha)
	if p.next != nil {
		p.scenes.Push(p.next, engine.KeepNone)
		p.next = nil
	}
}

func TestScenes_Pop(t *testing.T) {
	t.Run("ticks the scene below again once the top is popped", func(t *testing.T) {
		var log []string
		b := &scripted{name: "b", log: &log, script: map[int]func(*engine.Context){1: pop}}
		a := &scripted{name: "a", log: &log, script: map[int]func(*engine.Context){1: push(b, engine.KeepNone)}}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 3))
		assert.Equal(t, log, []string{"a tick", "b draw", "b tick", "a draw", "a tick", "a draw"})
	})
	t.Run("pops the top scene, whichever scene queues it", func(t *testing.T) {
		var log []string
		b := &scripted{name: "b", log: &log}
		a := &scripted{name: "a", log: &log, script: map[int]func(*engine.Context){1: push(b, engine.KeepBelowTicking), 2: pop}}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 3))
		assert.Equal(t, log, []string{"a tick", "b draw", "a tick", "b tick", "a draw", "a tick", "a draw"})
	})
	t.Run("pops nothing from an empty stack", func(t *testing.T) {
		d := headless.New()
		e := start(t, &scripted{script: map[int]func(*engine.Context){1: func(context *engine.Context) {
			context.Scenes.Pop()
			context.Scenes.Pop()
		}}})

		assert.ErrorIs(t, d.Step(e, 1), driver.ErrQuit)
	})
}

func TestScenes_Replace(t *testing.T) {
	t.Run("replaces the top scene", func(t *testing.T) {
		var log []string
		b := &scripted{name: "b", log: &log}
		a := &scripted{name: "a", log: &log, script: map[int]func(*engine.Context){1: replace(b, engine.KeepNone)}}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 2))
		assert.Equal(t, log, []string{"a tick", "b draw", "b tick", "b draw"})
	})
	t.Run("pushes the scene onto an empty stack", func(t *testing.T) {
		var log []string
		b := &scripted{name: "b", log: &log}
		a := &scripted{name: "a", log: &log, script: map[int]func(*engine.Context){1: func(context *engine.Context) {
			context.Scenes.Pop()
			context.Scenes.Replace(b, engine.KeepNone)
		}}}
		d := headless.New()

		assert.NoError(t, d.Step(start(t, a), 2))
		assert.Equal(t, log, []string{"a tick", "b draw", "b tick", "b draw"})
	})
	t.Run("panics for a nil scene", func(t *testing.T) {
		var scenes engine.Scenes

		assert.PanicsWith(t, func() {
			scenes.Replace(nil, engine.KeepNone)
		}, engine.ErrNoScene)
	})
}
