package engine_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
)

func TestScenes_Push(t *testing.T) {
	t.Run("draws a pushed scene in the frame that pushes it, and ticks it from the next", func(t *testing.T) {
		var events []string
		b := &scripted{name: "b", events: &events}
		a := &scripted{name: "a", events: &events, script: script{1: push(b, engine.KeepNone)}}
		g := start(t, a)

		g.step(2)
		assert.Equal(t, events, []string{"a tick", "b draw", "b tick", "b draw"})
	})
	t.Run("draws the scene below beneath one pushed to keep it drawn, whatever their orders", func(t *testing.T) {
		var events []string
		b := &scripted{name: "b", events: &events, order: -5}
		a := &scripted{name: "a", events: &events, order: 5, script: script{1: push(b, engine.KeepBelowDrawn)}}
		g := start(t, a)

		g.step(2)
		assert.Equal(t, events, []string{"a tick", "a draw", "b draw", "b tick", "a draw", "b draw"})
		assert.Equal(t, layers(g.recording), []uint32{0, 1})
	})
	t.Run("draws only as deep as the scenes keep drawn", func(t *testing.T) {
		var events []string
		c := &scripted{name: "c", events: &events}
		b := &scripted{name: "b", events: &events, script: script{1: push(c, engine.KeepBelowDrawn)}}
		a := &scripted{name: "a", events: &events, script: script{1: push(b, engine.KeepNone)}}
		g := start(t, a)

		g.step(3)
		assert.Equal(t, events[len(events)-3:], []string{"c tick", "b draw", "c draw"})
	})
	t.Run("ticks the scene below before one pushed to keep it ticking", func(t *testing.T) {
		var events []string
		b := &scripted{name: "b", events: &events}
		a := &scripted{name: "a", events: &events, script: script{1: push(b, engine.KeepBelowTicking)}}
		g := start(t, a)

		g.step(2)
		assert.Equal(t, events, []string{"a tick", "b draw", "a tick", "b tick", "b draw"})
	})
	t.Run("ticks only as deep as the scenes keep ticking", func(t *testing.T) {
		var events []string
		c := &scripted{name: "c", events: &events}
		b := &scripted{name: "b", events: &events, script: script{1: push(c, engine.KeepBelowTicking)}}
		a := &scripted{name: "a", events: &events, script: script{1: push(b, engine.KeepNone)}}
		g := start(t, a)

		g.step(3)
		assert.Equal(t, events[len(events)-3:], []string{"b tick", "c tick", "c draw"})
	})
	t.Run("keeps the scene below both ticking and drawn with both flags", func(t *testing.T) {
		var events []string
		b := &scripted{name: "b", events: &events}
		a := &scripted{name: "a", events: &events, script: script{1: push(b, engine.KeepBelowDrawn|engine.KeepBelowTicking)}}
		g := start(t, a)

		g.step(2)
		assert.Equal(t, events, []string{"a tick", "a draw", "b draw", "a tick", "b tick", "a draw", "b draw"})
	})
	t.Run("applies the changes in the order queued", func(t *testing.T) {
		var events []string
		b := &scripted{name: "b", events: &events}
		c := &scripted{name: "c", events: &events}
		a := &scripted{name: "a", events: &events, script: script{1: func(context *engine.Context) {
			context.Scenes.Push(b, engine.KeepNone)
			context.Scenes.Pop()
			context.Scenes.Push(c, engine.KeepNone)
		}}}
		g := start(t, a)

		g.step(1)
		assert.Equal(t, events, []string{"a tick", "c draw"})
	})
	t.Run("applies a push queued outside a tick after the next one", func(t *testing.T) {
		var events []string
		b := &scripted{name: "b", events: &events}
		a := &drawPusher{scripted: scripted{name: "a", events: &events}, next: b}
		g := start(t, a)

		g.step(3)
		assert.Equal(t, events, []string{"a tick", "a draw", "a tick", "b draw", "b tick", "b draw"})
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

func (p *drawPusher) Draw(screen *engine.Screen, alpha float64) {
	p.scripted.Draw(screen, alpha)
	if p.next != nil {
		p.scenes.Push(p.next, engine.KeepNone)
		p.next = nil
	}
}

func TestScenes_Pop(t *testing.T) {
	t.Run("ticks the scene below again once the top is popped", func(t *testing.T) {
		var events []string
		b := &scripted{name: "b", events: &events, script: script{1: pop}}
		a := &scripted{name: "a", events: &events, script: script{1: push(b, engine.KeepNone)}}
		g := start(t, a)

		g.step(3)
		assert.Equal(t, events, []string{"a tick", "b draw", "b tick", "a draw", "a tick", "a draw"})
	})
	t.Run("draws the scene below at its last tick until it ticks again", func(t *testing.T) {
		b := &scripted{script: script{1: pop}}
		a := &scripted{script: script{1: push(b, engine.KeepBelowDrawn)}}
		g := start(t, a)

		g.step(2)
		assert.Equal(t, a.ticks, 1)
		assert.Equal(t, a.alpha, 1.0)
		g.step(1)
		assert.Equal(t, a.ticks, 2)
		assert.Equal(t, a.alpha, 0.0)
	})
	t.Run("pops the top scene, whichever scene queues it", func(t *testing.T) {
		var events []string
		b := &scripted{name: "b", events: &events}
		a := &scripted{name: "a", events: &events, script: script{1: push(b, engine.KeepBelowTicking), 2: pop}}
		g := start(t, a)

		g.step(3)
		assert.Equal(t, events, []string{"a tick", "b draw", "a tick", "b tick", "a draw", "a tick", "a draw"})
	})
	t.Run("pops nothing from an empty stack", func(t *testing.T) {
		g := start(t, &scripted{script: script{1: func(context *engine.Context) {
			context.Scenes.Pop()
			context.Scenes.Pop()
		}}})

		g.quits(1)
	})
}

func TestScenes_Replace(t *testing.T) {
	t.Run("replaces the top scene", func(t *testing.T) {
		var events []string
		b := &scripted{name: "b", events: &events}
		a := &scripted{name: "a", events: &events, script: script{1: replace(b, engine.KeepNone)}}
		g := start(t, a)

		g.step(2)
		assert.Equal(t, events, []string{"a tick", "b draw", "b tick", "b draw"})
	})
	t.Run("pushes the scene onto an empty stack", func(t *testing.T) {
		var events []string
		b := &scripted{name: "b", events: &events}
		a := &scripted{name: "a", events: &events, script: script{1: func(context *engine.Context) {
			context.Scenes.Pop()
			context.Scenes.Replace(b, engine.KeepNone)
		}}}
		g := start(t, a)

		g.step(2)
		assert.Equal(t, events, []string{"a tick", "b draw", "b tick", "b draw"})
	})
	t.Run("panics for a nil scene", func(t *testing.T) {
		var scenes engine.Scenes

		assert.PanicsWith(t, func() {
			scenes.Replace(nil, engine.KeepNone)
		}, engine.ErrNoScene)
	})
}
