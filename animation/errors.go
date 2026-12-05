package anim

import "github.com/gravitton/errors"

var (
	// ErrNoFrame is the panic of Animations.Add given a strip of no frame.
	ErrNoFrame = errors.Sentinel("anim: strip of no frame")
	// ErrFrameTicks is the panic of Animations.Add given a strip with a frame of less than a tick.
	ErrFrameTicks = errors.Sentinel("anim: frame of less than a tick")
	// ErrUnknownAnimation is the panic of an animation the table does not hold.
	ErrUnknownAnimation = errors.Sentinel("anim: animation the table does not hold")
)
