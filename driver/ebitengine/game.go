package ebitengine

import (
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
	"github.com/hajimehoshi/ebiten/v2"
)

// game is the ebiten.Game of a handler. With the TPS synced to the display, every Update is
// followed by one Draw, so Update runs the frame and Draw presents it.
type game struct {
	handler  driver.Handler
	input    driver.Input
	frame    driver.Frame
	clock    clock
	sampler  sampler
	renderer renderer
	monitor  func() *ebiten.MonitorType

	fullscreen    bool
	setFullscreen func(fullscreen bool)

	cursorHidden    bool
	setCursorHidden func(hidden bool)
}

func newGame(handler driver.Handler) *game {
	return &game{handler: handler, renderer: newRenderer(), monitor: ebiten.Monitor, setFullscreen: ebiten.SetFullscreen, setCursorHidden: setCursorHidden}
}

// setCursorHidden hides the cursor over the window, or shows it.
func setCursorHidden(hidden bool) {
	if hidden {
		ebiten.SetCursorMode(ebiten.CursorModeHidden)
		return
	}

	ebiten.SetCursorMode(ebiten.CursorModeVisible)
}

// Update measures the time since the previous Update, none for the first, samples the input with
// the screenshot the previous Draw read, none where Ebitengine skipped it, runs the frame and
// applies its textures, so none is lost to a skipped Draw, and the window and the cursor it asks
// for.
func (g *game) Update() error {
	g.input.Elapsed = g.clock.elapsed()
	g.sampler.sample(&g.input)
	g.input.Screenshot = g.renderer.deliver()

	if err := g.handler.Frame(&g.input, &g.frame); err != nil {
		return g.result(err)
	}

	g.renderer.apply(&g.frame)
	g.fill()
	g.point()

	return nil
}

// result returns what Update ends the game with for the error of the handler: Termination for an
// ErrQuit, which RunGame turns into nil, and any other error as it is.
func (g *game) result(err error) error {
	if errors.Is(err, driver.ErrQuit) {
		return ebiten.Termination
	}

	return err
}

// fill makes the window fill its display, or a window again, where the frame asks for other than
// the frame before, so a window the player leaves the full screen of stays so until the game asks
// again.
func (g *game) fill() {
	if g.frame.Fullscreen == g.fullscreen {
		return
	}

	g.fullscreen = g.frame.Fullscreen
	g.setFullscreen(g.fullscreen)
}

// point hides the cursor or shows it again, where the frame asks for other than the frame before.
func (g *game) point() {
	if g.frame.CursorHidden == g.cursorHidden {
		return
	}

	g.cursorHidden = g.frame.CursorHidden
	g.setCursorHidden(g.cursorHidden)
}

// Draw presents the frame on the screen, and reads the screen back when the frame asks for it.
func (g *game) Draw(screen *ebiten.Image) {
	g.renderer.draw(screen, &g.frame)
}

// Layout is never called, Ebitengine calling LayoutF instead; it is LayoutF rounded up.
func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return geom.Sz(g.LayoutF(float64(outsideWidth), float64(outsideHeight))).Ceil().Int().XY()
}

// LayoutF makes the screen one pixel per pixel of the display, so nothing is scaled, and reports
// the size of the screen, rounded up as Ebitengine rounds it, and the scale of the display. It
// takes the outside size unrounded, which Layout cannot at a fractional scale.
func (g *game) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	scale := g.deviceScaleFactor()
	screen := geom.Sz(outsideWidth, outsideHeight).Scale(scale)
	g.input.Screen, g.input.Scale = screen.Ceil().Int(), scale

	return screen.XY()
}

// deviceScaleFactor returns the scale of the monitor of the window, or 1 when there is none.
func (g *game) deviceScaleFactor() float64 {
	monitor := g.monitor()
	if monitor == nil {
		return 1
	}

	return monitor.DeviceScaleFactor()
}
