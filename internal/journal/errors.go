package journal

import "github.com/gravitton/errors"

// ErrNotJournal is returned by Journal.UnmarshalBinary for bytes Journal.AppendBinary did not
// append, with what was wrong as a field.
var ErrNotJournal = errors.Sentinel("engine: not a journal")
