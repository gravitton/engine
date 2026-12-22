package engine_test

import (
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
)

func TestShared_Track(t *testing.T) {
	t.Run("restores what a value tracked passes, with the state of the stack", func(t *testing.T) {
		var c engine.Capture
		profile := &tracked{}
		s := countedOf(script{2: capturing(&c), 4: restoring(&c)})
		s.every = func(*engine.Context) {
			profile.count++
		}
		g := startTracking(t, engine.Config{}, s, profile)
		g.step(5)

		assert.Equal(t, profile.count, int64(3))
		assert.Equal(t, s.count, int64(3))
	})
	t.Run("passes each value tracked once a visit, in the order tracked, before the stack", func(t *testing.T) {
		var visits []string
		first, second := &tracked{name: "first", visits: &visits}, &tracked{name: "second", visits: &visits}
		scene := &trackedScene{tracked: tracked{name: "scene", visits: &visits}}
		g := startTracking(t, engine.Config{History: time.Second}, scene, first, second)
		g.step(1)

		assert.Equal(t, visits[:3], []string{"first", "second", "scene"})
	})
	t.Run("hashes the values tracked, so a replay of another parts at once", func(t *testing.T) {
		replay := &engine.Replay{}
		recorded := &tracked{count: 1}
		g := startTracking(t, engine.Config{RecordTo: replay}, countedOf(nil), recorded)
		g.step(3)

		played := &tracked{count: 2}
		e, err := engine.New(engine.Config{PlayFrom: replay}, func(services engine.Services) (engine.Scene, error) {
			services.Shared.Track(played)

			return countedOf(nil), nil
		}, driver.Features{})
		assert.NoError(t, err)
		h := &game{Driver: screened(), t: t, engine: e}
		assert.ErrorIs(t, h.Step(h.engine, 1), engine.ErrDiverged)
	})
	t.Run("panics with ErrNotInSetup asked once the setup has returned", func(t *testing.T) {
		var shared *engine.Shared
		_, err := engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			shared = services.Shared

			return countedOf(nil), nil
		}, driver.Features{})
		assert.NoError(t, err)

		assert.PanicsWith(t, func() {
			shared.Track(&tracked{})
		}, engine.ErrNotInSetup)
	})
}

// startTracking returns the game of the config that starts with the scene, the values tracked in
// its setup, its frames a tick long.
func startTracking(t *testing.T, config engine.Config, scene engine.Scene, values ...engine.Snapshotter) *game {
	t.Helper()
	e, err := engine.New(config, func(services engine.Services) (engine.Scene, error) {
		for _, value := range values {
			services.Shared.Track(value)
		}

		return scene, nil
	}, driver.Features{})
	assert.NoError(t, err)

	return &game{Driver: screened(), t: t, engine: e}
}

// tracked is a value the scenes share: a count it passes, and the name it adds to the visits as it
// is passed, where it keeps them.
type tracked struct {
	count  int64
	name   string
	visits *[]string
}

func (s *tracked) Snapshot(visit func(pointer any)) {
	if s.visits != nil {
		*s.visits = append(*s.visits, s.name)
	}
	visit(&s.count)
}

// trackedScene is a scene that passes the tracked value it is.
type trackedScene struct {
	scripted
	tracked
}

func (s *trackedScene) Snapshot(visit func(pointer any)) {
	s.tracked.Snapshot(visit)
}
