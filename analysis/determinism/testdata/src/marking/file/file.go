//go:build !never

//engine:simulation

package file

import "time"

var started = time.Now() // want "time.Now in simulation"

func tick() time.Duration {
	return time.Since(started) // want "time.Since in simulation"
}
