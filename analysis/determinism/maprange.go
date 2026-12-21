package determinism

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

var mapRange = &analysis.Analyzer{
	Name:     "maprange",
	Doc:      "reports ranging over a map in simulation code, or taking its iterators unsorted",
	Requires: []*analysis.Analyzer{directive},
	Run: func(pass *analysis.Pass) (any, error) {
		o := &orders{pass: pass, taken: map[*ast.CallExpr]bool{}}
		pass.ResultOf[directive].(*simulation).inspect(o.visit)

		return nil, nil
	},
}

// orders is the pass of the map orders over the simulation code: the calls of the iterators of maps
// a range or a sort already takes, seen before the calls themselves, so each is reported once or
// left alone.
type orders struct {
	pass  *analysis.Pass
	taken map[*ast.CallExpr]bool
}

// visit reports a range over a map or over an iterator of maps, and an iterator of maps taken by
// anything but slices.Sorted and slices.SortedFunc, whose order differs from run to run.
func (o *orders) visit(node ast.Node) {
	switch node := node.(type) {
	case *ast.RangeStmt:
		o.visitRange(node)
	case *ast.CallExpr:
		o.visitCall(node)
	}
}

// visitRange reports a range over a map or over an iterator of maps.
func (o *orders) visitRange(statement *ast.RangeStmt) {
	if _, ok := o.pass.TypesInfo.TypeOf(statement.X).Underlying().(*types.Map); ok {
		o.pass.Reportf(statement.Pos(), "range over a map in simulation: its order differs from run to run; range a slice, or the sorted keys")

		return
	}

	call, name := o.iteratorOf(statement.X)
	if call == nil {
		return
	}
	o.taken[call] = true
	o.pass.Reportf(statement.Pos(), "range over maps.%s in simulation: its order differs from run to run; range slices.Sorted(maps.Keys(m))", name)
}

// visitCall reports an iterator of maps no range or sort took, and takes those a sort sorts.
func (o *orders) visitCall(call *ast.CallExpr) {
	if o.isSort(call) {
		for _, argument := range call.Args {
			if iterator, _ := o.iteratorOf(argument); iterator != nil {
				o.taken[iterator] = true
			}
		}

		return
	}

	if iterator, name := o.iteratorOf(call); iterator != nil && !o.taken[iterator] {
		o.pass.Reportf(call.Pos(), "maps.%s taken unsorted in simulation: its order differs from run to run; take slices.Sorted(maps.Keys(m))", name)
	}
}

// iteratorOf returns the call of maps.All, maps.Keys or maps.Values the expression is, with the
// name of the function, and nil for any other.
func (o *orders) iteratorOf(expression ast.Expr) (*ast.CallExpr, string) {
	call, ok := ast.Unparen(expression).(*ast.CallExpr)
	if !ok {
		return nil, ""
	}
	function := typeutil.StaticCallee(o.pass.TypesInfo, call)
	if function == nil || function.Pkg() == nil || function.Pkg().Path() != "maps" {
		return nil, ""
	}

	switch function.Name() {
	case "All":
		return call, "All"
	case "Keys":
		return call, "Keys"
	case "Values":
		return call, "Values"
	default:
		return nil, ""
	}
}

// isSort reports whether the call is of slices.Sorted or slices.SortedFunc, which take an iterator
// in its own order and return its values sorted.
func (o *orders) isSort(call *ast.CallExpr) bool {
	function := typeutil.StaticCallee(o.pass.TypesInfo, call)
	if function == nil || function.Pkg() == nil || function.Pkg().Path() != "slices" {
		return false
	}

	return function.Name() == "Sorted" || function.Name() == "SortedFunc"
}
