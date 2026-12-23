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

func TestSeconds(t *testing.T) {
	for _, row := range []struct {
		name    string
		ticks   int
		alpha   float64
		seconds float64
	}{
		{"is the seconds of the ticks at the last tick", 3 * clock.TickRate, 1, 3},
		{"is the seconds of a tick fewer at the tick before", clock.TickRate + 1, 0, 1},
		{"is between them at alpha", 31, 0.5, 30.5 / clock.TickRate},
		{"is none for no ticks", 0, 0.5, 0},
	} {
		t.Run(row.name, func(t *testing.T) {
			assert.Equal(t, clock.Seconds(row.ticks, row.alpha), row.seconds)
		})
	}
	t.Run("goes on evenly from one tick to the next", func(t *testing.T) {
		assert.Equal(t, clock.Seconds(9, 0), clock.Seconds(8, 1))
	})
}

func ExampleTicks() {
	fmt.Println(clock.Ticks(1500 * time.Millisecond))
	// Output: 90
}
