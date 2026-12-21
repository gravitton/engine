package save

import "github.com/gravitton/errors"

// ErrNotSave is returned by NewDecoder and Decoder.Err for bytes an Encoder did not write: no
// header, another format, another checksum, sections longer than the save, fields or sections cut
// short, fields of a value their kind does not take, or left over.
var ErrNotSave = errors.Sentinel("save: not a save")
