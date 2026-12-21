// Package unmarked breaks every rule outside simulation code, where no pass reports it.
package unmarked

import (
	"maps"
	"math"
	"math/rand"
	"os"
	"slices"
	"time"
)

// Draw presents the positions.
func Draw(positions map[string]float64, alpha float64) float64 {
	sum := 0.0
	for _, position := range positions {
		sum += position*alpha + math.Sin(position)
	}
	for position := range maps.Values(positions) {
		held := position * alpha
		sum += held
	}
	sum += -(sum * alpha) + float64(len(slices.Collect(maps.Keys(positions))))
	_ = time.Now()
	_ = os.Getenv("HOME")
	_ = rand.Intn(6)
	go func() {}()

	return sum
}
