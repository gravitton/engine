package engine_test

import (
	"testing"
	"time"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
)

func TestWatchers_Add(t *testing.T) {
	t.Run("calls every watcher once a frame, in the order added", func(t *testing.T) {
		var order []string
		first := watcherFunc(func(engine.Drawing) {
			order = append(order, "first")
		})
		second := watcherFunc(func(engine.Drawing) {
			order = append(order, "second")
		})
		e, err := engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			services.Watchers.Add(first)
			services.Watchers.Add(second)

			return &scripted{}, nil
		}, driver.Features{})
		assert.NoError(t, err)
		g := &game{Driver: headless.New(), t: t, engine: e}

		g.step(2)
		assert.Equal(t, order, []string{"first", "second", "first", "second"})
	})
	t.Run("panics with ErrInTick asked from a tick", func(t *testing.T) {
		var watchers *engine.Watchers
		scene := &scripted{every: func(*engine.Context) {
			assert.PanicsWith(t, func() {
				watchers.Add(watcherFunc(func(engine.Drawing) {}))
			}, engine.ErrInTick)
		}}
		e, err := engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			watchers = services.Watchers

			return scene, nil
		}, driver.Features{})
		assert.NoError(t, err)
		g := &game{Driver: headless.New(), t: t, engine: e}

		g.step(1)
		assert.Equal(t, scene.ticks, 1)
	})
}

func TestFrameStatistics(t *testing.T) {
	t.Run("are how long the frame was, the ticks it ran and what it sent the driver", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Draw(unit, at(0), draw.Style{})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Statistics, engine.FrameStatistics{Elapsed: g.Input.Elapsed, Ticks: 1, Draws: 1, Vertices: 4})
	})
	t.Run("count no tick for a frame too short for one", func(t *testing.T) {
		g := start(t, sceneFunc(func(*engine.Screen) {}))

		g.Input.Elapsed = time.Millisecond
		g.step(1)
		assert.Equal(t, g.recording.Statistics.Ticks, 0)
	})
	t.Run("hold the time dropped past the ticks a frame may run", func(t *testing.T) {
		g := start(t, sceneFunc(func(*engine.Screen) {}))

		g.Input.Elapsed = time.Second
		g.step(1)
		tick := time.Second / clock.TickRate
		assert.Equal(t, g.recording.Statistics.Ticks, 4)
		assert.Equal(t, g.recording.Statistics.Dropped, time.Second-4*tick)
	})
}
