package audio

import "github.com/gravitton/errors"

var (
	// ErrNotWAV is returned by DecodeWAV for a file that does not open as a RIFF WAVE file.
	ErrNotWAV = errors.Sentinel("audio: not a wav file")
	// ErrTruncatedWAV is returned by DecodeWAV for a file that ends before its sound does.
	ErrTruncatedWAV = errors.Sentinel("audio: truncated wav file")
	// ErrUnsupportedWAV is returned by DecodeWAV for a sound it does not decode, of no format, of
	// another number of channels, of a sample rate below 1000 or of another encoding.
	ErrUnsupportedWAV = errors.Sentinel("audio: unsupported wav file")
	// ErrNotQOA is returned by DecodeQOA for a file that does not open as a QOA file.
	ErrNotQOA = errors.Sentinel("audio: not a qoa file")
	// ErrTruncatedQOA is returned by DecodeQOA for a file that ends before its sound does.
	ErrTruncatedQOA = errors.Sentinel("audio: truncated qoa file")
	// ErrInvalidQOA is returned by DecodeQOA for a frame that breaks the format: of no channel,
	// sample or sample rate, of other channels or sample rate than the first, or too small for
	// what it holds.
	ErrInvalidQOA = errors.Sentinel("audio: invalid qoa file")
	// ErrUnsupportedQOA is returned by DecodeQOA for a sound it does not decode, streamed with no
	// count of its samples, of more than two channels or of a sample rate below 1000.
	ErrUnsupportedQOA = errors.Sentinel("audio: unsupported qoa file")
)
