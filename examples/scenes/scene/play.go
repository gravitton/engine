package scene

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	// SlideTicks is how long the box takes to cross the screen with an arrow key held.
	SlideTicks = 120
	// WheelNudge is how far across the screen a notch of the wheel moves the box.
	WheelNudge = 1.0 / 16
	// BannerEvery is how many ticks of play pass between two banners.
	BannerEvery = 240
)

// Play is a box moved across the screen, in front of a box that stays: dragged with the left mouse
// button, or steered with the arrow keys and nudged with the wheel. A pause is pushed above it when
// Escape or the right mouse button is pressed, freezing it, and a banner every BannerEvery ticks,
// under which it moves on.
type Play struct {
	ticks    int
	previous float64
	across   float64
}

// Tick moves the box with the input, keeping it on the screen, pushes the pause when Escape or the
// right mouse button is pressed, and the banner when its time comes.
func (p *Play) Tick(context *engine.Context) {
	p.ticks++
	p.previous = p.across
	p.across = min(max(p.moved(context), 0), 1)

	if isPausePressed(context.Input) {
		context.Scenes.Push(&Pause{}, engine.KeepBelowDrawn)
	}
	if p.ticks%BannerEvery == 0 {
		context.Scenes.Push(&Banner{}, engine.KeepBelowDrawn|engine.KeepBelowTicking)
	}
}

// moved returns where the input moves the box across the screen, before it is kept on it: under
// the cursor while the left mouse button is held, and otherwise steered by the arrow keys held and
// nudged by the wheel, up to the right.
func (p *Play) moved(context *engine.Context) float64 {
	mouse := context.Input.Mouse
	if mouse.Buttons.Held.Contains(input.MouseButtonLeft) {
		return p.under(mouse.Cursor, context.Screen)
	}

	return p.across + p.steer(context.Input.Keys)/SlideTicks + float64(mouse.Wheel.Y*WheelNudge)
}

// under returns where across the screen the box is centred on the cursor, and zero on a screen
// no wider than the box.
func (p *Play) under(cursor geom.Point[float64], screen geom.Size[int]) float64 {
	room := screen.Width - boxSize.Width
	if room <= 0 {
		return 0
	}

	return (cursor.X - float64(boxSize.Width/2)) / float64(room)
}

// steer returns the way the arrow keys held steer the box: one to the right, minus one to the
// left, and zero for both or neither.
func (p *Play) steer(keys input.Buttons[input.Key]) float64 {
	way := 0.0
	if keys.Held.Contains(input.KeyArrowRight) {
		way++
	}
	if keys.Held.Contains(input.KeyArrowLeft) {
		way--
	}

	return way
}

// Draw clears the screen and draws both boxes, the steered one between where its last two ticks
// left it, recorded first but on the higher order, so it passes in front.
func (p *Play) Draw(canvas *engine.Canvas, alpha float64) {
	screen := canvas.Screen()
	canvas.Clear(background)

	across := geom.Lerp(p.previous, p.across, alpha)
	x := float64(boxSize.Width/2) + float64(across*float64(screen.Width-boxSize.Width))
	y := float64(screen.Height) / 2
	canvas.Sprite(draw.Solid(boxSize), geom.TranslationMatrix(float32(x), float32(y)), draw.Style{Order: 1, Tint: draw.TintNRGBA(230, 90, 60, 255)})

	canvas.Sprite(draw.Solid(pillarSize), middle(screen), draw.Style{Tint: draw.TintNRGBA(60, 140, 200, 255)})
}

var (
	boxSize    = geom.Sz(64, 64)
	pillarSize = geom.Sz(96, 192)
)
