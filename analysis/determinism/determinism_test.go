package determinism_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/analysis/determinism"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzers(t *testing.T) {
	analyzers := determinism.Analyzers()

	t.Run("the passes are valid together", func(t *testing.T) {
		assert.NoError(t, analysis.Validate(analyzers))
	})
	for _, analyzer := range analyzers {
		t.Run(analyzer.Name+" reports what breaks its rule alone", func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), analyzer, analyzer.Name)
		})
	}
	t.Run("a directive above the package clause marks the file, and a doc comment its function", func(t *testing.T) {
		analysistest.Run(t, analysistest.TestData(), analyzerNamed(analyzers, "wallclock"), "marking/...")
	})
	for _, analyzer := range analyzers {
		t.Run(analyzer.Name+" leaves unmarked code alone", func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), analyzer, "unmarked")
		})
	}
}

func analyzerNamed(analyzers []*analysis.Analyzer, name string) *analysis.Analyzer {
	for _, analyzer := range analyzers {
		if analyzer.Name == name {
			return analyzer
		}
	}

	panic("determinism_test: no analyzer " + name)
}
