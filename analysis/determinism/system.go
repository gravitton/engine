package determinism

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var system = &analysis.Analyzer{
	Name:     "system",
	Doc:      "reports the operating system and the network named in simulation code",
	Requires: []*analysis.Analyzer{directive},
	Run: func(pass *analysis.Pass) (any, error) {
		simulation := pass.ResultOf[directive].(*simulation)
		simulation.inspect(func(node ast.Node) {
			object := simulation.object(node)
			if object == nil || object.Pkg() == nil {
				return
			}
			root, _, _ := strings.Cut(object.Pkg().Path(), "/")
			switch root {
			case "os", "net":
				pass.Reportf(node.Pos(), "%s.%s in simulation: a tick reaches files and the network through the engine; ask it from the tick", object.Pkg().Name(), object.Name())
			}
		})

		return nil, nil
	},
}
