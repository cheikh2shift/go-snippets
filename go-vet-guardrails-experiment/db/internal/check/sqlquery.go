// Package check defines custom static analyzers shipped via example.com/db/go.vet.
package check

import (
	"go/analysis"
	"go/ast"
	"go/types"
)

// SQLQuery reports calls to example.com/db.Query (and QueryBatch) whose first
// argument is not a compile-time string constant.
//
// It uses only the Go 1.28 standard library (go/analysis, go/ast, go/types) so
// the experiment runs without any external module downloads.
var SQLQuery = &analysis.Analyzer{
	Name: "sqlquery",
	Doc:  "reports calls to db.Query with non-constant SQL query strings",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}

			fn := calledFunc(pass, call)
			if fn == nil || fn.Pkg() == nil {
				return true
			}
			if fn.Pkg().Path() != "example.com/db" {
				return true
			}
			if fn.Name() != "Query" && fn.Name() != "QueryBatch" {
				return true
			}

			queryArg := call.Args[0]
			tv, ok := pass.TypesInfo.Types[queryArg]
			if !ok {
				return true
			}

			// A nil tv.Value means the expression is not a compile-time constant
			// (for example, string concatenation with a runtime variable or fmt.Sprintf).
			if tv.Value == nil {
				pass.Reportf(
					queryArg.Pos(),
					"non-constant SQL query passed to db.%s; pass a constant string and bind runtime values via args",
					fn.Name(),
				)
			}

			// TRIAL B (SemVer trap): Uncomment the block below to simulate tightening
			// the analyzer in a patch release (e.g., rejecting any constant expression
			// built with "+" even when both operands are compile-time constants).
			//
			// if bin, isBin := queryArg.(*ast.BinaryExpr); isBin && bin.Op.String() == "+" {
			// 	pass.Reportf(
			// 		queryArg.Pos(),
			// 		"avoid concatenated SQL query passed to db.%s even when constant; use a single string literal",
			// 		fn.Name(),
			// 	)
			// }

			return true
		})
	}
	return nil, nil
}

func calledFunc(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		obj := pass.TypesInfo.Uses[fun.Sel]
		if fn, ok := obj.(*types.Func); ok {
			return fn
		}
	case *ast.Ident:
		obj := pass.TypesInfo.Uses[fun]
		if fn, ok := obj.(*types.Func); ok {
			return fn
		}
	}
	return nil
}
