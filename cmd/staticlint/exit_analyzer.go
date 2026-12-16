package main

import (
	"go/ast"
	"go/types"
	"path/filepath"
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
		fname := pass.Fset.Position(file.Pos()).Filename
		if isGenerated(fname) || strings.HasSuffix(pass.Pkg.Path(), ".test") {
			continue
		}

		ast.Inspect(file, func(node ast.Node) bool {
			fn, ok := node.(*ast.FuncDecl)
			if !ok || fn.Name.Name != "main" || fn.Recv != nil {
				return true
			}
			// внутри main ищем вызовы os.Exit
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Exit" {
					return true
				}
				if isOsPackage(pass, sel.X) {
					pass.Reportf(call.Pos(), "запрещён прямой вызов os.Exit в функции main пакета main")
				}
				return true
			})
			return true
		})
	}
	return nil, nil
}

func isGenerated(path string) bool {
	return strings.HasPrefix(filepath.Base(path), "_")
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
