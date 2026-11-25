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
// and leaves functions and channels out.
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

// keeping returns the setup that keeps the scene it returns in scene.
func keeping(setup engine.Setup, scene *engine.Scene) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		s, err := setup(services)
		*scene = s

		return s, err
	}
}
