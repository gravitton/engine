package enginetest

import (
	"reflect"
	"testing"

	"github.com/gravitton/engine"
)

// CheckReplay runs a game of the config and the setup through play, recording it, and plays the
// recording back on a game of its own, to its end. It fails the test, through Fatalf, where a tick
// played back diverges, and where the scene of the setup ends the playback holding another value
// than it ended the recording with, naming the field: a value a tick sets otherwise on another run
// that no Snapshot passes, so no hash caught it. It follows pointers, slices, maps and interfaces,
// and leaves out functions, channels, the screen, the views and the canvases a scene draws through,
// the services of the engine and the tools of debug, all outside the timeline.
func CheckReplay(t testing.TB, config engine.Config, setup engine.Setup, play func(g *Game)) {
	t.Helper()
	var recorded, played engine.Scene
	replay := &engine.Replay{}

	config.RecordTo = replay
	g := Start(t, config, keeping(setup, &recorded))
	play(g)

	config.RecordTo, config.PlayFrom = nil, replay
	g = Start(t, config, keeping(setup, &played))
	for !g.IsEnded() {
		g.Step(1)
	}

	c := comparison{seen: map[[2]uintptr]bool{}}
	root := reflect.TypeOf(recorded).String()
	if path, ok := c.difference(root, reflect.ValueOf(recorded), reflect.ValueOf(played)); ok {
		t.Fatalf("enginetest: the scene played back ends with another %s than recorded", path)
	}
}

// CheckReplayFile plays the replay written to the file back on a game of the config and the setup,
// to its end, so a run recorded on one machine is checked on another. It fails the test, through
// Fatalf, where the file cannot be read or holds no replay, where the replay started from state
// laid out otherwise, and where a tick played back diverges from the state it left when recorded.
func CheckReplayFile(t testing.TB, config engine.Config, setup engine.Setup, path string) {
	t.Helper()
	replay := &engine.Replay{}
	if err := replay.ReadFile(path); err != nil {
		t.Fatalf("enginetest: the replay of %s could not be read: %v", path, failure{err})

		return
	}

	config.RecordTo, config.PlayFrom = nil, replay
	g := Start(t, config, setup)
	for !g.IsEnded() {
		g.Step(1)
	}
}

// keeping returns the setup that keeps the scene it returns in scene.
func keeping(setup engine.Setup, scene *engine.Scene) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		s, err := setup(services)
		*scene = s

		return s, err
	}
}
