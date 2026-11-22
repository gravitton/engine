package determinism

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

var goroutine = &analysis.Analyzer{
	Name:     "goroutine",
	Doc:      "reports go statements in simulation code",
	Requires: []*analysis.Analyzer{directive},
	Run: func(pass *analysis.Pass) (any, error) {
		pass.ResultOf[directive].(*simulation).inspect(func(node ast.Node) {
			if statement, ok := node.(*ast.GoStmt); ok {
				pass.Reportf(statement.Pos(), "go statement in simulation: goroutines interleave differently from run to run")
			}
		})

		return nil, nil
	},
}
