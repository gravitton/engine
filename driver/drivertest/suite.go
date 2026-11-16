package drivertest

import "github.com/gravitton/engine/driver"

// side is the length of the square at the top-left of the screen the cases draw in, in pixels.
const side = 64

// suite is the handler that runs the cases one after another, each its frames and the frame after,
// whose input brings back the capture of its last.
type suite struct {
	cases   []testCase
	results []result
	step    int
	next    driver.TextureID
}

// Frame checks the capture of the case whose frames are done, and runs the next frame of the next
// case, asking for a capture on its last, until every case is checked.
func (s *suite) Frame(input *driver.Input, frame *driver.Frame) error {
	frame.Reset()

	index := len(s.results)
	if s.step == len(s.cases[index].frames) {
		s.results = append(s.results, result{name: s.cases[index].name, failures: s.cases[index].failuresOf(input)})
		s.step = 0
		index++
	}
	if index == len(s.cases) {
		return driver.ErrQuit
	}

	frames := s.cases[index].frames
	frames[s.step](&canvas{frame: frame, screen: input.Screen, next: &s.next})
	s.step++
	frame.Capture = s.step == len(frames)

	return nil
}
