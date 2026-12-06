// Package watch notices the files that changed while a game runs, by the modification times their
// file system reports.
package watch

import (
	"io/fs"
	"slices"
	"time"
)

// Watch looks at the modification times of the files it watches once an interval of elapsed time
// has passed, and reports those that changed since it last looked. A file it cannot stat has the
// zero time, so a file removed changes, and changes again when it returns; a file system that
// reports no time, as embed.FS, never changes. It is made by Every; the zero value watches nothing.
type Watch struct {
	files    fs.FS
	interval time.Duration
	elapsed  time.Duration
	paths    []string
	times    []time.Time
	changed  []string
}

// Every returns a watch of the files that looks at them once each interval, which may be nil for no
// files.
func Every(interval time.Duration, files fs.FS) Watch {
	return Watch{files: files, interval: interval}
}

// Add watches the file at the path from its modification time now, and leaves a path it watches
// already alone.
func (w *Watch) Add(path string) {
	if slices.Contains(w.paths, path) {
		return
	}

	w.paths = append(w.paths, path)
	w.times = append(w.times, w.modified(path))
}

// Advance adds the elapsed time and, once it reaches the interval, looks at the files and returns
// those whose modification time changed since it last looked, in the order added; otherwise it
// returns none. The slice is reused by the next call.
func (w *Watch) Advance(elapsed time.Duration) []string {
	w.elapsed += max(elapsed, 0)
	if w.elapsed < w.interval {
		return nil
	}
	w.elapsed = 0

	w.changed = w.changed[:0]
	for i, path := range w.paths {
		modified := w.modified(path)
		if modified.Equal(w.times[i]) {
			continue
		}
		w.times[i] = modified
		w.changed = append(w.changed, path)
	}

	return w.changed
}

// modified returns the modification time of the file at the path, and the zero time for one it
// cannot stat.
func (w *Watch) modified(path string) time.Time {
	if w.files == nil {
		return time.Time{}
	}

	info, err := fs.Stat(w.files, path)
	if err != nil {
		return time.Time{}
	}

	return info.ModTime()
}
