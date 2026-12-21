package debug_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/debug"
)

func TestRestart(t *testing.T) {
	assert.ErrorIs(t, debug.Restart("game", nil), debug.ErrNoRestart)
}
