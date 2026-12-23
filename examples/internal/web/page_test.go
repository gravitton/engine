package main

import (
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
)

func TestWritePages(t *testing.T) {
	out := t.TempDir()
	games := []game{
		{Dir: "tutorial/01-hello", Title: "Hello", Description: "A window <cleared>."},
		{Dir: "showcase/grid", Title: "Grid", Description: "The map."},
	}
	assert.NoError(t, writePages(out, games))

	t.Run("indexes every game under its group, linked to its page and its code", func(t *testing.T) {
		index := read(t, filepath.Join(out, "index.html"))

		assert.Contains(t, index, `<h2>Tutorial</h2>`)
		assert.Contains(t, index, `<a href="tutorial/01-hello/" target="_blank"><strong>Hello</strong></a> – A window &lt;cleared&gt;.`)
		assert.Contains(t, index, `<a href="https://github.com/gravitton/engine/tree/main/examples/showcase/grid">Code</a>`)
	})
	t.Run("writes a page of each game that loads its compressed build", func(t *testing.T) {
		page := read(t, filepath.Join(out, "showcase", "grid", "index.html"))

		assert.Contains(t, page, "<title>Grid – Gravitton engine</title>")
		assert.Contains(t, page, `fetch("game.wasm.gz")`)
		assert.Contains(t, page, `<script src="../../wasm_exec.js"></script>`)
	})
}
