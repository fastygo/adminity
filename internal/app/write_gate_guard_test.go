package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestPIISyncWritesEnterWriteGate(t *testing.T) {
	src, err := os.ReadFile("pii_sync.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "pii_sync.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		gated := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "EnterWriteGate" {
				gated = true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if sel.Sel.Name != "ExecContext" && sel.Sel.Name != "BeginTx" {
				return true
			}
			if !gated && !strings.Contains(fn.Name.Name, "Read") {
				t.Errorf("%s writes with %s without EnterWriteGate", fn.Name.Name, sel.Sel.Name)
			}
			return true
		})
	}
}
