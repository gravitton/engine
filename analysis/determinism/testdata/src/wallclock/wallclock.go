//engine:simulation

package wallclock

import "time"

func tick(at time.Time) time.Duration {
	started := time.Now()      // want "time.Now in simulation"
	_ = time.Since(started)    // want "time.Since in simulation"
	_ = time.Until(started)    // want "time.Until in simulation"
	time.Sleep(1)              // want "time.Sleep in simulation"
	_ = time.After(1)          // want "time.After in simulation"
	_ = time.AfterFunc(1, nil) // want "time.AfterFunc in simulation"
	_ = time.Tick(1)           // want "time.Tick in simulation"
	_ = time.NewTimer(1)       // want "time.NewTimer in simulation"
	_ = time.NewTicker(1)      // want "time.NewTicker in simulation"
	now := time.Now            // want "time.Now in simulation"
	_ = now

	_ = time.Unix(0, 0)
	_ = at.Add(time.Second)

	return 3 * time.Second
}
