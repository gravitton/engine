package animation

import "github.com/gravitton/errors"

var (
	// ErrNoFrame is the panic of Animations.Add given a strip of no frame.
	ErrNoFrame = errors.Sentinel("animation: strip of no frame")
	// ErrShortFrame is the panic of Animations.Add given a strip with a frame of less than a tick.
	ErrShortFrame = errors.Sentinel("animation: frame of less than a tick")
	// ErrUnknownAnimation is the panic of an animation the table does not hold.
	ErrUnknownAnimation = errors.Sentinel("animation: animation the table does not hold")
)
