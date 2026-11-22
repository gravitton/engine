package determinism

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

var wallClock = &analysis.Analyzer{
	Name:     "wallclock",
	Doc:      "reports reading or waiting on the wall clock in simulation code",
	Requires: []*analysis.Analyzer{directive},
	Run: func(pass *analysis.Pass) (any, error) {
		simulation := pass.ResultOf[directive].(*simulation)
		simulation.inspect(func(node ast.Node) {
			function := simulation.function(node, "time")
			if function == nil {
				return
			}
			switch function.Name() {
			case "Now", "Since", "Until", "Sleep", "After", "AfterFunc", "Tick", "NewTimer", "NewTicker":
				pass.Reportf(node.Pos(), "time.%s in simulation: a tick knows its number, not the time; count ticks", function.Name())
			}
		})

		return nil, nil
	},
}
