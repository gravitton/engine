package main

import (
	"slices"
	"testing"
	"time"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// tick is the duration of a tick of the engine.
const tick = time.Second / 60

func TestRewind(t *testing.T) {
	t.Run("sets a domino at the nearest place of the floor clicked", func(t *testing.T) {
		g, s := started(t)

		g.Click(input.MouseButtonLeft, geom.Pt(103.0, 250.0))
		assert.Equal(t, s.set, 1)
		assert.Equal(t, s.dominoes[0].x, 100.0)
	})
	t.Run("keeps the row ordered from the left", func(t *testing.T) {
		g, s := started(t)

		set(g, 200, 100, 145)
		assert.Equal(t, []float64{s.dominoes[0].x, s.dominoes[1].x, s.dominoes[2].x}, []float64{100, 140, 200})
	})
	t.Run("sets no domino at the bell or past it", func(t *testing.T) {
		g, s := started(t)

		set(g, bellX, bellX+30)
		assert.Equal(t, s.set, 0)
	})
	t.Run("topples a domino clicked, and each in the reach of the one before", func(t *testing.T) {
		g, s := started(t)
		toppled(g, 100, 120, 140)

		g.Step(60)
		for i := range s.set {
			assert.True(t, s.dominoes[i].falling)
		}
		assert.Equal(t, s.dominoes[0].lean.Current(), 10.0)
		assert.Equal(t, s.dominoes[2].lean.Current(), height)
	})
	t.Run("leaves standing a domino out of the reach of the one before", func(t *testing.T) {
		g, s := started(t)
		toppled(g, 100, 200)

		g.Step(60)
		assert.Equal(t, s.dominoes[0].lean.Current(), height)
		assert.False(t, s.dominoes[1].falling)
	})
	t.Run("rings the bell with the last domino reaching it", func(t *testing.T) {
		g, s := started(t)
		toppled(g, 540, 560, 580)

		g.Step(60)
		assert.True(t, s.rung)
		assert.Equal(t, texts(g, s)[0], "RUNG")
	})
	t.Run("runs the fall backwards through the frames it drew while R is held", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		toppled(g, 100, 120, 140, 160)
		drawn := held(g, 30)
		rewound := held(g, 10, input.KeyR)

		slices.Reverse(rewound)
		assert.Equal(t, rewound, drawn[20:])
	})
	t.Run("stops at the oldest tick kept", func(t *testing.T) {
		short := config
		short.History = 5 * tick
		g := enginetest.Start(t, short, setup)
		toppled(g, 100, 120, 140, 160)
		held(g, 30)
		rewound := held(g, 8, input.KeyR)

		assert.Equal(t, rewound[7], rewound[3])
		assert.NotEqual(t, rewound[2], rewound[3])
	})
	t.Run("runs it forward again along the ticks rewound while F is held", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		toppled(g, 100, 120, 140, 160)
		held(g, 30)
		rewound := held(g, 10, input.KeyR)
		forward := held(g, 9, input.KeyF)

		slices.Reverse(forward)
		assert.Equal(t, forward, rewound[:9])
	})
	t.Run("stands still where R is let go, the ticks ahead kept for F", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		toppled(g, 100, 120, 140, 160)
		drawn := held(g, 30)
		rewound := held(g, 10, input.KeyR)
		still := held(g, 5)
		forward := held(g, 10, input.KeyF)

		assert.Equal(t, still, slices.Repeat(rewound[9:], 5))
		assert.Equal(t, forward[:9], drawn[21:])
	})
	t.Run("stands still where it is with R and F both held", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		toppled(g, 100, 120, 140, 160)
		held(g, 30)
		rewound := held(g, 5, input.KeyR)
		both := held(g, 3, input.KeyR, input.KeyF)

		assert.Equal(t, both, slices.Repeat(rewound[4:], 3))
	})
	t.Run("goes on live once clicked, the ticks it went back from dropped", func(t *testing.T) {
		g, s := started(t)
		toppled(g, 100, 120, 140, 160)
		held(g, 30)
		held(g, 20, input.KeyR)
		set(g, 400)
		assert.False(t, s.rewinding)
		assert.Equal(t, s.set, 5)

		forward := held(g, 3, input.KeyF)
		assert.Equal(t, forward[2], forward[0])
	})
	t.Run("tints the row while it stands in its history", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		g.Step(1)
		assert.Equal(t, g.Clears(), []draw.Clear{{Color: background}})
		held(g, 1, input.KeyR)
		assert.Equal(t, g.Clears(), []draw.Clear{{Color: rewinding}})
		g.Step(1)
		assert.Equal(t, g.Clears(), []draw.Clear{{Color: rewinding}})
		set(g, 300)
		assert.Equal(t, g.Clears(), []draw.Clear{{Color: background}})
	})
	t.Run("keeps the moment it stands at in a slot", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		toppled(g, 100, 120, 140, 160)
		held(g, 30)
		rewound := held(g, 10, input.KeyR)
		g.Press(input.KeyDigit1)
		set(g, 300)
		held(g, 20)

		g.Input.Keys = input.SetOf(input.KeyShiftLeft)
		g.Press(input.KeyDigit1)
		assert.Equal(t, poses(g), rewound[9])
	})
	t.Run("returns to the moment a slot keeps, however long ago", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		set(g, 100, 120)
		g.Press(input.KeyDigit2)
		kept := poses(g)
		set(g, 100)
		held(g, 700)

		g.Input.Keys = input.SetOf(input.KeyShiftLeft)
		g.Press(input.KeyDigit2)
		assert.Equal(t, poses(g), kept)
	})
	t.Run("marks the slots that keep a moment", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		g.Step(1)
		assert.Equal(t, tints(g.CommandsOfOrder(orderSlot)), []draw.Color{empty, empty, empty})
		g.Press(input.KeyDigit3)
		assert.Equal(t, tints(g.CommandsOfOrder(orderSlot)), []draw.Color{empty, empty, orange})
	})
	t.Run("keeps no moment in a slot it returns to", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		g.Input.Keys = input.SetOf(input.KeyShiftLeft)
		g.Press(input.KeyDigit3)

		assert.Equal(t, tints(g.CommandsOfOrder(orderSlot)), []draw.Color{empty, empty, empty})
	})
	t.Run("returns to nothing from an empty slot", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		toppled(g, 100, 120)
		held(g, 5)
		before := poses(g)
		g.Input.Keys = input.SetOf(input.KeyShiftRight)
		g.Press(input.KeyDigit1)

		assert.NotEqual(t, poses(g), before)
	})
	t.Run("counts the time played on its clock, back while R is held", func(t *testing.T) {
		g, s := started(t)
		held(g, 60)
		assert.Equal(t, texts(g, s)[0], "1.00 s")
		held(g, 30, input.KeyR)
		assert.Equal(t, texts(g, s)[0], "0.50 s   in the history, click to go on")
	})
	t.Run("draws the help above the bar", func(t *testing.T) {
		g, s := started(t)
		g.Step(1)

		assert.Equal(t, texts(g, s)[1], help)
	})
	t.Run("draws on its bar the ticks kept and those up to the one it stands at, as the tick before left them", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		held(g, 60)
		assert.Equal(t, width(g, orderKept), width(g, orderPlayed))
		held(g, 20, input.KeyR)
		assert.EqualDelta(t, width(g, orderPlayed)/width(g, orderKept), 41.0/60, 1e-6)
		set(g, 300)
		held(g, 10)
		assert.Equal(t, width(g, orderKept), width(g, orderPlayed))
	})
	t.Run("fills its bar over the history and no further", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		held(g, 10*clock.TickRate+30)

		assert.EqualDelta(t, width(g, orderKept), float32(bar.Width()), 1e-3)
	})
	t.Run("holds every value its snapshot does not pass back as it was", func(t *testing.T) {
		enginetest.CheckRewind(t, config, setup, func(g *enginetest.Game) {
			toppled(g, 100, 120, 140)
			held(g, 20)
			g.Press(input.KeyDigit1)
		})
	})
	t.Run("plays back a run that rewinds and returns to a slot as it ran", func(t *testing.T) {
		enginetest.CheckReplay(t, config, setup, func(g *enginetest.Game) {
			set(g, 100, 120, 140)
			g.Press(input.KeyDigit1)
			set(g, 100)
			held(g, 20)
			held(g, 15, input.KeyR)
			held(g, 5)
			held(g, 5, input.KeyF)
			set(g, 300)
			g.Input.Keys = input.SetOf(input.KeyShiftLeft)
			g.Press(input.KeyDigit1)
			g.Input.Keys = input.Set[input.Key]{}
			held(g, 10)
		})
	})
}

// started returns the game of the setup and the scene it started with.
func started(t *testing.T) (*enginetest.Game, *scene) {
	var started *scene
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		s, err := setup(services)
		started = s.(*scene)

		return s, err
	})

	return g, started
}

// set clicks the floor at each x, setting a domino there or toppling the one standing there.
func set(g *enginetest.Game, xs ...float64) {
	for _, x := range xs {
		g.Click(input.MouseButtonLeft, geom.Pt(x, floorY-height/2))
	}
}

// toppled sets a domino at each x and topples the first.
func toppled(g *enginetest.Game, xs ...float64) {
	set(g, xs...)
	set(g, xs[0])
}

// texts returns the texts the last frame drew in the font of the scene.
func texts(g *enginetest.Game, s *scene) []string {
	return slices.Collect(s.font.Texts(g.Annotations(), g.Commands()))
}

// width returns the width of the first sprite of the order the last frame drew.
func width(g *enginetest.Game, order int32) float32 {
	return g.CommandsOfOrder(order)[0].Transform.A
}

// held holds the keys for the frames, and returns how every domino was drawn in each.
func held(g *enginetest.Game, frames int, keys ...input.Key) [][]geom.Matrix[float32] {
	g.Input.Keys = input.SetOf(keys...)
	drawn := make([][]geom.Matrix[float32], frames)
	for i := range drawn {
		g.Step(1)
		drawn[i] = poses(g)
	}
	g.Input.Keys = input.Set[input.Key]{}

	return drawn
}

// poses returns the transforms the dominoes were drawn with in the last frame.
func poses(g *enginetest.Game) []geom.Matrix[float32] {
	commands := g.CommandsOfOrder(orderDomino)
	transforms := make([]geom.Matrix[float32], len(commands))
	for i, command := range commands {
		transforms[i] = command.Transform
	}

	return transforms
}

// tints returns the tints the sprites are drawn in.
func tints(commands []draw.Command) []draw.Color {
	colors := make([]draw.Color, len(commands))
	for i, command := range commands {
		colors[i] = command.Style.Tint
	}

	return colors
}
