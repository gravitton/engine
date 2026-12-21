package text

import "github.com/gravitton/errors"

// ErrInvalidTypeface is returned by TypefaceFromBytes and LoadTypeface for data that is no
// TrueType or OpenType font.
var ErrInvalidTypeface = errors.Sentinel("text: invalid typeface")
