//engine:simulation

package transcendental

import "math"

func tick(x float64) float64 {
	angle := math.Atan2(x, 1) // want "math.Atan2 in simulation"
	angle += math.Sin(x)      // want "math.Sin in simulation"
	angle += math.Pow(x, 2)   // want "math.Pow in simulation"

	return math.Sqrt(x) + math.Floor(angle) + math.FMA(x, x, math.Pi) + math.Abs(math.Inf(1))
}
