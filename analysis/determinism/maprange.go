package determinism

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

var mapRange = &analysis.Analyzer{
	Name:     "maprange",
	Doc:      "reports ranging over a map in simulation code",
	Requires: []*analysis.Analyzer{directive},
	Run: func(pass *analysis.Pass) (any, error) {
		pass.ResultOf[directive].(*simulation).inspect(func(node ast.Node) {
			statement, ok := node.(*ast.RangeStmt)
			if !ok {
				return
			}
			if _, ok := pass.TypesInfo.TypeOf(statement.X).Underlying().(*types.Map); ok {
				pass.Reportf(statement.Pos(), "range over a map in simulation: its order differs from run to run; range a slice, or the sorted keys")

				return
			}
			call, ok := ast.Unparen(statement.X).(*ast.CallExpr)
			if !ok {
				return
			}
			function := typeutil.StaticCallee(pass.TypesInfo, call)
			if function == nil || function.Pkg().Path() != "maps" {
				return
			}
			switch function.Name() {
			case "All", "Keys", "Values":
				pass.Reportf(statement.Pos(), "range over maps.%s in simulation: its order differs from run to run; range slices.Sorted(maps.Keys(m))", function.Name())
			}
		})

		return nil, nil
	},
}
