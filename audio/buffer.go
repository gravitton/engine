package audio

import (
	"fmt"
	"io"
)

// Buffer is decoded sound in memory: samples, sample frame by sample frame.
type Buffer struct {
	// SampleRate is the number of sample frames per second.
	SampleRate int
	// Channels is the number of samples in a sample frame: one, or two, left before right.
	Channels int
	// Samples are the samples, interleaved.
	Samples []float32
}

// DecodeWAV returns the buffer of a RIFF WAVE file of one or two channels of integer samples of 8,
// 16, 24 or 32 bits or of float samples of 32, and the error of a file it does not decode. A
// trailing part of a sample frame is dropped, and float samples are taken as they are, even
// beyond [-1, 1].
func DecodeWAV(r io.Reader) (Buffer, error) {
	w := &wavReader{source: source{reader: r}}
	if err := w.header(); err != nil {
		return Buffer{}, err
	}

	var f wavFormat
	for {
		id, size, err := w.chunk()
		if err != nil {
			return Buffer{}, err
		}

		switch id {
		case "fmt ":
			if f, err = w.format(size); err != nil {
				return Buffer{}, err
			}
		case "data":
			if f.channels == 0 {
				return Buffer{}, w.fail(ErrUnsupportedWAV, "data before its format")
			}

			return w.data(f, size)
		default:
			if err := w.skipChunk(size); err != nil {
				return Buffer{}, err
			}
		}
	}
}

// DecodeQOA returns the buffer of a QOA file of one or two channels, and the error of a file it
// does not decode. A file must state how many samples it holds, as one written whole does: one
// streamed with no count is not decoded.
func DecodeQOA(r io.Reader) (Buffer, error) {
	q := &qoaReader{source: source{reader: r}}
	samples, err := q.header()
	if err != nil {
		return Buffer{}, err
	}

	var buffer Buffer
	for decoded := 0; decoded < samples; {
		frame, err := q.frame(&buffer)
		if err != nil {
			return Buffer{}, err
		}
		decoded += frame
	}
	buffer.Samples = buffer.Samples[:samples*buffer.Channels]

	return buffer, nil
}

// Frames returns the number of sample frames, zero for a buffer of no channels.
func (b Buffer) Frames() int {
	if b.Channels == 0 {
		return 0
	}

	return len(b.Samples) / b.Channels
}

// source is the file a decoder reads, counting every byte it reads for the offset of an error.
type source struct {
	reader io.Reader
	offset int64
}

// read fills the bytes from the file.
func (s *source) read(bytes []byte) error {
	n, err := io.ReadFull(s.reader, bytes)
	s.offset += int64(n)

	return err
}

// readSized returns the next bytes of the size, grown as they arrive rather than allocated at the
// size a file claims, and io.ErrUnexpectedEOF when the file ends before them.
func (s *source) readSized(size int64) ([]byte, error) {
	bytes, err := io.ReadAll(io.LimitReader(s.reader, size))
	s.offset += int64(len(bytes))
	if err == nil && int64(len(bytes)) < size {
		err = io.ErrUnexpectedEOF
	}

	return bytes, err
}

// skip reads past the next bytes of the size.
func (s *source) skip(size int64) error {
	skipped, err := io.CopyN(io.Discard, s.reader, size)
	s.offset += skipped

	return err
}

// fail returns the sentinel wrapped with what was wrong, formatted with the arguments, and the
// offset read so far.
func (s *source) fail(sentinel error, what string, arguments ...any) error {
	return fmt.Errorf("%w: %s at offset %d", sentinel, fmt.Sprintf(what, arguments...), s.offset)
}

// failWith returns the sentinel wrapped as fail wraps it, and the error that caused it.
func (s *source) failWith(sentinel, cause error, what string) error {
	return fmt.Errorf("%w: %s at offset %d: %w", sentinel, what, s.offset, cause)
}
