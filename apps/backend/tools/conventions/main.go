// Command conventions checks the backend's set and transaction rules in one analysis pass.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/singlechecker"
)

var conventions = &analysis.Analyzer{
	Name: "conventions",
	Doc:  "check uses of sets and transaction contexts",
	Run:  check,
}

func main() {
	singlechecker.Main(conventions)
}

func check(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if ast.IsGenerated(file) || strings.Contains(pass.Pkg.Path(), "/generated/") {
			continue
		}
		for node := range ast.Preorder(file) {
			switch n := node.(type) {
			case *ast.MapType:
				value, ok := n.Value.(*ast.StructType)
				if ok && value.Fields.NumFields() == 0 && !strings.HasSuffix(pass.Pkg.Path(), "/shared/cpcolls") {
					pass.Reportf(n.Pos(), "use cpcolls.Set instead of a map to struct{}")
				}
			case *ast.AssignStmt:
				if setsTrue(pass.TypesInfo, n) {
					pass.Reportf(n.Pos(), "use cpcolls.Set instead of a map to bool")
				}
			case *ast.CallExpr:
				checkTransaction(pass, n)
			}
		}
	}
	return nil, nil //nolint:nilnil // This analyzer reports diagnostics and has no result for other analyzers.
}

// Boolean lookups are fine. Adding a key by storing true is the set operation.
func setsTrue(info *types.Info, assign *ast.AssignStmt) bool {
	if assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return false
	}
	index, ok := assign.Lhs[0].(*ast.IndexExpr)
	if !ok {
		return false
	}
	value, ok := assign.Rhs[0].(*ast.Ident)
	if !ok || value.Name != "true" {
		return false
	}
	m, ok := types.Unalias(info.TypeOf(index.X)).(*types.Map)
	return ok && types.Identical(m.Elem(), types.Typ[types.Bool])
}

func checkTransaction(pass *analysis.Pass, call *ast.CallExpr) {
	method, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || method.Sel.Name != "InTx" || len(call.Args) != 2 {
		return
	}
	fn, ok := call.Args[1].(*ast.FuncLit)
	if !ok || fn.Type.Params.NumFields() != 1 {
		return
	}
	param := fn.Type.Params.List[0]
	if len(param.Names) == 1 && param.Names[0].Name == "ctx" {
		return
	}
	if types.Unalias(pass.TypesInfo.TypeOf(param.Type)).String() == "context.Context" {
		pass.Reportf(param.Pos(), "name the transaction's context ctx so it hides the outer context")
	}
}
