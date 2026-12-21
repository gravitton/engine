// Package save writes and reads save files: a game's state kept for years, across builds that
// change its layout. An [Encoder] writes the fields a game keeps, one by one, under the version of
// the save, and a [Decoder] reads them back in the same order, the version telling the game how
// the save it reads was written, so it migrates from every version it ever wrote and refuses one it
// does not know.
//
// A save is a header, the format of its encoding, which a later release reads its fields by, its
// checksum and its version, and the fields: an integer in as few bytes as it needs, or in eight for
// one that fills them, a floating-point number in eight, a string as its length and its bytes. The
// bytes are the same on every architecture. [NewDecoder] and [ReadFile] refuse bytes that are not a
// whole save with [ErrNotSave].
//
// A field read past the end of the save, or wrong for its kind, fails the decoder: that read and
// every read after it return zero, and [Decoder.Err] reports the first failure, so a game reads
// every field and checks once.
package save
