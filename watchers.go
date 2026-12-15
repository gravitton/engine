package engine

import (
	"time"

	"github.com/gravitton/engine/audio"
)

// FrameWatcher is called once every display frame, after its ticks and its draw and before it is
// presented, with what the frame drew and played and how it ran.
type FrameWatcher interface {
	// Watch reads the drawing, the clips the ticks of the frame played, in the order asked, and the
	// statistics of the frame, the drawing and the plays borrowed for the duration of the call.
	Watch(drawing Drawing, plays []audio.Play, statistics FrameStatistics)
}

// Watchers are the frame watchers of a game: a service of the engine, so tests, the debug tools
// and the game watch the frames side by side.
type Watchers struct {
	watchers []FrameWatcher
	ticking  *bool
}

// Add adds the watcher, called after those added before it, from the next frame on. It panics with
// ErrInTick asked from a tick, since a tick run again would add it again.
func (w *Watchers) Add(watcher FrameWatcher) {
	if w.ticking != nil && *w.ticking {
		panic(ErrInTick)
	}

	w.watchers = append(w.watchers, watcher)
}

// watch calls every watcher with the frame, in the order added.
func (w *Watchers) watch(drawing Drawing, plays []audio.Play, statistics FrameStatistics) {
	for _, watcher := range w.watchers {
		watcher.Watch(drawing, plays, statistics)
	}
}

// FrameStatistics is how one display frame ran, as the driver measured it; it reaches the watchers
// alone, never a tick, since the time a frame takes is the wall clock's.
type FrameStatistics struct {
	// Elapsed is the time since the frame before.
	Elapsed time.Duration
	// Ticks is how many ticks the frame ran.
	Ticks int
	// Dropped is the time the frame dropped past the ticks a frame may run.
	Dropped time.Duration
	// Draws is how many runs of triangles the frame sent to the driver.
	Draws int
	// Vertices is how many vertices those draws span.
	Vertices int
}
