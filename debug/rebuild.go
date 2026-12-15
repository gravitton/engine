package debug

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
)

// ResumeVariable is the environment variable a rebuild hands the new build the file of its replay
// in, which Resume reads.
const ResumeVariable = "ENGINE_RESUME"

// pollInterval is how often a rebuild looks at the sources, by the time of the frames.
const pollInterval = time.Second

// Rebuild builds the game again whenever a source of it changes and starts the new build where the
// game stands, in place of code reloaded while it runs: a FrameWatcher a game adds to the watchers
// of its services while it is being made, recording its run. Once a second it looks at the Go files
// of its directory and those below; when one changed it builds the package on a goroutine of its
// own, so no frame waits, says so on its console, and once the build succeeds writes the replay of
// the run so far and calls Start with the new build and its environment, which names the replay in
// ResumeVariable; the new build goes on from it through Resume. A build that fails is reported on
// the console, and the game goes on. It acts outside the ticks alone, so no replay depends on it.
type Rebuild struct {
	// Dir is the directory of the sources watched and built; empty is the working directory.
	Dir string
	// Package is the package go build builds within Dir; empty is the directory itself.
	Package string
	// Work is the directory the build and the replay are written to, game and run.replay; empty is
	// a directory of its own in the temporary one of the system, made at the first build.
	Work string
	// Replay is the run of the game so far, its Config.RecordTo.
	Replay *engine.Replay
	// Console says the game rebuilds and what a build that failed answered; nil says nothing.
	Console *Console
	// Start starts the build at the path in place of the game, with the environment given, and
	// returns why it could not; the game's main replaces its process, or starts the build and
	// ends. Nil builds and starts nothing.
	Start func(binary string, environment []string) error

	since   time.Duration
	newest  time.Time
	builds  chan built
	pending bool
}

// Watch looks at the sources once a second by the time of the frames, building the game again where
// one changed since it last looked, and starts a build that succeeded.
func (r *Rebuild) Watch(_ engine.Drawing, _ []audio.Play, statistics engine.FrameStatistics) {
	r.finish()

	r.since += statistics.Elapsed
	if r.since < pollInterval {
		return
	}
	r.since = 0

	newest := r.newestSource()
	if newest.After(r.newest) && !r.newest.IsZero() && !r.pending {
		r.build()
	}
	r.newest = newest
}

// newestSource returns when the newest Go file of the directory and those below was changed.
func (r *Rebuild) newestSource() time.Time {
	var newest time.Time
	_ = filepath.WalkDir(r.dir(), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		if info, err := entry.Info(); err == nil && info.ModTime().After(newest) {
			newest = info.ModTime()
		}

		return nil
	})

	return newest
}

// build builds the package into a file of its own on a goroutine of its own.
func (r *Rebuild) build() {
	r.pending = true
	if r.builds == nil {
		r.builds = make(chan built, 1)
	}
	r.say("rebuilding")

	if r.Work == "" {
		work, err := os.MkdirTemp("", "engine-rebuild")
		if err != nil {
			r.pending = false
			r.say("the build could not be written: " + err.Error())
			return
		}
		r.Work = work
	}

	binary := filepath.Join(r.Work, "game")
	command := exec.Command("go", "build", "-o", binary, r.target())
	command.Dir = r.dir()
	go func() {
		output, err := command.CombinedOutput()
		r.builds <- built{binary: binary, output: string(output), err: err}
	}()
}

// finish takes the build that finished, if any: it reports one that failed, and writes the replay
// and starts one that succeeded.
func (r *Rebuild) finish() {
	if !r.pending {
		return
	}

	select {
	case done := <-r.builds:
		r.pending = false
		if done.err != nil {
			r.say("the build failed:\n" + strings.TrimSpace(done.output))
			return
		}
		r.start(done.binary)
	default:
	}
}

// start writes the replay of the run beside the build and starts it with the replay named in its
// environment.
func (r *Rebuild) start(binary string) {
	if r.Start == nil || r.Replay == nil {
		return
	}

	replay := filepath.Join(r.Work, "run.replay")
	if err := r.Replay.WriteFile(replay); err != nil {
		r.say("the replay could not be written: " + err.Error())
		return
	}

	r.say("restarting")
	if err := r.Start(binary, append(os.Environ(), ResumeVariable+"="+replay)); err != nil {
		r.say("the build could not be started: " + err.Error())
	}
}

// say prints the line on the console, where there is one.
func (r *Rebuild) say(line string) {
	if r.Console != nil {
		r.Console.print(line)
	}
}

// dir returns the directory of the sources.
func (r *Rebuild) dir() string {
	if r.Dir == "" {
		return "."
	}

	return r.Dir
}

// target returns the package go build builds.
func (r *Rebuild) target() string {
	if r.Package == "" {
		return "."
	}

	return r.Package
}

// Resume sets the config to go on from the replay a rebuild left, where ResumeVariable names one:
// its ticks played fast forward and unseen, then the input of the driver, and recorded again where
// the config records, for the next rebuild. It leaves the config as it is where no rebuild started
// the game, and returns the error of reading the replay.
func Resume(config *engine.Config) error {
	path := os.Getenv(ResumeVariable)
	if path == "" {
		return nil
	}

	replay := &engine.Replay{}
	if err := replay.ReadFile(path); err != nil {
		return err
	}
	config.PlayFrom, config.FastForward, config.Resume = replay, true, true

	return nil
}

// built is a build that finished: the file it built, what go build answered, and why it failed.
type built struct {
	binary string
	output string
	err    error
}
