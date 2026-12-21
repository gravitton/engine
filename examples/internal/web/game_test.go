package main

import (
	"io/fs"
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

			assert.Contains(t, text, "[Play it in the browser]("+site+g.Dir+"/)", g.Dir+": ")
		}
	})
	t.Run("shows the picture of every game from the site", func(t *testing.T) {
		for _, g := range games {
			assert.Contains(t, []string{"screenshot.png", "screencast.gif"}, g.Picture, g.Dir+": ")
		}
	})
	t.Run("fails for examples of no group", func(t *testing.T) {
		_, err := gamesIn(t.TempDir())

		assert.Error(t, err)
	})
}

func TestReadGame(t *testing.T) {
	t.Run("takes the first heading and the paragraph after it, in plain words", func(t *testing.T) {
		examples := readme(t, "# Snake\n\nA snake steered round a [board](../grid)\nof `grid`, **fast**.\n\nMore.\n\n"+snakePicture+"\n")

		g, err := readGame(examples, "tutorial/08-snake")
		assert.NoError(t, err)
		assert.Equal(t, g, game{
			Dir:         "tutorial/08-snake",
			Title:       "Snake",
			Description: "A snake steered round a board of grid, fast.",
			Picture:     "screencast.gif",
		})
	})
	t.Run("takes the picture wherever the README shows it, after a badge", func(t *testing.T) {
		badge := "![Go](https://img.shields.io/badge/go-blue.svg)"
		g, err := readGame(readme(t, badge+"\n"+snakePicture+"\n# Snake\n\nA snake."), "tutorial/08-snake")

		assert.NoError(t, err)
		assert.Equal(t, g.Picture, "screencast.gif")
	})
	t.Run("takes a paragraph that ends the file", func(t *testing.T) {
		g, err := readGame(readme(t, snakePicture+"\n# Snake\n\nA snake."), "tutorial/08-snake")

		assert.NoError(t, err)
		assert.Equal(t, g.Description, "A snake.")
	})
	t.Run("fails for a README of no title", func(t *testing.T) {
		_, err := readGame(readme(t, "A snake.\n\n"+snakePicture+"\n"), "tutorial/08-snake")

		assert.ErrorContains(t, err, "web: a README of no title")
	})
	t.Run("fails for a README of no picture, or one not on the site of the game", func(t *testing.T) {
		for _, picture := range []string{
			"",
			"![Snake](screencast.gif)",
			"![Snake](" + site + "tutorial/13-breakout/screencast.gif)",
			"![Snake](" + site + "tutorial/08-snake/)",
			"![Snake](" + site + "tutorial/08-snake/assets/apple.png)",
			"![Snake](" + site + "tutorial/08-snake/..)",
			"![Snake](" + site + "tutorial/08-snake/main.go)",
			"![Snake](" + site + "tutorial/08-snake/screencast.gif \"The snake\")",
		} {
			_, err := readGame(readme(t, "# Snake\n\nA snake.\n\n"+picture+"\n"), "tutorial/08-snake")

			assert.ErrorContains(t, err, "web: a README of no picture on the site", picture+": ")
		}
	})
	t.Run("fails for a game of no README", func(t *testing.T) {
		_, err := readGame(t.TempDir(), "tutorial/08-snake")

		assert.Error(t, err)
	})
}

func TestGame_CopyPicture(t *testing.T) {
	t.Run("copies the picture into the directory of the game on the site", func(t *testing.T) {
		examples, out := drawn(t), t.TempDir()
		assert.NoError(t, os.MkdirAll(filepath.Join(out, "tutorial", "08-snake"), 0o755))

		assert.NoError(t, snake.copyPicture(examples, out))
		assert.Equal(t, read(t, filepath.Join(out, "tutorial", "08-snake", "screencast.gif")), "GIF")
	})
	t.Run("fails for a picture not drawn", func(t *testing.T) {
		err := snake.copyPicture(t.TempDir(), t.TempDir())

		assert.ErrorContains(t, err, "web: a picture not drawn")
	})
	t.Run("fails for a site it cannot write into", func(t *testing.T) {
		err := snake.copyPicture(drawn(t), t.TempDir())

		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("fails for a picture it cannot read", func(t *testing.T) {
		examples := t.TempDir()
		assert.NoError(t, os.MkdirAll(filepath.Join(examples, "tutorial", "08-snake", "screencast.gif"), 0o755))

		err := snake.copyPicture(examples, t.TempDir())

		assert.Error(t, err)
		assert.NotErrorIs(t, err, fs.ErrNotExist)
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

// drawn returns a directory of examples whose snake holds its screencast.
func drawn(t *testing.T) string {
	t.Helper()
	examples := t.TempDir()
	dir := filepath.Join(examples, "tutorial", "08-snake")
	assert.NoError(t, os.MkdirAll(dir, 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "screencast.gif"), []byte("GIF"), 0o644))

	return examples
}

// read returns the text of the file of the path.
func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	assert.NoError(t, err)

	return string(data)
}

var (
	// snake is a game that shows its screencast.
	snake = game{Dir: "tutorial/08-snake", Picture: "screencast.gif"}
	// snakePicture is the image of a README of the snake that shows its screencast from the site.
	snakePicture = "![Snake](" + site + snake.Dir + "/" + snake.Picture + ")"
)
