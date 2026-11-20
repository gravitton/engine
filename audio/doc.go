// Package audio holds the values a game plays sound with: decoded sound in a [Buffer], read from a
// RIFF WAVE file by [DecodeWAV] or from a file of the Quite OK Audio format by [DecodeQOA], the
// [Clip] a buffer becomes once the engine loads it, the [Playback] of a [Play] of it and the [Voice]
// it plays in.
//
// A sample is a float32 in [-1, 1]; the samples of a sample frame, one per channel, are
// interleaved, left before right.
//
// A decoder allocates the samples it returns. An error of DecodeWAV is one of [ErrNotWAV],
// [ErrTruncatedWAV] and [ErrUnsupportedWAV], and one of DecodeQOA one of [ErrNotQOA],
// [ErrTruncatedQOA], [ErrInvalidQOA] and [ErrUnsupportedQOA], wrapped with what was wrong and the
// offset in the file where it was found; nothing here panics.
package audio
