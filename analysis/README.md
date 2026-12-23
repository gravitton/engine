# Analysis

[![Go Dev Reference][ico-go-dev-reference]][link-go-dev-reference]

`go/analysis` passes over the code of a game, a package for each family of rules and `enginevet`
running them all: `determinism`, over the code a game marks as simulation, reporting what makes
one build, seed and input give another state on another run or machine

## Features

- **Marked code alone** – a directive marks a function or a whole file, so a scene's `Draw` sits
  beside its `Tick` unchecked, and a directive that marks nothing is reported rather than ignored.
- **Map order** – a range over a map, or over the iterators of `maps.All`, `maps.Keys` and
  `maps.Values`, or one of those iterators taken by anything but `slices.Sorted` and
  `slices.SortedFunc`, whose order differs from run to run.
- **Wall clock** – reading or waiting on the time, which no replay reproduces.
- **System** – anything of `os` or `net` and the packages beneath them, files and the network a tick
  run again would reach again.
- **Global random source** – `math/rand` and `math/rand/v2`, whose state no snapshot holds.
- **Transcendentals** – every function of `math` whose last bit may differ between architectures,
  all but those exact everywhere.
- **Goroutines** – a `go` statement, whose goroutines interleave differently from run to run.
- **Fused multiply-adds** – a floating-point product added without being rounded, in one
  expression, negated or not, or through a variable it was assigned to, which some architectures
  fuse into one multiply-add.

The rules behind them are in the [package documentation][link-go-dev-reference-determinism].

## Installation

```shell
go get -tool github.com/gravitton/engine/analysis/cmd/enginevet
```

## Usage

The directive in a doc comment marks its function:

```go
// Tick moves the ship and the rocks.
//
//engine:simulation
func (p *Play) Tick(context *engine.Context) {
	p.ship.Set(p.ship.Current().Add(p.velocity))
}
```

and above the package clause it marks the whole file:

```go
//engine:simulation

package physics
```

`enginevet` runs every pass over the packages it is given:

```shell
go tool enginevet ./...
```

or as the tool of `go vet`, in place of its own passes:

```shell
go vet -vettool=$(go tool -n enginevet) ./...
```

Each pass is named for what it reports and can be turned off by its flag, such as `-maprange=false`.

Full reference: [pkg.go.dev][link-go-dev-reference-determinism].

## Out of scope

The passes read the marked code alone: a marked function that calls an unmarked one, or a method
of another package that calls `math.Sin`, is not followed. Whether simulation state is plain data
is checked as a snapshot visits it, not here.

## Credits

- [Tomáš Novotný](https://github.com/tomas-novotny)
- [All Contributors][link-contributors]

## License

The MIT License (MIT). Please see [License File][link-licence] for more information.


[ico-go-dev-reference]:     https://img.shields.io/badge/go.dev-reference-007d9c?style=flat-square

[link-go-dev-reference]:    https://pkg.go.dev/github.com/gravitton/engine/analysis
[link-go-dev-reference-determinism]: https://pkg.go.dev/github.com/gravitton/engine/analysis/determinism
[link-contributors]:        https://github.com/gravitton/engine/contributors
[link-licence]:             ./LICENSE.md
