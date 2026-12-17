package main

import (
	"bufio"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/gravitton/errors"
)

// The groups of the examples, in the order the index lists them.
var groups = []string{"tutorial", "showcase"}

// game is an example the site runs: its directory in the module of the examples, slashed, and the
// title and the first paragraph of its README.
type game struct {
	Dir         string
	Title       string
	Description string
}

// gamesIn returns the games of the examples in the directory, the tutorial in the order of its
// steps and then the showcases by name: every directory of a group holding a main.go, and an error
// for one of them with no README.
func gamesIn(examples string) ([]game, error) {
	var games []game
	for _, group := range groups {
		entries, err := os.ReadDir(filepath.Join(examples, group))
		if err != nil {
			return nil, errors.Wrap(err)
		}
		for _, entry := range entries {
			dir := path.Join(group, entry.Name())
			if !entry.IsDir() || !exists(filepath.Join(examples, dir, "main.go")) {
				continue
			}
			g, err := readGame(examples, dir)
			if err != nil {
				return nil, err
			}
			games = append(games, g)
		}
	}

	return games, nil
}

// readGame returns the game of the directory, named and described by its README: the title its
// first heading gives and the paragraph after it, its links reduced to their text and its code to
// its words.
func readGame(examples, dir string) (game, error) {
	file, err := os.Open(filepath.Join(examples, filepath.FromSlash(dir), "README.md"))
	if err != nil {
		return game{}, errors.Wrap(err)
	}
	defer file.Close()

	g := game{Dir: dir}
	var paragraph []string
	lines := bufio.NewScanner(file)
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		switch {
		case g.Title == "" && strings.HasPrefix(line, "# "):
			g.Title = strings.TrimPrefix(line, "# ")
		case g.Title != "" && line != "":
			paragraph = append(paragraph, line)
		case len(paragraph) > 0:
			g.Description = plain(strings.Join(paragraph, " "))
			return g, nil
		}
	}
	if err := lines.Err(); err != nil {
		return game{}, errors.Wrap(err)
	}
	if g.Title == "" {
		return game{}, errors.New("web: a README of no title").WithField("game", dir)
	}
	g.Description = plain(strings.Join(paragraph, " "))

	return g, nil
}

// Source returns the address of the code of the game.
func (g game) Source() string {
	return source + g.Dir
}

// exists reports whether there is a file at the path.
func exists(name string) bool {
	_, err := os.Stat(name)

	return err == nil
}

// plain returns the Markdown of the text as words: a link as its text, code without its backticks
// and emphasis without its asterisks.
func plain(text string) string {
	text = link.ReplaceAllString(text, "$1")

	return strings.NewReplacer("`", "", "**", "", "*", "").Replace(text)
}

// link matches a Markdown link, inline or by reference, its text the first group.
var link = regexp.MustCompile(`\[([^\]]*)\](?:\([^)]*\)|\[[^\]]*\])`)

// gamesOfGroup returns the games of the group, in the order given.
func gamesOfGroup(games []game, group string) []game {
	return slices.DeleteFunc(slices.Clone(games), func(g game) bool {
		return path.Dir(g.Dir) != group
	})
}
