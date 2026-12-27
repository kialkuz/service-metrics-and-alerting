package main

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Doc — описание анализатора, которое покажет multichecker.
const Doc = "проверка на прямой вызов os.Exit в функции main пакета main"

// ExitAnalyzer запрещает прямой вызов os.Exit в main.
var ExitAnalyzer = &analysis.Analyzer{
	Name: "exitcheck",
	Doc:  Doc,
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	// проверяем только пакет main
	if pass.Pkg.Name() != "main" {
		return nil, nil
	}

	for _, file := range pass.Files {
		if ast.IsGenerated(file) || strings.HasSuffix(pass.Pkg.Path(), ".test") {
			continue
		}

		inMain := false
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FuncDecl:
				// помним, где мы: внутри main.main или нет
				inMain = n.Recv == nil &&
					n.Name.Name == "main" &&
					pass.Pkg.Path() == "main"
				return true
			case *ast.CallExpr:
				if !inMain {
					return true
				}
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok &&
					sel.Sel.Name == "Exit" &&
					isOsPackage(pass, sel.X) {
					pass.Reportf(n.Pos(), "запрещён прямой вызов os.Exit в функции main пакета main")
				}
			}
			return true
		})
	}
	return nil, nil
}

// isOsPackage проверяет, что выражение ссылается на настоящий пакет os,
// а не на одноимённую переменную или импорт с alias.
func isOsPackage(pass *analysis.Pass, expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return false
	}
	obj := pass.TypesInfo.ObjectOf(ident)
	pkgName, ok := obj.(*types.PkgName)
	return ok && pkgName.Imported().Path() == "os"
}
