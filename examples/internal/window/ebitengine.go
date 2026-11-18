//go:build !raylib

package window

import (
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/ebitengine"
)

// New returns the Ebitengine driver.
func New() driver.Driver {
	return ebitengine.New()
}
