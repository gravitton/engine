package main

import (
	"testing"

	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const leanFrames = 75

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g := enginetest.Start(t, config, setup)
	screencast := demo.NewScreencast(g)

	g.Step(40)
	g.Press(input.KeySpace)
	g.Step(30)
	g.Press(input.KeySpace)
	follow(g, 600)
	demo.Write(t, "screencast.gif", screencast)
}

// follow runs the given number of frames with the paddle under the ball, the ball landing on it a
// share of the way to its side that changes every few frames, so it leaves the paddle leaning.
func follow(g *enginetest.Game, frames int) {
	zoom := float64(config.Size.Width) / field.Width()
	for frame := range frames {
		lean := leans[frame/leanFrames%len(leans)]
		ball := enginetest.Center(g.CommandsOfOrder(orderBall)[0]).Cast[float64]()
		g.Input.Cursor = geom.Pt(ball.X-float64(lean*paddleSize.Width/2*zoom), g.Input.Cursor.Y)
		g.Step(1)
	}
}

var leans = []float64{0.5, -0.7, 0.3, -0.4, 0.8, -0.2}
