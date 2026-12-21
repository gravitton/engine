//go:build unix || plan9

package debug_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/debug"
)

func TestRestart(t *testing.T) {
	err := debug.Restart(filepath.Join(t.TempDir(), "missing"), os.Environ())

	assert.ErrorIs(t, err, os.ErrNotExist)
}
