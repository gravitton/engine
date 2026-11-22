// Package function marks one method of a type as simulation and leaves its other one alone.
package function

import "time"

type scene struct {
	ticks int
}

// Tick advances the scene.
//
//engine:simulation
func (s *scene) Tick() {
	_ = time.Now() // want "time.Now in simulation"
	later := func() time.Time {
		return time.Now() // want "time.Now in simulation"
	}
	_ = later
	s.ticks++
}

// Draw presents the scene.
func (s *scene) Draw() time.Time {
	return time.Now()
}

func draw() time.Time {
	return time.Now()
}
