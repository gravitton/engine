package engine

import (
	"log/slog"
	"slices"

	"github.com/gravitton/engine/save"
)

// Saves writes the files the ticks ask for, which a tick reaches through its Context: after the
// tick and off the loop, so a tick run again writes nothing more and no frame waits on the disk.
// The writes of a game land in the order they were asked, each through Encoder.WriteFile, and the
// last before the game ends. A write that fails is logged as a warning through slog, since what
// the disk answers never reaches the simulation. A Saves made elsewhere writes nothing.
type Saves struct {
	asked   []write
	written chan struct{}
}

// Write asks for the save to be written to the file of the path after the tick. The encoder is
// the engine's from then on, and nothing more is written to it.
func (s *Saves) Write(path string, save *save.Encoder) {
	s.asked = append(s.asked, write{path: path, save: save})
}

// flush writes what the ticks asked since the last flush on a goroutine of its own, once every
// write asked before has landed, and drops it where the ticks ran unseen.
func (s *Saves) flush(unseen bool) {
	if unseen {
		clear(s.asked)
		s.asked = s.asked[:0]
	}
	if len(s.asked) == 0 {
		return
	}

	writes := slices.Clone(s.asked)
	clear(s.asked)
	s.asked = s.asked[:0]
	before, written := s.written, make(chan struct{})
	s.written = written

	go func() {
		if before != nil {
			<-before
		}
		for _, w := range writes {
			w.land()
		}
		close(written)
	}()
}

// wait returns once every write flushed has landed.
func (s *Saves) wait() {
	if s.written != nil {
		<-s.written
	}
}

// write is a save asked to be written to the file of the path.
type write struct {
	path string
	save *save.Encoder
}

// land writes the save to its file, and logs the error of a write that fails as a warning.
func (w write) land() {
	if err := w.save.WriteFile(w.path); err != nil {
		slog.Warn("engine: save not written", "path", w.path, "err", err)
	}
}
