//engine:simulation

package clock

import "time"

// TickRate is the number of ticks of the simulation per second.
const TickRate = 60

// Ticks returns the duration in ticks, rounded to the nearest, a half away from zero.
func Ticks(duration time.Duration) int {
	seconds, rest := duration/time.Second, duration%time.Second
	half := time.Second / 2
	if rest < 0 {
		half = -half
	}

	return int(seconds)*TickRate + int((rest*TickRate+half)/time.Second)
}

// Seconds returns the seconds the ticks counted last at alpha between the tick before and the last
// one, and none for no ticks.
func Seconds(ticks int, alpha float64) float64 {
	if ticks <= 0 {
		return 0
	}

	return (float64(ticks-1) + alpha) / TickRate
}
