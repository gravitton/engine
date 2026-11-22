//engine:simulation

package globalrandom

import (
	"math/rand"
	v2 "math/rand/v2"
)

func tick(source *v2.Rand) int {
	roll := rand.Intn(6)               // want "math/rand.Intn in simulation"
	roll += v2.IntN(6)                 // want "math/rand/v2.IntN in simulation"
	own := rand.New(rand.NewSource(1)) // want "math/rand.New in simulation" "math/rand.NewSource in simulation"
	roll += own.Intn(6)

	return roll + source.IntN(6)
}
