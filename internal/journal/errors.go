package journal

import "github.com/gravitton/errors"

// ErrNotJournal is returned by Journal.UnmarshalBinary for a save Journal.Encoder did not write,
// with what was wrong as a field.
var ErrNotJournal = errors.Sentinel("engine: not a journal")
