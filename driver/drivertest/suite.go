package drivertest

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
)

const (
	// side is the length of the square at the top-left of the screen the cases draw in, in pixels.
	side = 64
	// window is the length of the side of the square window the suite opens, in points.
	window = 2 * side
	// listening is how long the suite runs empty frames after the cases for a driver with audio
	// that has not mixed the handler yet, since a device may take a while to start pulling.
	listening = 5 * time.Second
)

// suite is the handler that runs the cases one after another, each its frames and the frame after,
// whose input brings back the screenshot of its last, and then listens for the first mix of a
// driver with audio.
type suite struct {
	cases    []testCase
	results  []result
	step     int
	audible  bool
	listened time.Duration
	quit     bool
	late     int
	next     draw.TextureID
	targets  []draw.Texture
	mixes    atomic.Int64
	uneven   atomic.Int64
}

// Frame checks the screenshot of the case whose frames are done, and runs the next frame of the
// next case, asking for a screenshot on its last, until every case is checked, and then listens. A
// frame run after it quit is counted late and quits again.
func (s *suite) Frame(input *driver.Input, frame *driver.Frame) error {
	frame.Reset()
	if s.quit {
		s.late++

		return driver.ErrQuit
	}

	index := len(s.results)
	if index < len(s.cases) && s.step == len(s.cases[index].frames) {
		s.results = append(s.results, result{name: s.cases[index].name, failures: s.cases[index].failures(input)})
		s.step = 0
		index++
	}
	if index == len(s.cases) {
		return s.listen(input)
	}

	frames := s.cases[index].frames
	frames[s.step](&canvas{frame: frame, screen: input.Screen, next: &s.next, targets: &s.targets})
	s.step++
	frame.Capture = s.step == len(frames)

	return nil
}

// listen runs an empty frame while a driver with audio has not mixed the handler, for as long as
// listening, and quits otherwise.
func (s *suite) listen(input *driver.Input) error {
	s.listened += input.Elapsed
	if s.audible && s.mixes.Load() == 0 && s.listened < listening {
		return nil
	}

	s.quit = true

	return driver.ErrQuit
}

// Mix fills the samples with silence, counting the mixes and those given an odd number of samples
// or none.
func (s *suite) Mix(samples []float32) {
	s.mixes.Add(1)
	if len(samples) == 0 || len(samples)%2 == 1 {
		s.uneven.Add(1)
	}
	clear(samples)
}

// audio returns the result of the audio of a driver that has it: mixed while the cases ran or while
// the suite listened after them, every mix given whole sample frames.
func (s *suite) audio() result {
	var failures []string
	if s.mixes.Load() == 0 {
		failures = append(failures, fmt.Sprintf("the handler was never mixed while the cases ran or in the %v after them", listening))
	}
	if uneven := s.uneven.Load(); uneven > 0 {
		failures = append(failures, fmt.Sprintf("%d of %d mixes were given an odd number of samples or none", uneven, s.mixes.Load()))
	}

	return result{name: "a driver with audio mixes the handler it runs", failures: failures}
}
