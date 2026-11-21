package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
)

const bannerTicks = 90

// banner shows a line over the play, which goes on beneath it, until the ball is launched or the
// line has been read.
type banner struct {
	play  *play
	line  string
	ticks int
}

func (b *banner) Tick(context *engine.Context) {
	b.ticks++
	if b.play.launched || b.ticks >= bannerTicks {
		context.Scenes.Pop()
	}
}

func (b *banner) Draw(screen *engine.Screen, _ float64) {
	g := b.play.game

	g.centered(screen, g.fit(screen.Size()).Cast[float32](), g.font, b.line, 120, draw.RGB(255, 208, 96))
}
