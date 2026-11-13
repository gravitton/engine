package ebitengine

import (
	"github.com/gravitton/engine/driver"
	"github.com/hajimehoshi/ebiten/v2"
)

// Driver runs a handler on Ebitengine.
type Driver struct{}

// New returns the Ebitengine driver.
func New() *Driver {
	return &Driver{}
}

// Run opens the window and runs the handler until it quits or Ebitengine fails.
func (d *Driver) Run(config driver.Config, handler driver.Handler) error {
	ebiten.SetWindowTitle(config.Title)
	ebiten.SetWindowSize(config.WindowSize().XY())
	ebiten.SetTPS(ebiten.SyncWithFPS)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetScreenClearedEveryFrame(false)

	return ebiten.RunGame(&game{handler: handler})
}
