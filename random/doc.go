// Package random is the randomness of a simulation: a seeded generator of plain data, so one seed
// draws the same numbers on every run and on every architecture, and a hash of the generator
// follows every number drawn from it.
//
// Rand.IntN panics with [ErrInvalidBound] for a bound below one.
package random
