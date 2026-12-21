package debug_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/debug"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/errors"
)

var _ engine.FrameWatcher = (*debug.Rebuild)(nil)

func TestRebuild_Watch(t *testing.T) {
	t.Run("builds the game again once a source changes, and starts it with the replay of the run", func(t *testing.T) {
		rebuild, console := rebuildOf(t, "package main\n\nfunc main() {}\n")
		rebuild.Package = "."
		var binary string
		var environment []string
		rebuild.Start = func(built string, given []string) error {
			binary, environment = built, given
			return nil
		}
		g := startRebuild(t, rebuild)

		g.Step(90)
		touch(t, filepath.Join(rebuild.Dir, "main.go"), "package main\n\nfunc main() { println() }\n")
		waitFor(t, g, func() bool {
			return binary != ""
		})
		assert.Equal(t, binary, filepath.Join(rebuild.Work, "game"))
		assert.True(t, slices.Contains(environment, debug.ResumeVariable+"="+filepath.Join(rebuild.Work, "run.replay")))
		_, err := os.Stat(filepath.Join(rebuild.Work, "run.replay"))
		assert.NoError(t, err)
		assert.Equal(t, console.Lines(), []string{"rebuilding", "restarting"})
	})
	t.Run("reports a build that fails on its console, and goes on", func(t *testing.T) {
		rebuild, console := rebuildOf(t, "package main\n\nfunc main() {}\n")
		started := false
		rebuild.Start = func(string, []string) error {
			started = true
			return nil
		}
		g := startRebuild(t, rebuild)

		g.Step(90)
		touch(t, filepath.Join(rebuild.Dir, "main.go"), "package main\n\nfunc main() { undefined() }\n")
		waitFor(t, g, func() bool {
			return len(console.Lines()) > 1
		})
		assert.False(t, started)
		assert.True(t, strings.HasPrefix(console.Lines()[1], "the build failed:"))
	})
	t.Run("builds nothing while no source changes, watching the working directory by default", func(t *testing.T) {
		rebuild, console := rebuildOf(t, "package main\n\nfunc main() {}\n")
		t.Chdir(rebuild.Dir)
		rebuild.Dir = ""
		g := startRebuild(t, rebuild)

		g.Step(180)
		assert.Empty(t, console.Lines())
	})
	t.Run("reports a build it cannot start, or a replay it cannot write", func(t *testing.T) {
		for _, c := range []struct {
			name   string
			blocks bool
			line   string
		}{
			{"a start that fails", false, "the build could not be started: refused"},
			{"a replay in the way", true, "the replay could not be written: "},
		} {
			t.Run(c.name, func(t *testing.T) {
				rebuild, console := rebuildOf(t, "package main\n\nfunc main() {}\n")
				if c.blocks {
					assert.NoError(t, os.MkdirAll(filepath.Join(rebuild.Work, "run.replay", "x"), 0o755))
				}
				rebuild.Start = func(string, []string) error {
					return errors.New("refused")
				}
				g := startRebuild(t, rebuild)

				g.Step(90)
				touch(t, filepath.Join(rebuild.Dir, "main.go"), "package main\n\nfunc main() { println() }\n")
				waitFor(t, g, func() bool {
					return len(console.Lines()) > 1 && console.Lines()[len(console.Lines())-1] != "restarting"
				})
				assert.True(t, strings.HasPrefix(console.Lines()[len(console.Lines())-1], c.line))
			})
		}
	})
	t.Run("builds into a directory of its own, and starts nothing without Start", func(t *testing.T) {
		rebuild, console := rebuildOf(t, "package main\n\nfunc main() {}\n")
		rebuild.Work = ""
		g := startRebuild(t, rebuild)

		g.Step(90)
		touch(t, filepath.Join(rebuild.Dir, "main.go"), "package main\n\nfunc main() { println() }\n")
		waitFor(t, g, func() bool {
			_, err := os.Stat(filepath.Join(rebuild.Work, "game"))
			return rebuild.Work != "" && err == nil
		})
		g.Step(60)
		assert.Equal(t, console.Lines(), []string{"rebuilding"})
	})
	t.Run("looks at no source of a hidden directory or of testdata", func(t *testing.T) {
		rebuild, console := rebuildOf(t, "package main\n\nfunc main() {}\n")
		for _, dir := range []string{".git", "testdata"} {
			assert.NoError(t, os.MkdirAll(filepath.Join(rebuild.Dir, dir), 0o755))
			later := time.Now().Add(time.Hour)
			path := filepath.Join(rebuild.Dir, dir, "newest.go")
			assert.NoError(t, os.WriteFile(path, []byte("package newest\n"), 0o644))
			assert.NoError(t, os.Chtimes(path, later, later))
		}
		g := startRebuild(t, rebuild)

		g.Step(90)
		touch(t, filepath.Join(rebuild.Dir, "main.go"), "package main\n\nfunc main() { println() }\n")
		waitFor(t, g, func() bool {
			return len(console.Lines()) > 0
		})
		assert.Equal(t, console.Lines()[0], "rebuilding")
	})
	t.Run("looks past a directory it cannot read", func(t *testing.T) {
		rebuild, console := rebuildOf(t, "package main\n\nfunc main() {}\n")
		locked := filepath.Join(rebuild.Dir, "locked")
		assert.NoError(t, os.MkdirAll(locked, 0o000))
		t.Cleanup(func() {
			_ = os.Chmod(locked, 0o755)
		})
		g := startRebuild(t, rebuild)

		g.Step(90)
		touch(t, filepath.Join(rebuild.Dir, "main.go"), "package main\n\nfunc main() { println() }\n")
		waitFor(t, g, func() bool {
			return len(console.Lines()) > 0
		})
		assert.Equal(t, console.Lines()[0], "rebuilding")
	})
	t.Run("reports a build it has no directory to write to", func(t *testing.T) {
		rebuild, console := rebuildOf(t, "package main\n\nfunc main() {}\n")
		rebuild.Work = ""
		t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
		g := startRebuild(t, rebuild)

		g.Step(90)
		touch(t, filepath.Join(rebuild.Dir, "main.go"), "package main\n\nfunc main() { println() }\n")
		waitFor(t, g, func() bool {
			return len(console.Lines()) > 1
		})
		assert.True(t, strings.HasPrefix(console.Lines()[1], "the build could not be written: "))
	})
}

func TestResume(t *testing.T) {
	t.Run("plays the replay a rebuild left fast forward, then resumes live", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "run.replay")
		assert.NoError(t, (&engine.Replay{}).WriteFile(path))
		t.Setenv(debug.ResumeVariable, path)
		var config engine.Config

		assert.NoError(t, debug.Resume(&config))
		assert.NotNil(t, config.PlayFrom)
		assert.True(t, config.FastForward)
		assert.True(t, config.Resume)
	})
	t.Run("leaves the config as it is where no rebuild started the game", func(t *testing.T) {
		t.Setenv(debug.ResumeVariable, "")
		var config engine.Config

		assert.NoError(t, debug.Resume(&config))
		assert.Equal(t, config, engine.Config{})
	})
	t.Run("fails for a replay it cannot read", func(t *testing.T) {
		t.Setenv(debug.ResumeVariable, filepath.Join(t.TempDir(), "missing.replay"))
		var config engine.Config

		assert.ErrorIs(t, debug.Resume(&config), os.ErrNotExist)
		assert.Nil(t, config.PlayFrom)
	})
}

// rebuildOf returns a rebuild of a module of one main file of the source in a directory of its own,
// writing into a work directory of its own, and the console it reports on.
func rebuildOf(t *testing.T, source string) (*debug.Rebuild, *debug.Console) {
	t.Helper()
	dir := t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module rebuilt\n\ngo 1.27\n"), 0o644))
	touch(t, filepath.Join(dir, "main.go"), source)
	console := &debug.Console{}

	return &debug.Rebuild{Dir: dir, Work: t.TempDir(), Replay: &engine.Replay{}, Console: console}, console
}

// startRebuild returns a game that rebuilds by the rebuild, recording its run into its replay.
func startRebuild(t *testing.T, rebuild *debug.Rebuild) *enginetest.Game {
	t.Helper()
	g := enginetest.Start(t, engine.Config{RecordTo: rebuild.Replay}, func(services engine.Services) (engine.Scene, error) {
		services.Watchers.Add(rebuild)

		return &counting{loop: &debug.Loop{}}, nil
	})

	return g
}

// touch writes the source to the file, a second later than any file before it.
func touch(t *testing.T, path string, source string) {
	t.Helper()
	assert.NoError(t, os.WriteFile(path, []byte(source), 0o644))
	later := time.Now().Add(time.Duration(len(source)) * time.Second)
	assert.NoError(t, os.Chtimes(path, later, later))
}

// waitFor steps the game until the condition holds, failing the test after a minute.
func waitFor(t *testing.T, g *enginetest.Game, condition func() bool) {
	t.Helper()
	for deadline := time.Now().Add(time.Minute); !condition(); {
		if time.Now().After(deadline) {
			t.Fatal("the condition never held: ")
		}
		g.Step(60)
		time.Sleep(10 * time.Millisecond)
	}
}
