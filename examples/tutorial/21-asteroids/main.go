// Asteroids is a game step of the tutorial, every step before it in one game: a ship among rocks
// drifting in a world larger than the screen and wrapped at its edges, shooting them apart into
// smaller ones and collecting the crystals they leave, wave after wave, the best score kept between
// runs. With -record the run is written to a file when the window closes, and with -replay a run
// written so is played back.
package main

import (
	"flag"
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	geom "github.com/gravitton/geometry"
)

const (
	seed      = 2026
	fadeTicks = 24
	margin    = 12
	lineWidth = 2
)

const (
	orderStar int32 = iota
	orderCrystal
	orderRock
	orderShot
	orderShip
	orderText
	orderMap
	orderMapBody
)

var (
	config     = engine.Config{Title: "Asteroids", Size: geom.Sz(960, 540), Seed: seed}
	background = draw.RGB(8, 10, 20)
	slate      = draw.RGB(58, 54, 66)
	ash        = draw.RGB(150, 140, 160)
	white      = draw.RGB(230, 236, 250)
	orange     = draw.RGB(255, 150, 60)
	gold       = draw.RGB(255, 220, 120)
	teal       = draw.RGB(90, 230, 210)
	muted      = draw.RGB(120, 126, 150)
	backdrop   = draw.NRGBA(0, 0, 0, 200)
	black      = draw.RGB(0, 0, 0)
	unit       = draw.SolidSprite(geom.SzU(1))
)

func main() {
	recordTo := flag.String("record", "", "write the run to the file when the window closes")
	playFrom := flag.String("replay", "", "play back the run of the file")
	file := flag.String("best", "", "the file the best score is kept in, in the user's configuration directory by default")
	flag.Parse()

	path, err := bestPath(*file)
	if err != nil {
		slog.Error("best score file", "err", err)
		os.Exit(1)
	}

	run := config
	if *recordTo != "" {
		run.RecordTo = &engine.Replay{}
	}
	if *playFrom != "" {
		replay, err := load(*playFrom)
		if err != nil {
			slog.Error("load replay", "path", *playFrom, "err", err)
			os.Exit(1)
		}
		run.Title, run.PlayFrom = "Replay of "+*playFrom, replay
	}

	if err := engine.Run(run, setupAt(path), window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
	if *recordTo != "" {
		if err := store(*recordTo, run.RecordTo); err != nil {
			slog.Error("store replay", "path", *recordTo, "err", err)
			os.Exit(1)
		}
	}
}

// setupAt returns the setup of the game keeping its best score in the file of the path, which
// opens on the title.
func setupAt(path string) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		g, err := newGame(services, path)
		if err != nil {
			return nil, err
		}

		return &title{game: g}, nil
	}
}

// load returns the replay of the file.
func load(path string) (*engine.Replay, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	replay := &engine.Replay{}
	if err := replay.UnmarshalBinary(data); err != nil {
		return nil, err
	}

	return replay, nil
}

// store writes the replay to the file.
func store(path string, replay *engine.Replay) error {
	data, err := replay.MarshalBinary()
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
