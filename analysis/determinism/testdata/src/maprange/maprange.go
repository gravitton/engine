//engine:simulation

package maprange

import (
	"maps"
	"slices"
	"strings"
)

type table map[string]int

func tick(counts table, order []string, walk func(func(string) bool)) int {
	sum := 0
	for _, count := range counts { // want "range over a map in simulation"
		sum += count
	}
	for key := range maps.Keys(counts) { // want "range over maps.Keys in simulation"
		sum += len(key)
	}
	for _, count := range maps.All(counts) { // want "range over maps.All in simulation"
		sum += count
	}
	for count := range maps.Values(counts) { // want "range over maps.Values in simulation"
		sum += count
	}
	for _, key := range slices.Sorted(maps.Keys(counts)) {
		sum += counts[key]
	}
	for _, key := range order {
		sum += counts[key]
	}
	for key := range slices.Values(order) {
		sum += len(key)
	}
	for key := range walk {
		sum += len(key)
	}
	keys := slices.Collect(maps.Keys(counts))                            // want "maps.Keys taken unsorted in simulation"
	values := append([]int(nil), slices.Collect(maps.Values(counts))...) // want "maps.Values taken unsorted in simulation"
	pairs := maps.All(counts)                                            // want "maps.All taken unsorted in simulation"
	sorted := slices.SortedFunc(maps.Keys(counts), strings.Compare)
	copied := maps.Clone(counts)
	later := maps.Keys(counts) // want "maps.Keys taken unsorted in simulation"
	sum += len(slices.Sorted(later))
	sum += len(keys) + len(values) + len(sorted) + len(copied)
	pairs(func(string, int) bool {
		return false
	})
	var failed error
	if failed != nil {
		sum += len(failed.Error())
	}
	for range 3 {
		sum++
	}

	return sum
}
