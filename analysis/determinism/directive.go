package determinism

import (
	"go/ast"
	"go/types"
	"reflect"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	prefix = "//engine:"
	name   = "simulation"
)

var directive = &analysis.Analyzer{
	Name:       "directive",
	Doc:        "reports //engine: directives that mark nothing",
	ResultType: reflect.TypeFor[*simulation](),
	Run: func(pass *analysis.Pass) (any, error) {
		simulation := &simulation{info: pass.TypesInfo}
		for _, file := range pass.Files {
			simulation.mark(pass, file)
		}

		return simulation, nil
	},
}

// simulation is the code of a package its directives mark, which every other pass reads.
type simulation struct {
	info  *types.Info
	nodes []ast.Node
}

// mark adds the file when a directive above its package clause marks it, else the functions
// whose doc comments do, and reports every directive that marks nothing.
func (s *simulation) mark(pass *analysis.Pass, file *ast.File) {
	functions := map[*ast.CommentGroup]*ast.FuncDecl{}
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok && function.Doc != nil {
			functions[function.Doc] = function
		}
	}

	whole := false
	var marked []ast.Node
	for _, group := range file.Comments {
		for _, comment := range group.List {
			text, ok := strings.CutPrefix(comment.Text, prefix)
			if !ok {
				continue
			}
			switch directive, _, _ := strings.Cut(text, " "); {
			case directive != name:
				pass.Reportf(comment.Pos(), "%s%s is no directive of the engine: %s%s is its one", prefix, directive, prefix, name)
			case group.End() < file.Package:
				whole = true
			case functions[group] != nil:
				marked = append(marked, functions[group])
			default:
				pass.Reportf(comment.Pos(), "%s%s marks nothing here: it marks a file above its package clause or a function in its doc comment", prefix, name)
			}
		}
	}

	if whole {
		s.nodes = append(s.nodes, file)

		return
	}
	s.nodes = append(s.nodes, marked...)
}

// inspect calls visit with every node of the marked code, each declaration in preorder.
func (s *simulation) inspect(visit func(node ast.Node)) {
	for _, root := range s.nodes {
		for node := range ast.Preorder(root) {
			visit(node)
		}
	}
}

// object returns what the node names, where it is an identifier that uses one, and nil for any
// other node.
func (s *simulation) object(node ast.Node) types.Object {
	identifier, ok := node.(*ast.Ident)
	if !ok {
		return nil
	}

	return s.info.Uses[identifier]
}

// function returns the function of the package at the path the node names, or nil for any other
// node, a method among them.
func (s *simulation) function(node ast.Node, path string) *types.Func {
	identifier, ok := node.(*ast.Ident)
	if !ok {
		return nil
	}
	function, ok := s.info.Uses[identifier].(*types.Func)
	if !ok || function.Signature().Recv() != nil || function.Pkg().Path() != path {
		return nil
	}

	return function
}
