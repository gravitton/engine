package engine

import "github.com/gravitton/engine/driver"

// Screenshots asks the driver for the pixels of the screen and keeps the last it gave: a service of
// the engine, for a game or a tool to save or to show what was drawn. It is read outside the ticks,
// since a tick that read the pixels would play back differently on another driver. A driver
// without Features.Capture gives none.
type Screenshots struct {
	asked bool
	last  driver.Screenshot
}

// Capture asks for the pixels of the screen once the scenes have drawn this frame, which Last
// returns from the next frame on.
func (s *Screenshots) Capture() {
	s.asked = true
}

// Last returns the pixels of the screen last captured, and false where none was. The pixels are
// the service's own, written again by the next capture.
func (s *Screenshots) Last() (driver.Screenshot, bool) {
	return s.last, len(s.last.Pixels) > 0
}

// receive keeps a copy of the screenshot the driver gave, where it gave one, in the room of the
// last.
func (s *Screenshots) receive(screenshot driver.Screenshot) {
	if len(screenshot.Pixels) == 0 {
		return
	}

	s.last.Size = screenshot.Size
	s.last.Pixels = append(s.last.Pixels[:0], screenshot.Pixels...)
}

// request asks the frame for the pixels of the screen where a capture was asked, once.
func (s *Screenshots) request(frame *driver.Frame) {
	frame.Capture = s.asked
	s.asked = false
}
