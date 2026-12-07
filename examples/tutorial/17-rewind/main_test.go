package main

import (
	"slices"
	"testing"
	"time"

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
	t.Run("runs the field backwards through the frames it drew while R is held", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		drawn := held(g, 30, input.KeyArrowRight, input.KeyArrowDown)
		rewound := held(g, 10, input.KeyR)

		slices.Reverse(rewound)
		assert.Equal(t, rewound, drawn[20:])
	})
	t.Run("stops at the oldest tick kept", func(t *testing.T) {
		short := config
		short.Rewind = 5 * tick
		g := enginetest.Start(t, short, setup)
		held(g, 30, input.KeyArrowRight)
		rewound := held(g, 8, input.KeyR)

		assert.Equal(t, rewound[7], rewound[3])
		assert.NotEqual(t, rewound[2], rewound[3])
	})
	t.Run("runs it forward again along the ticks rewound while F is held", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		held(g, 30, input.KeyArrowUp)
		rewound := held(g, 10, input.KeyR)
		forward := held(g, 9, input.KeyF)

		slices.Reverse(forward)
		assert.Equal(t, forward, rewound[:9])
	})
	t.Run("stands still where R is let go, the ticks ahead kept for F", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		drawn := held(g, 30, input.KeyArrowUp)
		rewound := held(g, 10, input.KeyR)
		still := held(g, 5)
		forward := held(g, 10, input.KeyF)

		assert.Equal(t, still, slices.Repeat(rewound[9:], 5))
		assert.Equal(t, forward[:9], drawn[21:])
	})
	t.Run("stands still where it is with R and F both held", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		held(g, 30, input.KeyArrowUp)
		rewound := held(g, 5, input.KeyR)
		both := held(g, 3, input.KeyR, input.KeyF)

		assert.Equal(t, both, slices.Repeat(rewound[4:], 3))
	})
	t.Run("goes on live once steered, the ticks it went back from dropped", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		held(g, 30, input.KeyArrowLeft)
		rewound := held(g, 10, input.KeyR)
		steered := held(g, 5, input.KeyArrowDown)
		forward := held(g, 3, input.KeyF)

		assert.NotEqual(t, steered[4], rewound[9])
		assert.Equal(t, forward[2], forward[0])
	})
	t.Run("tints the field while it stands in its history", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		g.Step(1)
		assert.Equal(t, g.Clears(), []draw.Clear{{Color: background}})
		held(g, 1, input.KeyR)
		assert.Equal(t, g.Clears(), []draw.Clear{{Color: rewinding}})
		g.Step(1)
		assert.Equal(t, g.Clears(), []draw.Clear{{Color: rewinding}})
		held(g, 1, input.KeyArrowRight)
		assert.Equal(t, g.Clears(), []draw.Clear{{Color: background}})
	})
	t.Run("keeps the moment it stands at in a slot", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		held(g, 30, input.KeyArrowRight)
		rewound := held(g, 10, input.KeyR)
		g.Press(input.KeyDigit1)
		held(g, 20, input.KeyArrowDown)

		g.Input.Keys = input.SetOf(input.KeyShiftLeft)
		g.Press(input.KeyDigit1)
		assert.Equal(t, positions(g), rewound[9])
	})
	t.Run("counts the time played on its clock, back while R is held", func(t *testing.T) {
		g, s := started(t)
		held(g, 60, input.KeyArrowRight)
		assert.Equal(t, texts(g, s)[0], "1.00 s")
		held(g, 30, input.KeyR)
		assert.Equal(t, texts(g, s)[0], "0.50 s   in the history, steer to go on")
	})
	t.Run("draws the help above the bar", func(t *testing.T) {
		g, s := started(t)
		g.Step(1)

		assert.Equal(t, texts(g, s)[1], help)
	})
	t.Run("draws on its bar the ticks kept and those up to the one it stands at, as the tick before left them", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		held(g, 60, input.KeyArrowRight)
		assert.Equal(t, width(g, orderKept), width(g, orderPlayed))
		held(g, 20, input.KeyR)
		assert.EqualDelta(t, width(g, orderPlayed)/width(g, orderKept), 41.0/60, 1e-6)
		held(g, 10, input.KeyArrowDown)
		assert.Equal(t, width(g, orderKept), width(g, orderPlayed))
	})
	t.Run("fills its bar over the history and no further", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		held(g, 10*engine.TickRate+30, input.KeyArrowRight)

		assert.EqualDelta(t, width(g, orderKept), float32(bar.Width()), 1e-3)
	})
	t.Run("returns to the moment a slot keeps, however long ago", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		held(g, 20, input.KeyArrowRight)
		g.Press(input.KeyDigit2)
		kept := positions(g)
		held(g, 700, input.KeyArrowDown, input.KeyArrowLeft)

		g.Input.Keys = input.SetOf(input.KeyShiftLeft)
		g.Press(input.KeyDigit2)
		assert.Equal(t, positions(g), kept)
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
		held(g, 10, input.KeyArrowRight)
		before := positions(g)
		g.Input.Keys = input.SetOf(input.KeyShiftRight)
		g.Press(input.KeyDigit1)

		assert.NotEqual(t, positions(g), before)
	})
	t.Run("holds every value its snapshot does not pass back as it was", func(t *testing.T) {
		enginetest.CheckRewind(t, config, setup, func(g *enginetest.Game) {
			held(g, 40, input.KeyArrowRight, input.KeyArrowUp)
			g.Press(input.KeyDigit1)
		})
	})
	t.Run("plays back a run that rewinds and returns to a slot as it ran", func(t *testing.T) {
		enginetest.CheckReplay(t, config, setup, func(g *enginetest.Game) {
			held(g, 30, input.KeyArrowRight)
			g.Press(input.KeyDigit1)
			held(g, 20, input.KeyArrowDown)
			held(g, 15, input.KeyR)
			held(g, 5)
			held(g, 5, input.KeyF)
			held(g, 10, input.KeyArrowLeft)
			g.Input.Keys = input.SetOf(input.KeyShiftLeft)
			g.Press(input.KeyDigit1)
			g.Input.Keys = input.Set[input.Key]{}
			held(g, 10, input.KeyArrowUp)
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

// texts returns the texts the last frame drew in the font of the scene.
func texts(g *enginetest.Game, s *scene) []string {
	return slices.Collect(s.font.Texts(g.Commands()))
}

// width returns the width of the first sprite of the order the last frame drew.
func width(g *enginetest.Game, order int32) float32 {
	return g.CommandsOfOrder(order)[0].Transform.A
}

// held holds the keys for the frames, and returns where every box was drawn in each.
func held(g *enginetest.Game, frames int, keys ...input.Key) [][]geom.Point[float32] {
	g.Input.Keys = input.SetOf(keys...)
	drawn := make([][]geom.Point[float32], frames)
	for i := range drawn {
		g.Step(1)
		drawn[i] = positions(g)
	}
	g.Input.Keys = input.Set[input.Key]{}

	return drawn
}

// positions returns where the drifters and the player were drawn in the last frame.
func positions(g *enginetest.Game) []geom.Point[float32] {
	return append(centers(g.CommandsOfOrder(orderDrifter)), centers(g.CommandsOfOrder(orderPlayer))...)
}

// centers returns the points the sprites are drawn centered on.
func centers(commands []draw.Command) []geom.Point[float32] {
	points := make([]geom.Point[float32], len(commands))
	for i, command := range commands {
		points[i] = enginetest.Center(command)
	}

	return points
}

// tints returns the tints the sprites are drawn in.
func tints(commands []draw.Command) []draw.Color {
	colors := make([]draw.Color, len(commands))
	for i, command := range commands {
		colors[i] = command.Style.Tint
	}

	return colors
}
