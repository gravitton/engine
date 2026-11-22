//engine:simulation

package wallclock

import . "time"

func later() Time {
	return Now() // want "time.Now in simulation"
}
