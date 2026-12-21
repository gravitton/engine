// Package audio holds the values a game plays sound with: decoded sound in a [Buffer], read from a
// RIFF WAVE file by [DecodeWAV] or from a file of the Quite OK Audio format by [DecodeQOA], or
// read a frame at a time by a [QOAReader], the [Clip] a buffer or a file becomes once the engine
// loads it, the [Playback] of a [Play] of it, the [Voice] it plays in and the [Bus] it plays on,
// the [Volume] a share of the full loudness is heard at, and the [Listener] that places a sound in
// the world.
//
// Volume and Listener may run in a tick; they allocate nothing.
//
// A sample is a float32 in [-1, 1]; the samples of a sample frame, one per channel, are
// interleaved, left before right.
//
// A decoder allocates the samples it returns, and a QOAReader the buffers of a frame, reused by
// every frame after. An error of DecodeWAV is one of [ErrNotWAV], [ErrTruncatedWAV] and
// [ErrUnsupportedWAV], and one of DecodeQOA and a QOAReader one of [ErrNotQOA],
// [ErrTruncatedQOA], [ErrInvalidQOA] and [ErrUnsupportedQOA], wrapped with what was wrong, the
// offset in the file where it was found as a field, and the error of a read that ended early as
// its cause; nothing here panics.
package audio
