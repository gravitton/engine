package debug_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/debug"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

var (
	_ engine.Scene        = (*debug.Overlay)(nil)
	_ engine.FrameWatcher = (*debug.Overlay)(nil)
)

func TestOverlay_Add(t *testing.T) {
	t.Run("calls the inspectors in the order added while shown alone", func(t *testing.T) {
		var order []string
		g, overlay := startOverlay(t)
		overlay.Add(inspectorFunc(func(*engine.Screen, *debug.Report) {
			order = append(order, "first")
		}))
		overlay.Add(inspectorFunc(func(*engine.Screen, *debug.Report) {
			order = append(order, "second")
		}))

		g.Step(1)
		assert.Empty(t, order)
		g.Press(input.KeyF3)
		g.Step(1)
		assert.Equal(t, order[:2], []string{"first", "second"})
	})
	t.Run("draws what the inspectors draw and the lines they report, emptied every draw", func(t *testing.T) {
		g, overlay := startOverlay(t)
		overlay.Add(inspectorFunc(func(screen *engine.Screen, report *debug.Report) {
			screen.Stroke(&box, draw.Stroke{Width: 1}, geom.IdentityMatrix[float64](), draw.Style{Order: 5})
			report.Add("crates", 3)
		}))

		g.Press(input.KeyF3)
		g.Step(2)
		lines := linesOf(g, overlay)
		assert.Equal(t, lines[len(lines)-1], "crates 3")
		assert.Length(t, g.CommandsOfOrder(5), 1)
		assert.Length(t, slices.DeleteFunc(lines, func(line string) bool { return line != "crates 3" }), 1)
	})
}

func TestOverlay_Watch(t *testing.T) {
	t.Run("shows the mean and the 99th percentile of the frames and the counts of the last", func(t *testing.T) {
		g, overlay := startOverlay(t)

		g.Press(input.KeyF3)
		g.Step(40)
		lines := linesOf(g, overlay)
		assert.Equal(t, lines[0], "frame 16.7 ms  p99 16.7 ms")
		assert.True(t, strings.HasPrefix(lines[1], "ticks 1  draws "))
	})
	t.Run("measures the 99th percentile among the slowest frames", func(t *testing.T) {
		g, overlay := startOverlay(t)

		g.Press(input.KeyF3)
		for frame := range 120 {
			g.Input.Elapsed = 10 * time.Millisecond
			if frame%60 == 7 {
				g.Input.Elapsed = 100 * time.Millisecond
			}
			g.Step(1)
		}
		assert.Equal(t, linesOf(g, overlay)[0], "frame 11.6 ms  p99 100.0 ms")
	})
	t.Run("allocates nothing but on the frames it measures again", func(t *testing.T) {
		var overlay debug.Overlay
		statistics := engine.FrameStatistics{Elapsed: time.Millisecond}
		for range 301 {
			overlay.Watch(engine.Drawing{}, nil, statistics)
		}

		assert.AllocatesRuns(t, func() {
			overlay.Watch(engine.Drawing{}, nil, statistics)
		}, 0, 29)
	})
}

func TestOverlay_Tick(t *testing.T) {
	t.Run("is hidden at the start, drawing nothing", func(t *testing.T) {
		g, overlay := startOverlay(t)

		g.Step(1)
		assert.False(t, overlay.IsShown())
		assert.Empty(t, g.Commands())
	})
	t.Run("is shown and hidden by its toggle", func(t *testing.T) {
		g, overlay := startOverlay(t)

		g.Press(input.KeyF3)
		assert.True(t, overlay.IsShown())
		g.Press(input.KeyF3)
		assert.False(t, overlay.IsShown())
	})
	t.Run("shows where the game stands in its history, back from the newest tick kept", func(t *testing.T) {
		overlay := &debug.Overlay{}
		g := enginetest.Start(t, engine.Config{History: time.Second}, func(services engine.Services) (engine.Scene, error) {
			overlay.Font = text.BasicFont(services.Textures)
			return &tooled{tools: []engine.Scene{overlay, &debug.Loop{}}}, nil
		})
		g.Step(1)
		g.Press(input.KeyF3)
		g.Step(28)
		assert.Equal(t, linesOf(g, overlay), []string{"history 0.0 s of 0.5 s"})

		g.Press(input.KeyF5)
		g.Step(10)
		assert.Equal(t, linesOf(g, overlay), []string{"history -0.3 s of 0.5 s"})
	})
	t.Run("shows no history without one", func(t *testing.T) {
		g, overlay := startOverlay(t)

		g.Press(input.KeyF3)
		g.Step(1)
		assert.False(t, slices.ContainsFunc(linesOf(g, overlay), func(line string) bool {
			return strings.HasPrefix(line, "history")
		}))
	})
	t.Run("is toggled by a key of its own", func(t *testing.T) {
		g, overlay := startOverlay(t)
		overlay.Toggle = input.KeyF2

		g.Press(input.KeyF3)
		assert.False(t, overlay.IsShown())
		g.Press(input.KeyF2)
		assert.True(t, overlay.IsShown())
	})
}

// startOverlay returns a game of an overlay in the basic font, watching its frames.
func startOverlay(t *testing.T) (*enginetest.Game, *debug.Overlay) {
	t.Helper()
	overlay := &debug.Overlay{}
	g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		overlay.Font = text.BasicFont(services.Textures)
		services.Watchers.Add(overlay)

		return overlay, nil
	})

	return g, overlay
}

// linesOf returns the lines the overlay drew in the last frame.
func linesOf(g *enginetest.Game, overlay *debug.Overlay) []string {
	return slices.Collect(overlay.Font.Texts(g.Annotations(), g.Commands()))
}

// inspectorFunc is an inspector that calls the function.
type inspectorFunc func(screen *engine.Screen, report *debug.Report)

func (i inspectorFunc) Inspect(screen *engine.Screen, report *debug.Report) {
	i(screen, report)
}

var box = func() draw.Path {
	var path draw.Path
	path.Box(geom.BoxFromSize(geom.Sz(10.0, 10)))

	return path
}()
