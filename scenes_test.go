package engine_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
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
	t.Run("pauses the top scene, then enters the scene pushed before it ticks", func(t *testing.T) {
		var events []string
		b := toldOf("b", &events)
		a := toldOf("a", &events)
		a.script = script{1: push(b, engine.KeepBelowTicking)}
		g := start(t, a)

		g.step(2)
		assert.Equal(t, events, []string{"a enter", "a tick", "a pause", "b enter", "b draw", "a tick", "b tick", "b draw"})
	})
	t.Run("asks a scene for its bindings once it entered", func(t *testing.T) {
		b := toldOf("b", nil)
		b.entering = func(*engine.Context) {
			b.bindings = bindingsOf(jump, input.KeySpace)
		}
		g := start(t, &scripted{script: script{1: push(b, engine.KeepNone)}})
		g.step(1)
		g.Input.Keys = input.SetOf(input.KeySpace)

		g.step(1)
		assert.Equal(t, b.actions[0].Held, input.SetOf(jump))
	})
	t.Run("applies what a scene queues as it enters after it", func(t *testing.T) {
		var events []string
		c := toldOf("c", &events)
		b := toldOf("b", &events)
		b.entering = push(c, engine.KeepBelowDrawn)
		g := start(t, &scripted{script: script{1: push(b, engine.KeepNone)}})

		g.step(1)
		assert.Equal(t, events, []string{"b enter", "b pause", "c enter", "b draw", "c draw"})
	})
	t.Run("ends the game with the error of a scene that fails to enter, every scene on the stack exiting", func(t *testing.T) {
		var events []string
		b := toldOf("b", &events)
		b.failure = errSetup
		a := toldOf("a", &events)
		a.script = script{1: push(b, engine.KeepNone)}
		g := start(t, a)

		assert.ErrorIs(t, g.Step(g.engine, 1), errSetup)
		assert.Equal(t, events, []string{"a enter", "a tick", "a pause", "b enter", "a exit"})
		g.quits(1)
	})
	t.Run("ends the game with the error of the first scene failing to enter", func(t *testing.T) {
		a := toldOf("a", nil)
		a.failure = errSetup
		g := start(t, a)

		assert.ErrorIs(t, g.Step(g.engine, 1), errSetup)
		assert.Equal(t, a.ticks, 0)
	})
	t.Run("panics for a nil scene", func(t *testing.T) {
		var scenes engine.Scenes

		assert.PanicsWith(t, func() {
			scenes.Push(nil, engine.KeepNone)
		}, engine.ErrNoScene)
	})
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
	t.Run("exits the top scene, then resumes the scene below", func(t *testing.T) {
		var events []string
		b := toldOf("b", &events)
		b.script = script{1: pop}
		a := toldOf("a", &events)
		a.script = script{1: push(b, engine.KeepNone)}
		g := start(t, a)
		g.step(1)
		events = nil

		g.step(1)
		assert.Equal(t, events, []string{"b tick", "b exit", "a resume", "a draw"})
	})
	t.Run("exits the last scene as the game ends", func(t *testing.T) {
		var events []string
		a := toldOf("a", &events)
		a.script = script{1: pop}
		g := start(t, a)

		g.quits(1)
		assert.Equal(t, events, []string{"a enter", "a tick", "a exit"})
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
	t.Run("exits the top scene before the next enters, neither pausing nor resuming the scene below", func(t *testing.T) {
		var events []string
		c := toldOf("c", &events)
		b := toldOf("b", &events)
		b.script = script{1: replace(c, engine.KeepNone)}
		a := toldOf("a", &events)
		a.script = script{1: push(b, engine.KeepNone)}
		g := start(t, a)
		g.step(1)
		events = nil

		g.step(1)
		assert.Equal(t, events, []string{"b tick", "b exit", "c enter", "c draw"})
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

func TestScenes_ReplaceBelow(t *testing.T) {
	t.Run("exits the scene below the top and enters the scene in its place, paused, the top staying", func(t *testing.T) {
		var events []string
		c := toldOf("c", &events)
		b := toldOf("b", &events)
		b.script = script{1: replaceBelow(c, engine.KeepNone), 2: pop}
		a := toldOf("a", &events)
		a.script = script{1: push(b, engine.KeepBelowDrawn)}
		g := start(t, a)
		g.step(1)
		events = nil

		g.step(1)
		assert.Equal(t, events, []string{"b tick", "a exit", "c enter", "c pause", "c draw", "b draw"})
		events = nil
		g.step(1)
		assert.Equal(t, events, []string{"b tick", "b exit", "c resume", "c draw"})
	})
	t.Run("puts the scene beneath the top alone on the stack", func(t *testing.T) {
		var events []string
		b := toldOf("b", &events)
		a := toldOf("a", &events)
		a.script = script{1: replaceBelow(b, engine.KeepNone), 2: pop}
		g := start(t, a)
		g.step(1)
		events = nil

		g.step(2)
		assert.Equal(t, events, []string{"a tick", "a exit", "b resume", "b draw", "b tick", "b draw"})
	})
	t.Run("pushes the scene onto an empty stack", func(t *testing.T) {
		var events []string
		b := &scripted{name: "b", events: &events}
		a := &scripted{name: "a", events: &events, script: script{1: func(context *engine.Context) {
			context.Scenes.Pop()
			context.Scenes.ReplaceBelow(b, engine.KeepNone)
		}}}
		g := start(t, a)

		g.step(2)
		assert.Equal(t, events, []string{"a tick", "b draw", "b tick", "b draw"})
	})
	t.Run("ends the game with the error of a scene that fails to enter, the top put back and exiting", func(t *testing.T) {
		var events []string
		c := toldOf("c", &events)
		c.failure = errSetup
		b := toldOf("b", &events)
		b.script = script{1: replaceBelow(c, engine.KeepNone)}
		a := toldOf("a", &events)
		a.script = script{1: push(b, engine.KeepBelowDrawn)}
		g := start(t, a)
		g.step(1)
		events = nil

		assert.ErrorIs(t, g.Step(g.engine, 1), errSetup)
		assert.Equal(t, events, []string{"b tick", "a exit", "c enter", "b exit"})
	})
	t.Run("panics for a nil scene", func(t *testing.T) {
		var scenes engine.Scenes

		assert.PanicsWith(t, func() {
			scenes.ReplaceBelow(nil, engine.KeepNone)
		}, engine.ErrNoScene)
	})
}

func TestScenes_Reset(t *testing.T) {
	t.Run("exits every scene, top first, none resumed, and leaves the scene alone on the stack", func(t *testing.T) {
		var events []string
		d := toldOf("d", &events)
		c := toldOf("c", &events)
		c.script = script{1: func(context *engine.Context) {
			context.Scenes.Reset(d)
		}}
		b := toldOf("b", &events)
		b.script = script{1: push(c, engine.KeepBelowDrawn)}
		a := toldOf("a", &events)
		a.script = script{1: push(b, engine.KeepBelowDrawn)}
		g := start(t, a)
		g.step(2)
		events = nil

		g.step(2)
		assert.Equal(t, events, []string{"c tick", "c exit", "b exit", "a exit", "d enter", "d draw", "d tick", "d draw"})
	})
	t.Run("panics for a nil scene", func(t *testing.T) {
		var scenes engine.Scenes

		assert.PanicsWith(t, func() {
			scenes.Reset(nil)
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
