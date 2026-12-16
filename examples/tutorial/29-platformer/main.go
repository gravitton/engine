// Platformer is a game step of the tutorial, the steps since the last game in one: a hero run and
// jumped across three caves of solid tiles, shooting the slimes that patrol them and collecting
// their coins on the way to the flag, the cave lit by a lamp, under a menu, a pause and settings,
// the levels cleared and the settings kept between runs. Run with -files, it reads its levels,
// pictures and sounds from a directory and shows a file changed there while it runs.
package main

import (
	"embed"
	"flag"
	"io/fs"
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	geom "github.com/gravitton/geometry"
)

const (
	tileSize = 16
	margin   = 4
	spacing  = 10
	fontSize = 20
)

const (
	orderTile int32 = iota
	orderCoin
	orderSlime
	orderShot
	orderHero
	orderLight
	orderText
)

//go:embed assets
var embedded embed.FS

var (
	config  = engine.Config{Title: "Platformer", Size: geom.Sz(960, 540), Files: files()}
	view    = geom.BoxFromSize(geom.Sz(320.0, 180.0))
	black   = draw.RGB(0, 0, 0)
	ambient = draw.RGB(84, 90, 136)
	cave    = draw.RGB(70, 76, 120)
	night   = draw.RGB(26, 26, 40)
	white   = draw.RGB(236, 238, 246)
	warm    = draw.RGB(255, 226, 170)
	ember   = draw.RGB(255, 150, 60)
	gold    = draw.RGB(120, 100, 40)
	green   = draw.RGB(60, 130, 80)
	blue    = draw.RGB(90, 170, 250)
	muted   = draw.RGB(130, 134, 156)
)

func main() {
	directory := flag.String("files", "", "read the files from the directory, showing those that change")
	file := flag.String("save", "", "the file the profile is kept in, in the user's configuration directory by default")
	flag.Parse()

	path, err := profilePath(*file)
	if err != nil {
		slog.Error("profile file", "err", err)
		os.Exit(1)
	}

	run := config
	if *directory != "" {
		run.Files, run.HotReload = os.DirFS(*directory), true
	}

	if err := engine.Run(run, setupAt(path), window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

// files returns the files embedded in the game.
func files() fs.FS {
	files, err := fs.Sub(embedded, "assets")
	if err != nil {
		panic(err)
	}

	return files
}

// setupAt returns the setup of the game keeping its profile in the file of the path, which opens
// on the title.
func setupAt(path string) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		g, err := newGame(services, path)
		if err != nil {
			return nil, err
		}

		return g.title, nil
	}
}
