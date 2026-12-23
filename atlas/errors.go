package atlas

import "github.com/gravitton/errors"

var (
	// ErrNotAtlas is returned by Parse for data that is no JSON or holds no frame.
	ErrNotAtlas = errors.Sentinel("atlas: not an atlas")
	// ErrInvalidAtlas is returned by Parse for an atlas that breaks the format: a frame or a slice
	// of no area, past the image or past its frame, a name given twice, a tag past the frames, of
	// an unknown direction or of a repeat that is no count or of too many frames, or a frame of a tag of no
	// duration.
	ErrInvalidAtlas = errors.Sentinel("atlas: invalid atlas")
	// ErrUnsupportedAtlas is returned by Parse for a frame it does not read, turned by its packer.
	ErrUnsupportedAtlas = errors.Sentinel("atlas: unsupported atlas")
)
