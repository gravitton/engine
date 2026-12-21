package determinism

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

var fusedMultiplyAdd = &analysis.Analyzer{
	Name:     "fusedmultiplyadd",
	Doc:      "reports floating-point products added without being rounded first in simulation code",
	Requires: []*analysis.Analyzer{directive},
	Run: func(pass *analysis.Pass) (any, error) {
		simulation := pass.ResultOf[directive].(*simulation)
		sums := sums{pass: pass, held: map[types.Object]bool{}}
		simulation.inspect(sums.hold)
		simulation.inspect(sums.check)

		return nil, nil
	},
}

// sums finds the floating-point products of the marked code that reach an addition or a
// subtraction unrounded, in the same expression or through a variable that holds one.
type sums struct {
	pass *analysis.Pass
	held map[types.Object]bool
}

// hold records the variables an assignment or a declaration gives a product that is not rounded,
// including one multiplied in place.
func (s *sums) hold(node ast.Node) {
	switch node := node.(type) {
	case *ast.AssignStmt:
		switch node.Tok {
		case token.MUL_ASSIGN:
			s.holdIn(node.Lhs[0])
		case token.ASSIGN, token.DEFINE:
			s.holdAssigned(node.Lhs, node.Rhs)
		}
	case *ast.ValueSpec:
		for i, value := range node.Values {
			if s.isProduct(value) {
				s.holdIn(node.Names[i])
			}
		}
	}
}

// holdAssigned records the targets given a product, one value to each, none for the values of
// one call.
func (s *sums) holdAssigned(targets, values []ast.Expr) {
	if len(targets) != len(values) {
		return
	}
	for i, value := range values {
		if s.isProduct(value) {
			s.holdIn(targets[i])
		}
	}
}

// holdIn records the variable the target names, when it is a float, as holding a product.
func (s *sums) holdIn(target ast.Expr) {
	if identifier, ok := ast.Unparen(target).(*ast.Ident); ok && s.isFloat(identifier) {
		s.held[s.pass.TypesInfo.ObjectOf(identifier)] = true
	}
}

// check reports every operand of an addition or a subtraction that is a product not rounded, or a
// variable holding one.
func (s *sums) check(node ast.Node) {
	switch node := node.(type) {
	case *ast.BinaryExpr:
		if node.Op == token.ADD || node.Op == token.SUB {
			s.report(node.X)
			s.report(node.Y)
		}
	case *ast.AssignStmt:
		if node.Tok == token.ADD_ASSIGN || node.Tok == token.SUB_ASSIGN {
			s.report(node.Lhs[0])
			s.report(node.Rhs[0])
		}
	}
}

func (s *sums) report(operand ast.Expr) {
	if s.isProduct(operand) {
		s.pass.Reportf(operand.Pos(), "product added without being rounded in simulation: it may fuse into a multiply-add on some architectures; write %s(a*b)", types.TypeString(s.pass.TypesInfo.TypeOf(operand), types.RelativeTo(s.pass.Pkg)))

		return
	}
	if identifier, ok := s.unnegated(operand).(*ast.Ident); ok && s.held[s.pass.TypesInfo.ObjectOf(identifier)] {
		s.pass.Reportf(operand.Pos(), "%s holds a product not rounded, added in simulation: it may fuse into a multiply-add on some architectures; round the product where it is assigned", identifier.Name)
	}
}

// isProduct reports whether the expression is a multiplication of floats, not a constant, bare, in
// parentheses or negated, as often as it is, which arm64 fuses alike.
func (s *sums) isProduct(expression ast.Expr) bool {
	product, ok := s.unnegated(expression).(*ast.BinaryExpr)

	return ok && product.Op == token.MUL && s.isFloat(product) && s.pass.TypesInfo.Types[product].Value == nil
}

// unnegated returns the expression within every parenthesis and unary minus around it.
func (s *sums) unnegated(expression ast.Expr) ast.Expr {
	for {
		expression = ast.Unparen(expression)
		negated, ok := expression.(*ast.UnaryExpr)
		if !ok || negated.Op != token.SUB {
			return expression
		}
		expression = negated.X
	}
}

// isFloat reports whether the expression is of a floating-point type.
func (s *sums) isFloat(expression ast.Expr) bool {
	basic, ok := s.pass.TypesInfo.TypeOf(expression).Underlying().(*types.Basic)

	return ok && basic.Info()&types.IsFloat != 0
}
