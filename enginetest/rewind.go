package enginetest

import (
	"reflect"
	"testing"

	"github.com/gravitton/engine"
)

// CheckRewind runs two games of the config and the setup. The first steps a frame capturing
// the state it leaves and runs through play. The second does the same, restores the capture in the
// frame after, and runs through play again. It fails the test,
// through Fatalf, where the scene of the setup ends the second game holding another value than it
// ends the first with, naming the field: a value no Snapshot passes, which no restore took back.
// It compares as CheckReplay does. Both games keep no history, whatever Config.History asks, since
// the second runs longer than the first. Play is run three times, so it leaves the input as it
// found it.
func CheckRewind(t testing.TB, config engine.Config, setup engine.Setup, play func(g *Game)) {
	t.Helper()
	var run, rewound engine.Scene
	var capture engine.Capture
	config.History = 0

	g := Start(t, config, keeping(setup, &run))
	g.engine.Timeline().Capture(&capture)
	g.Step(1)
	play(g)

	capture = engine.Capture{}
	g = Start(t, config, keeping(setup, &rewound))
	g.engine.Timeline().Capture(&capture)
	g.Step(1)
	play(g)
	g.engine.Timeline().Restore(&capture)
	g.Step(1)
	play(g)

	c := comparison{seen: map[[2]uintptr]bool{}}
	root := reflect.TypeOf(run).String()
	if path, ok := c.difference(root, reflect.ValueOf(run), reflect.ValueOf(rewound)); ok {
		t.Fatalf("enginetest: the scene rewound ends with another %s than run on", path)
	}
}
