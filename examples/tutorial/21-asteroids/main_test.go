package main

import (
	"flag"
	"path/filepath"
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
)

const flightFile = "testdata/flight.replay"

func TestSetup(t *testing.T) {
	t.Run("opens on the title", func(t *testing.T) {
		g, opened := titled(t)

		assert.Contains(t, texts(g, opened.game.font), "ASTEROIDS")
	})
	t.Run("scatters the same rocks from one seed, and others from another", func(t *testing.T) {
		assert.Equal(t, scattered(t, seed), scattered(t, seed))
		assert.NotEqual(t, scattered(t, seed+1), scattered(t, seed))
	})
}

func TestReplay(t *testing.T) {
	t.Run("plays a flight back as it was recorded", func(t *testing.T) {
		enginetest.CheckReplay(t, config, setupIn(t), fly)
	})
	t.Run("plays back the flight of the file, recorded on another machine", func(t *testing.T) {
		if *record {
			recording := config
			recording.RecordTo = &engine.Replay{}
			fly(enginetest.Start(t, recording, setupIn(t)))
			assert.NoError(t, recording.RecordTo.WriteFile(flightFile))
		}

		enginetest.CheckReplayFile(t, config, setupIn(t), flightFile)
	})
}

// assertPlaying asserts that the game fades from the title into the play, which shows its
// status once the fade is over.
func assertPlaying(t *testing.T, g *enginetest.Game, opened *title) {
	t.Helper()

	g.Step(2 * fadeTicks)
	assert.Contains(t, texts(g, opened.game.font), "SCORE 0   LIVES 3   WAVE 1   CRYSTALS 0")
}

// fly starts a game from the title and flies through it: turning, thrusting and firing at once
// and apart, the map shown, the view turned with the ship and zoomed, shooting rocks apart and
// thrusting straight on across an edge of the world.
func fly(g *enginetest.Game) {
	g.Press(input.KeySpace)
	g.Step(2*fadeTicks + 2)

	moves := []struct {
		frames int
		keys   []input.Key
	}{
		{90, []input.Key{input.KeySpace, input.KeyArrowRight}},
		{40, []input.Key{input.KeyArrowUp}},
		{120, []input.Key{input.KeySpace, input.KeyArrowUp, input.KeyArrowLeft}},
		{30, []input.Key{input.KeyTab, input.KeyArrowUp}},
		{1, []input.Key{input.KeyC}},
		{200, []input.Key{input.KeySpace, input.KeyD}},
		{150, []input.Key{input.KeySpace, input.KeyW, input.KeyA}},
		{300, []input.Key{input.KeySpace, input.KeyArrowRight}},
		{250, []input.Key{input.KeyW}},
		{200, []input.Key{input.KeySpace, input.KeyArrowRight}},
	}
	for _, move := range moves {
		g.Input.Keys = input.SetOf(move.keys...)
		g.Step(move.frames)
	}
	g.Input.Keys = input.Set[input.Key]{}
	g.Scroll(-2, g.Input.Cursor)
	g.Step(60)
}

// scattered returns where the rocks of the first wave of a game of the seed start.
func scattered(t *testing.T, seed uint64) []rock {
	seeded := config
	seeded.Seed = seed
	_, p := playingWith(t, seeded)

	return slices.Clone(p.rocks)
}

// playing returns a game started on a play, a frame into it, and the play.
func playing(t *testing.T) (*enginetest.Game, *play) {
	return playingWith(t, config)
}

// playingWith returns a game of the config started on a play, a frame into it, and the play.
func playingWith(t *testing.T, config engine.Config) (*enginetest.Game, *play) {
	t.Helper()

	var p *play
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		shared, err := newGame(services, filepath.Join(t.TempDir(), "best.save"))
		if err != nil {
			return nil, err
		}
		p = newPlay(shared)

		return p, nil
	})
	g.Step(1)

	return g, p
}

// titled returns the game of the setup, a frame into it, and the title it opened on.
func titled(t *testing.T) (*enginetest.Game, *title) {
	t.Helper()

	var opened *title
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		s, err := setupIn(t)(services)
		opened = s.(*title)

		return s, err
	})
	g.Step(1)

	return g, opened
}

// setupIn returns the setup of the game keeping its best score in a file of a directory of the
// test, none kept yet.
func setupIn(t *testing.T) engine.Setup {
	return setupAt(filepath.Join(t.TempDir(), "best.save"))
}

// texts returns the texts the last frame drew in the font.
func texts(g *enginetest.Game, font text.Font) []string {
	return slices.Collect(font.Texts(g.Annotations(), g.Commands()))
}

var record = flag.Bool("record", false, "write the flight of the replay test to "+flightFile)
