package debug_test

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/debug"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
)

var (
	_ engine.Scene        = (*debug.Reporter)(nil)
	_ engine.FrameWatcher = (*debug.Reporter)(nil)
)

func TestReporter_Watch(t *testing.T) {
	t.Run("writes the replay of the run and the picture of the screen once its key is pressed", func(t *testing.T) {
		reporter, console := reporterIn(t, t.TempDir())
		g := startReporter(t, reporter)

		g.Step(5)
		g.Press(input.KeyF8)
		waitFor(t, g, said(console))
		written := strings.TrimPrefix(console.Lines()[0], "bug report written to ")
		replay := &engine.Replay{}
		assert.NoError(t, replay.ReadFile(written+".replay"))
		file, err := os.Open(written + ".png")
		assert.NoError(t, err)
		picture, err := png.Decode(file)
		assert.NoError(t, err)
		assert.NoError(t, file.Close())
		assert.Equal(t, picture.Bounds().Dx(), 640)
	})
	t.Run("writes the replay alone without the screenshots", func(t *testing.T) {
		reporter, console := reporterIn(t, t.TempDir())
		g := startReporter(t, reporter)
		reporter.Screenshots = nil

		g.Press(input.KeyF8)
		waitFor(t, g, said(console))
		written := strings.TrimPrefix(console.Lines()[0], "bug report written to ")
		_, err := os.Stat(written + ".png")
		assert.ErrorIs(t, err, os.ErrNotExist)
	})
	t.Run("writes no picture where none arrived", func(t *testing.T) {
		reporter, console := reporterIn(t, t.TempDir())
		g := startReporter(t, reporter)
		reporter.Screenshots = &engine.Screenshots{}

		g.Press(input.KeyF8)
		waitFor(t, g, said(console))
		written := strings.TrimPrefix(console.Lines()[0], "bug report written to ")
		_, err := os.Stat(written + ".png")
		assert.ErrorIs(t, err, os.ErrNotExist)
	})
	t.Run("reports a directory it cannot make, or files it cannot write", func(t *testing.T) {
		blocked := filepath.Join(t.TempDir(), "file")
		assert.NoError(t, os.WriteFile(blocked, nil, 0o644))
		readonly := t.TempDir()
		assert.NoError(t, os.Chmod(readonly, 0o500))
		for _, dir := range []string{filepath.Join(blocked, "bugs"), readonly} {
			reporter, console := reporterIn(t, dir)
			g := startReporter(t, reporter)

			g.Press(input.KeyF8)
			waitFor(t, g, said(console))
			assert.True(t, strings.HasPrefix(console.Lines()[0], "the bug report could not be written: "), dir+": ")
		}
	})
	t.Run("is pressed by a key of its own, and writes nothing without a console to say so", func(t *testing.T) {
		dir := t.TempDir()
		reporter, _ := reporterIn(t, dir)
		reporter.Key, reporter.Console, reporter.Replay = input.KeyF9, nil, nil
		g := startReporter(t, reporter)

		g.Press(input.KeyF8)
		g.Step(1)
		entries, _ := os.ReadDir(dir)
		assert.Empty(t, entries)
		g.Press(input.KeyF9)
		waitFor(t, g, func() bool {
			entries, _ = os.ReadDir(dir)

			return len(entries) == 1
		})
	})
	t.Run("writes under bugs of the working directory by default", func(t *testing.T) {
		t.Chdir(t.TempDir())
		reporter, _ := reporterIn(t, "")
		g := startReporter(t, reporter)

		g.Press(input.KeyF8)
		waitFor(t, g, func() bool {
			entries, _ := os.ReadDir("bugs")

			return len(entries) == 2
		})
	})
}

func TestReporter_Draw(t *testing.T) {
	t.Run("draws nothing before a report", func(t *testing.T) {
		reporter, _ := reporterIn(t, t.TempDir())
		g := startReporter(t, reporter)

		g.Step(1)
		assert.Empty(t, g.Commands())
	})
	t.Run("says where it wrote the report along the top of the screen, for a few seconds", func(t *testing.T) {
		reporter, console := reporterIn(t, t.TempDir())
		g := enginetest.Start(t, engine.Config{RecordTo: reporter.Replay}, func(services engine.Services) (engine.Scene, error) {
			reporter.Screenshots = services.Screenshots
			reporter.Font = text.BasicFont(services.Textures)
			services.Watchers.Add(reporter)

			return reporter, nil
		})

		g.Press(input.KeyF8)
		waitFor(t, g, said(console))
		g.Step(1)
		assert.Equal(t, slices.Collect(reporter.Font.Texts(g.Annotations(), g.Commands())), console.Lines())
		assert.True(t, filepath.IsAbs(strings.TrimPrefix(console.Lines()[0], "bug report written to ")))
		g.Step(3*clock.TickRate + 2)
		assert.Empty(t, slices.Collect(reporter.Font.Texts(g.Annotations(), g.Commands())))
	})
}

// said returns the condition that the console has said something.
func said(console *debug.Console) func() bool {
	return func() bool {
		return len(console.Lines()) > 0
	}
}

// reporterIn returns a reporter writing into the directory, and the console it says so on.
func reporterIn(t *testing.T, dir string) (*debug.Reporter, *debug.Console) {
	t.Helper()
	console := &debug.Console{}

	return &debug.Reporter{Dir: dir, Replay: &engine.Replay{}, Console: console}, console
}

// startReporter returns a game of the reporter, recording into its replay, asking for the screen
// through the screenshots of its services and watching its frames.
func startReporter(t *testing.T, reporter *debug.Reporter) *enginetest.Game {
	t.Helper()
	g := enginetest.Start(t, engine.Config{RecordTo: reporter.Replay}, func(services engine.Services) (engine.Scene, error) {
		reporter.Screenshots = services.Screenshots
		services.Watchers.Add(reporter)

		return reporter, nil
	})

	return g
}
