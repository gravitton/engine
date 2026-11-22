// Command enginevet runs every pass of the engine's analysis, alone or as the tool of go vet: those
// of determinism over the code marked as simulation.
package main

import (
	"github.com/gravitton/engine/analysis/determinism"
	"golang.org/x/tools/go/analysis/multichecker"
)

func main() {
	multichecker.Main(determinism.Analyzers()...)
}
