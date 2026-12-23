package main

import (
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
)

func TestWritePages(t *testing.T) {
	out := t.TempDir()
	games := []game{
		{Dir: "tutorial/01-hello", Title: "Hello", Description: "A window <cleared>.", Picture: "screenshot.png"},
		{Dir: "showcase/grid", Title: "Grid", Description: "The map.", Picture: "screencast.gif"},
	}
	assert.NoError(t, writePages(out, games))

	t.Run("indexes every game under its group, linked to its page and its code, with its picture", func(t *testing.T) {
		index := read(t, filepath.Join(out, "index.html"))

		assert.Contains(t, index, `<h2>Tutorial</h2>`)
		assert.Contains(t, index, `<a class="play" href="tutorial/01-hello/" target="_blank">`)
		assert.Contains(t, index, `<img src="tutorial/01-hello/screenshot.png"`)
		assert.Contains(t, index, `<h3>Hello</h3>`)
		assert.Contains(t, index, `<p>A window &lt;cleared&gt;.</p>`)
		assert.Contains(t, index, `<a class="code" href="https://github.com/gravitton/engine/tree/main/examples/showcase/grid">Code</a>`)
	})
	t.Run("numbers the steps of the tutorial alone", func(t *testing.T) {
		index := read(t, filepath.Join(out, "index.html"))

		assert.Contains(t, index, "<h2>Tutorial</h2>\n<ol class=\"games steps\">")
		assert.Contains(t, index, "<h2>Showcase</h2>\n<ol class=\"games\">")
	})
	t.Run("gives the index the style, the switch of the theme and the icon of the blog", func(t *testing.T) {
		index := read(t, filepath.Join(out, "index.html"))

		assert.Contains(t, index, `<link rel="stylesheet" href="https://gravitton.github.io/blog/css/main.css">`)
		assert.Contains(t, index, `<script src="https://gravitton.github.io/blog/js/theme.js"></script>`)
		assert.Contains(t, index, `<link rel="icon" type="image/svg+xml" href="https://gravitton.github.io/blog/images/favicon.svg">`)
	})
	t.Run("heads the index as the blog is, with the engine as the current site", func(t *testing.T) {
		index := read(t, filepath.Join(out, "index.html"))

		assert.Contains(t, index, `<a class="site-title" href="https://gravitton.github.io/blog/">`)
		assert.Contains(t, index, `<a href="https://gravitton.github.io/blog/">Blog</a>
<a href="./" aria-current="true">Engine</a>
<a href="https://github.com/gravitton">GitHub</a>`)
	})
	t.Run("writes a page of each game that loads its compressed build", func(t *testing.T) {
		page := read(t, filepath.Join(out, "showcase", "grid", "index.html"))

		assert.Contains(t, page, "<title>Grid – Gravitton engine</title>")
		assert.Contains(t, page, `fetch("game.wasm.gz")`)
		assert.Contains(t, page, `<script src="../../wasm_exec.js"></script>`)
	})
}
