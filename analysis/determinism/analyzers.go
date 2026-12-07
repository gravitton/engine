package determinism

import "golang.org/x/tools/go/analysis"

// Analyzers returns every pass of the package, the directive first.
func Analyzers() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		directive,
		mapRange,
		wallClock,
		system,
		globalRandom,
		transcendental,
		goroutine,
		fusedMultiplyAdd,
	}
}
