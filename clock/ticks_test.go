package clock_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/clock"
)

func TestTicks(t *testing.T) {
	for _, row := range []struct {
		name     string
		duration time.Duration
		ticks    int
	}{
		{"counts a second as the ticks of a second", time.Second, clock.TickRate},
		{"rounds to the nearest tick", 20 * time.Millisecond, 1},
		{"rounds past half a tick up", 9 * time.Millisecond, 1},
		{"rounds below half a tick down", 8 * time.Millisecond, 0},
		{"counts nothing of no time", 0, 0},
		{"counts a negative duration as negative ticks", -9 * time.Millisecond, -1},
		{"counts a long duration with no overflow", 1000000 * time.Hour, 1000000 * 3600 * clock.TickRate},
	} {
		t.Run(row.name, func(t *testing.T) {
			assert.Equal(t, clock.Ticks(row.duration), row.ticks)
		})
	}
}

func ExampleTicks() {
	fmt.Println(clock.Ticks(1500 * time.Millisecond))
	// Output: 90
}
