package ebitengine

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

func TestRenderer_Deliver(t *testing.T) {
	capture := driver.Capture{Size: geom.Sz(1, 1), Pixels: []byte{1, 2, 3, 4}}
	r := renderer{capture: capture}

	t.Run("returns the capture the last draw read", func(t *testing.T) {
		assert.Equal(t, r.deliver(), capture)
	})
	t.Run("returns none until the next draw reads one", func(t *testing.T) {
		assert.Equal(t, r.deliver(), driver.Capture{Pixels: []byte{}})
	})
}
