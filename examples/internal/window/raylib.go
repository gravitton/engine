//go:build raylib

package window

import (
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/raylib"
)

// New returns the raylib driver.
func New() driver.Driver {
	return raylib.New()
}
