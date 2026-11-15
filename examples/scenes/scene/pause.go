package scene

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
)

// Pause covers the scene below it with a veil, drawn above it whatever its orders, until Escape
// or the right mouse button is pressed again.
type Pause struct{}

// Tick pops the pause when Escape or the right mouse button is pressed.
func (p *Pause) Tick(context *engine.Context) {
	if isPausePressed(context.Input) {
		context.Scenes.Pop()
	}
}

// Draw covers the screen with a translucent veil, with a box in its middle.
func (p *Pause) Draw(canvas *engine.Canvas, _ float64) {
	screen := canvas.Screen()
	canvas.Sprite(draw.Solid(screen), middle(screen), draw.Style{Tint: draw.TintNRGBA(0, 0, 0, 160)})
	canvas.Sprite(draw.Solid(titleSize), middle(screen), draw.Style{Tint: draw.TintNRGBA(240, 240, 240, 255)})
}

// isPausePressed reports whether the input presses what toggles the pause: Escape or the right
// mouse button.
func isPausePressed(state input.State) bool {
	escape := state.Keys.Pressed.Contains(input.KeyEscape)
	click := state.Mouse.Buttons.Pressed.Contains(input.MouseButtonRight)

	return escape || click
}
