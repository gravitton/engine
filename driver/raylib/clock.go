package raylib

import (
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// clock reads the time raylib measures between display frames.
type clock struct{}

// elapsed returns the time between the last two display frames, none before the first.
func (c clock) elapsed() time.Duration {
	return time.Duration(float64(rl.GetFrameTime()) * float64(time.Second))
}
