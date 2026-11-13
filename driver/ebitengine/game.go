package ebitengine

import (
	"errors"
	"image/color"

	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
	"github.com/hajimehoshi/ebiten/v2"
)

// game is the ebiten.Game of a handler. With the TPS synced to the display, every Update is
// followed by one Draw, so Update runs the frame and Draw presents it.
type game struct {
	handler driver.Handler
	input   driver.Input
	frame   driver.Frame
	fill    color.RGBA
}

func (g *game) Update() error {
	g.input.Close = ebiten.IsWindowBeingClosed()

	err := g.handler.Frame(&g.input, &g.frame)
	if errors.Is(err, driver.ErrQuit) {
		return ebiten.Termination
	}

	return err
}

// Draw clears the screen itself, Ebitengine's own clear being off, so the frame's clears are the
// only pass over every pixel. A clear's color is passed through the fill field, since a pointer
// boxes into a color.Color without the allocation the value would cost.
func (g *game) Draw(screen *ebiten.Image) {
	if len(g.frame.Clears) == 0 {
		screen.Clear()
	}
	for _, c := range g.frame.Clears {
		g.fill = c.Color
		screen.Fill(&g.fill)
	}
}

// Layout is never called, Ebitengine calling LayoutF instead; it is LayoutF rounded up.
func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return geom.Sz(g.LayoutF(float64(outsideWidth), float64(outsideHeight))).Ceil().Int().XY()
}

// LayoutF makes the screen one pixel per pixel of the display, so nothing is scaled. It takes the
// outside size unrounded, which Layout cannot at a fractional scale.
func (g *game) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	return geom.Sz(outsideWidth, outsideHeight).Scale(g.deviceScaleFactor()).XY()
}

// deviceScaleFactor returns the scale of the monitor of the window, or 1 when there is none.
func (g *game) deviceScaleFactor() float64 {
	monitor := ebiten.Monitor()
	if monitor == nil {
		return 1
	}

	return monitor.DeviceScaleFactor()
}
