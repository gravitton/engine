package mixer

import (
	"bytes"
	"io"

	"github.com/gravitton/engine/audio"
)

// streamFrames is the number of sample frames a stream decodes ahead and resamples at a time.
const streamFrames = 1024

// stream is an encoded clip a voice plays: the QOA file decoded a frame at a time and resampled as
// Resample resamples a buffer, so a clip sounds the same held whole or encoded. It keeps a window
// of the sample frames decoded, from base, and the resampled frames it gives a voice, both reused
// from one clip to the next.
type stream struct {
	file    bytes.Reader
	reader  *audio.QOAReader
	frames  int
	source  int
	step    float64
	total   int
	index   int
	window  []float32
	base    int
	count   int
	samples []float32
}

// newStream returns a stream of no clip, its buffers allocated.
func newStream() *stream {
	return &stream{window: make([]float32, 2*streamFrames), samples: make([]float32, 2*streamFrames)}
}

// start makes the stream play the QOA file from its start, resampled to the rate, and returns the
// error of a file it does not decode.
func (s *stream) start(data []byte, rate int) error {
	s.file.Reset(data)
	if s.reader == nil {
		reader, err := audio.NewQOAReader(&s.file)
		if err != nil {
			return err
		}
		s.reader = reader
	} else if err := s.reader.Reset(&s.file); err != nil {
		return err
	}

	s.frames, s.source = s.reader.Frames(), s.reader.Channels()
	s.step = float64(s.reader.SampleRate()) / float64(rate)
	s.total = int((int64(s.frames)*int64(rate) + int64(s.reader.SampleRate()) - 1) / int64(s.reader.SampleRate()))
	s.index, s.base, s.count = 0, 0, 0

	return nil
}

// restart plays the file again from its start, and returns the error of a file it does not
// decode.
func (s *stream) restart() error {
	s.file.Seek(0, io.SeekStart)
	if err := s.reader.Reset(&s.file); err != nil {
		return err
	}
	s.index, s.base, s.count = 0, 0, 0

	return nil
}

// next returns at most the number of sample frames resampled next, in stereo, both channels of a
// mono file alike, and moves the stream on by them. A file that stops decoding ends the stream.
func (s *stream) next(frames int) []float32 {
	count := min(frames, streamFrames, s.total-s.index)
	for i := range count {
		at := float64(float64(s.index) * s.step)
		first := min(int(at), s.frames-1)
		second := min(first+1, s.frames-1)
		if !s.decode(first, second) {
			s.index = s.total
			return s.samples[:2*i]
		}

		t := float32(at - float64(first))
		for channel := range 2 {
			source := channel % s.source
			from := s.window[(first-s.base)*s.source+source]
			to := s.window[(second-s.base)*s.source+source]
			s.samples[2*i+channel] = from + float32((to-from)*t)
		}
		s.index++
	}

	return s.samples[:2*count]
}

// decode decodes the file on until the window holds the sample frame second, keeping the frames from
// first on, and reports whether it does.
func (s *stream) decode(first, second int) bool {
	for second >= s.base+s.count {
		end := s.base + s.count
		kept := max(0, end-first)
		copy(s.window, s.window[(s.count-kept)*s.source:s.count*s.source])
		s.base = end - kept

		written, _ := s.reader.Read(s.window[kept*s.source:])
		if written == 0 {
			return false
		}
		s.count = kept + written/s.source
	}

	return true
}

// isDone reports whether the stream gave every sample frame of its file.
func (s *stream) isDone() bool {
	return s.index == s.total
}
