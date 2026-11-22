package determinism

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

var globalRandom = &analysis.Analyzer{
	Name:     "globalrandom",
	Doc:      "reports use of math/rand in simulation code",
	Requires: []*analysis.Analyzer{directive},
	Run: func(pass *analysis.Pass) (any, error) {
		simulation := pass.ResultOf[directive].(*simulation)
		simulation.inspect(func(node ast.Node) {
			for _, path := range []string{"math/rand", "math/rand/v2"} {
				if function := simulation.function(node, path); function != nil {
					pass.Reportf(node.Pos(), "%s.%s in simulation: no snapshot holds its state; draw from the random source of the tick", path, function.Name())
				}
			}
		})

		return nil, nil
	},
}
