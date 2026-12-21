package main

import (
	"io/fs"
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

// game is an example the site runs: its directory in the module of the examples, slashed, the
// title and the first paragraph of its README, and the name of the picture its README shows from
// the site.
type game struct {
	Dir         string
	Title       string
	Description string
	Picture     string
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
// its words, and the picture it shows from the directory of the game on the site.
func readGame(examples, dir string) (game, error) {
	data, err := os.ReadFile(filepath.Join(examples, filepath.FromSlash(dir), "README.md"))
	if err != nil {
		return game{}, errors.Wrap(err)
	}

	g := game{Dir: dir}
	var paragraph []string
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if g.Title == "" {
			if title, ok := strings.CutPrefix(line, "# "); ok {
				g.Title = title
			}
			continue
		}
		if line == "" && len(paragraph) > 0 {
			break
		}
		if line != "" {
			paragraph = append(paragraph, line)
		}
	}
	if g.Title == "" {
		return game{}, errors.New("web: a README of no title").WithField("game", dir)
	}
	g.Description = plain(strings.Join(paragraph, " "))

	picture, ok := g.pictureIn(string(data))
	if !ok {
		return game{}, errors.New("web: a README of no picture on the site").WithField("game", dir)
	}
	g.Picture = picture

	return g, nil
}

// Source returns the address of the code of the game.
func (g game) Source() string {
	return source + g.Dir
}

// pictureIn returns the name of the PNG or GIF picture the README shows from the directory of the
// game on the site, the first where it shows several, and false where it shows none.
func (g game) pictureIn(readme string) (string, bool) {
	shown := regexp.MustCompile(`!\[[^\]]*\]\(` + regexp.QuoteMeta(site+g.Dir+"/") + `([\w-]+\.(?:png|gif))\)`)
	found := shown.FindStringSubmatch(readme)
	if found == nil {
		return "", false
	}

	return found[1], true
}

// copyPicture copies the picture of the game, which its demo draws, into its directory of the site,
// and fails for one not drawn.
func (g game) copyPicture(examples, out string) error {
	data, err := os.ReadFile(filepath.Join(examples, filepath.FromSlash(g.Dir), g.Picture))
	if errors.Is(err, fs.ErrNotExist) {
		return errors.New("web: a picture not drawn").
			WithField("game", g.Dir).
			WithField("picture", g.Picture)
	}
	if err != nil {
		return errors.Wrap(err)
	}

	if err := os.WriteFile(filepath.Join(out, filepath.FromSlash(g.Dir), g.Picture), data, 0o644); err != nil {
		return errors.Wrap(err)
	}

	return nil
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
