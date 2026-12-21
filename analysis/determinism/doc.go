// Package determinism holds the go/analysis passes that keep simulation code deterministic: one
// build, seed and input give one state on every machine only when the code a tick runs follows
// rules no compiler checks.
//
// The passes read the code that says it is simulation, through the directive
//
//	//engine:simulation
//
// in a comment above the package clause, which marks the whole file, or in the doc comment of a
// function or a method, which marks that declaration alone, so the Draw of a scene may sit beside
// its Tick unchecked. Every other declaration is left alone, and so is what a marked one calls in
// another function or package.
//
// [Analyzers] returns them, each named for what it reports:
//
//   - directive: a directive that marks nothing, placed elsewhere or misspelled.
//   - maprange: a range over a map, or over an iterator of maps.All, maps.Keys or maps.Values, or
//     such an iterator taken by anything but slices.Sorted and slices.SortedFunc, whose order
//     differs from run to run.
//   - wallclock: reading or waiting on the wall clock, which no replay reproduces.
//   - system: anything of os or net and the packages beneath them, files and the network a tick
//     run again would reach again.
//   - globalrandom: math/rand and math/rand/v2, whose state no snapshot holds.
//   - transcendental: the functions of math whose last bit may differ between architectures,
//     every one but those exact everywhere, such as Sqrt, Floor and FMA.
//   - goroutine: a go statement, whose goroutines interleave differently from run to run.
//   - fusedmultiplyadd: a floating-point product added or subtracted without a conversion that
//     rounds it first, in the same expression, negated or not, or through a variable it was
//     assigned to, which some architectures fuse into one multiply-add.
//
// The command enginevet runs them, alone or as the tool of go vet.
package determinism
