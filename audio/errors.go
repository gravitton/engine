package audio

import "errors"

var (
	// ErrNotWAV is returned by DecodeWAV for a file that does not open as a RIFF WAVE file.
	ErrNotWAV = errors.New("audio: not a wav file")
	// ErrTruncatedWAV is returned by DecodeWAV for a file that ends before its sound does.
	ErrTruncatedWAV = errors.New("audio: truncated wav file")
	// ErrUnsupportedWAV is returned by DecodeWAV for a sound it does not decode, of no format, of
	// another number of channels or of another encoding.
	ErrUnsupportedWAV = errors.New("audio: unsupported wav file")
	// ErrNotQOA is returned by DecodeQOA for a file that does not open as a QOA file.
	ErrNotQOA = errors.New("audio: not a qoa file")
	// ErrTruncatedQOA is returned by DecodeQOA for a file that ends before its sound does.
	ErrTruncatedQOA = errors.New("audio: truncated qoa file")
	// ErrInvalidQOA is returned by DecodeQOA for a frame that breaks the format: of no channel,
	// sample or sample rate, of other channels or sample rate than the first, or too small for
	// what it holds.
	ErrInvalidQOA = errors.New("audio: invalid qoa file")
	// ErrUnsupportedQOA is returned by DecodeQOA for a sound it does not decode, streamed with no
	// count of its samples or of more than two channels.
	ErrUnsupportedQOA = errors.New("audio: unsupported qoa file")
)
