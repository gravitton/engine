package determinism

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

var transcendental = &analysis.Analyzer{
	Name:     "transcendental",
	Doc:      "reports math functions that are not bit-identical across architectures in simulation code",
	Requires: []*analysis.Analyzer{directive},
	Run: func(pass *analysis.Pass) (any, error) {
		simulation := pass.ResultOf[directive].(*simulation)
		simulation.inspect(func(node ast.Node) {
			function := simulation.function(node, "math")
			if function == nil {
				return
			}
			switch function.Name() {
			case "Abs", "Ceil", "Copysign", "Dim", "FMA", "Float32bits", "Float32frombits", "Float64bits",
				"Float64frombits", "Floor", "Frexp", "Ilogb", "Inf", "IsInf", "IsNaN", "Ldexp", "Logb", "Max",
				"Min", "Mod", "Modf", "NaN", "Nextafter", "Nextafter32", "Remainder", "Round", "RoundToEven",
				"Signbit", "Sqrt", "Trunc":
			default:
				pass.Reportf(node.Pos(), "math.%s in simulation: its last bit may differ between architectures", function.Name())
			}
		})

		return nil, nil
	},
}
