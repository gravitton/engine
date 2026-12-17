package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
)

func TestGamesIn(t *testing.T) {
	games, err := gamesIn(filepath.Join("..", ".."))
	assert.NoError(t, err)

	t.Run("lists the tutorial in the order of its steps, then the showcases", func(t *testing.T) {
		assert.Equal(t, games[0].Dir, "tutorial/01-hello")
		assert.Equal(t, games[1].Dir, "tutorial/02-sprite")
		assert.Equal(t, games[len(games)-1].Dir, "showcase/ui")
	})
	t.Run("lists every directory of a group that holds a program", func(t *testing.T) {
		assert.Length(t, gamesOfGroup(games, "tutorial"), 29)
		assert.Length(t, gamesOfGroup(games, "showcase"), 3)
	})
	t.Run("names and describes every game", func(t *testing.T) {
		for _, g := range games {
			assert.NotEmpty(t, g.Title, g.Dir+": ")
			assert.NotEmpty(t, g.Description, g.Dir+": ")
		}
	})
	t.Run("links the page of every game from its README", func(t *testing.T) {
		for _, g := range games {
			text := read(t, filepath.Join("..", "..", filepath.FromSlash(g.Dir), "README.md"))

			assert.Contains(t, text, "[Play it in the browser](https://gravitton.github.io/engine/"+g.Dir+"/)", g.Dir+": ")
		}
	})
	t.Run("fails for examples of no group", func(t *testing.T) {
		_, err := gamesIn(t.TempDir())

		assert.Error(t, err)
	})
}

func TestReadGame(t *testing.T) {
	t.Run("takes the first heading and the paragraph after it, in plain words", func(t *testing.T) {
		examples := readme(t, "# Snake\n\nA snake steered round a [board](../grid)\nof `grid`, **fast**.\n\nMore.\n")

		g, err := readGame(examples, "tutorial/08-snake")
		assert.NoError(t, err)
		assert.Equal(t, g, game{Dir: "tutorial/08-snake", Title: "Snake", Description: "A snake steered round a board of grid, fast."})
	})
	t.Run("takes a paragraph that ends the file", func(t *testing.T) {
		g, err := readGame(readme(t, "# Snake\n\nA snake."), "tutorial/08-snake")

		assert.NoError(t, err)
		assert.Equal(t, g.Description, "A snake.")
	})
	t.Run("fails for a README of no title", func(t *testing.T) {
		_, err := readGame(readme(t, "A snake.\n"), "tutorial/08-snake")

		assert.ErrorContains(t, err, "web: a README of no title")
	})
	t.Run("fails for a game of no README", func(t *testing.T) {
		_, err := readGame(t.TempDir(), "tutorial/08-snake")

		assert.Error(t, err)
	})
}

// readme returns a directory of examples whose snake holds the README of the text.
func readme(t *testing.T, text string) string {
	t.Helper()
	examples := t.TempDir()
	dir := filepath.Join(examples, "tutorial", "08-snake")
	assert.NoError(t, os.MkdirAll(dir, 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte(text), 0o644))

	return examples
}

// read returns the text of the file of the path.
func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	assert.NoError(t, err)

	return string(data)
}
