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
// of its directory and those below, but for hidden directories and testdata; when one changed since
// it first watched, which looks on the loop once, or since it last built, it builds the package,
// says so on its console, and once the build succeeds writes the replay of the run so far and, once
// it has landed, calls Start with the new build and its environment, which names the replay in
// ResumeVariable; the new build goes on from it through Resume. It looks, builds and writes on
// goroutines of its own, so no frame waits on the tree or the disk. A build that fails is reported
// on the console, and the game goes on. It acts outside the ticks alone, so no replay depends on
// it.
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
	watched bool
	newest  time.Time
	walks   task[time.Time]
	builds  task[built]
	writes  task[error]
	binary  string
	replay  string
}

// Watch looks at the sources once a second by the time of the frames, building the game again where
// one changed since it last looked, writes the replay of a build that succeeded and starts the
// build once the replay has landed.
func (r *Rebuild) Watch(_ engine.Drawing, _ []audio.Play, statistics engine.FrameStatistics) {
	if !r.watched {
		r.watched, r.newest = true, r.newestSource()
	}
	r.finish()
	r.land()
	r.look()

	r.since += statistics.Elapsed
	if r.since < pollInterval {
		return
	}
	r.since = 0
	r.walks.run(r.newestSource)
}

// finish takes the build that finished, if any: it reports one that failed, and writes the replay
// of one that succeeded.
func (r *Rebuild) finish() {
	done, ok := r.builds.take()
	if !ok {
		return
	}

	if done.err != nil {
		r.say("the build failed:\n" + strings.TrimSpace(done.output))
		return
	}
	r.write(done.binary)
}

// write writes the replay of the run so far beside the build, encoded now and written off the loop,
// to start the build once it has landed; with no Start or no replay it does nothing.
func (r *Rebuild) write(binary string) {
	if r.Start == nil || r.Replay == nil {
		return
	}

	data, _ := r.Replay.MarshalBinary()
	r.binary, r.replay = binary, filepath.Join(r.Work, "run.replay")
	replay := r.replay
	r.writes.run(func() error {
		return os.WriteFile(replay, data, 0o644)
	})
}

// land takes the replay written, if it has landed, and starts the build with the replay named in
// its environment, or reports why it could not be written.
func (r *Rebuild) land() {
	err, ok := r.writes.take()
	if !ok {
		return
	}

	if err != nil {
		r.say("the replay could not be written: " + err.Error())
		return
	}
	r.say("restarting")
	if err := r.Start(r.binary, append(os.Environ(), ResumeVariable+"="+r.replay)); err != nil {
		r.say("the build could not be started: " + err.Error())
	}
}

// look takes when the newest source changed, once a walk has found it, and builds the game again
// where it changed since the rebuild first watched or last built, unless a build or its replay is
// under way, which a later walk waits for.
func (r *Rebuild) look() {
	newest, ok := r.walks.take()
	if !ok || !newest.After(r.newest) || r.builds.isRunning() || r.writes.isRunning() {
		return
	}

	r.newest = newest
	r.build()
}

// build builds the package into a file of its own on a goroutine of its own.
func (r *Rebuild) build() {
	r.say("rebuilding")

	if r.Work == "" {
		work, err := os.MkdirTemp("", "engine-rebuild")
		if err != nil {
			r.say("the build could not be written: " + err.Error())
			return
		}
		r.Work = work
	}

	binary := filepath.Join(r.Work, "game")
	command := exec.Command("go", "build", "-o", binary, r.target())
	command.Dir = r.dir()
	r.builds.run(func() built {
		output, err := command.CombinedOutput()

		return built{binary: binary, output: string(output), err: err}
	})
}

// newestSource returns when the newest Go file of the directory and those below was changed,
// skipping hidden directories and testdata.
func (r *Rebuild) newestSource() time.Time {
	var newest time.Time
	root := r.dir()
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() && path != root && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "testdata") {
			return fs.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		if info, err := entry.Info(); err == nil && info.ModTime().After(newest) {
			newest = info.ModTime()
		}

		return nil
	})

	return newest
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
