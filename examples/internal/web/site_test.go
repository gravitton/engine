package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
)

func TestBuild(t *testing.T) {
	t.Run("fails for a directory not of a site and keeps what it holds", func(t *testing.T) {
		out := t.TempDir()
		kept := filepath.Join(out, "go.mod")
		assert.NoError(t, os.WriteFile(kept, nil, 0o644))

		err := build(filepath.Join("..", ".."), out)

		assert.ErrorContains(t, err, "web: a directory not of a site")
		assert.True(t, exists(kept))
	})
}
