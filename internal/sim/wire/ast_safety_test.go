package wire_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestV212ASTAllWireRPCExportsPreventPrecisionLoss parses every non-test Go source file in
// internal/sim/wire so newly added RPC DTO structs cannot bypass safety_test.go's manual list.
func TestV212ASTAllWireRPCExportsPreventPrecisionLoss(t *testing.T) {
	t.Parallel()

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	fset := token.NewFileSet()
	bannedTypes := map[string]bool{
		"kernel.Amount":     true,
		"kernel.EntityID":   true,
		"kernel.ContractID": true,
	}
	// state_dto.go holds internal in-process TUI bridge summaries (not JSON-RPC wire payloads).
	nonRPCFiles := map[string]bool{
		"state_dto.go": true,
	}
	suspectMoneyOrIDSubstrs := []string{
		"Amount", "Money", "Cash", "Balance", "Worth", "Price", "USD", "Minor", "Salary", "Debt",
		"Seed", "GroupID", "Shares",
	}

	var exprStr func(ast.Expr) string
	exprStr = func(e ast.Expr) string {
		switch x := e.(type) {
		case *ast.Ident:
			return x.Name
		case *ast.SelectorExpr:
			return exprStr(x.X) + "." + x.Sel.Name
		case *ast.StarExpr:
			return "*" + exprStr(x.X)
		case *ast.ArrayType:
			return "[]" + exprStr(x.Elt)
		case *ast.MapType:
			return "map[" + exprStr(x.Key) + "]" + exprStr(x.Value)
		default:
			return ""
		}
	}

	scannedStructs := 0
	for _, de := range entries {
		name := de.Name()
		if de.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || nonRPCFiles[name] {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Clean(name), nil, 0)
		if err != nil {
			t.Fatalf("ParseFile(%s): %v", name, err)
		}
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ts.Name.IsExported() {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				scannedStructs++
				for _, fld := range st.Fields.List {
					typeName := exprStr(fld.Type)
					baseType := strings.TrimLeft(typeName, "*[]")
					for _, ident := range fld.Names {
						if !ident.IsExported() {
							continue
						}
						if bannedTypes[baseType] {
							t.Errorf("%s.%s (%s) uses raw %s; use MoneyDTO / EntityIDStr instead", ts.Name.Name, ident.Name, name, typeName)
						}
						jsonTag := ""
						hasStringEnc := false
						if fld.Tag != nil {
							rawTag := strings.Trim(fld.Tag.Value, "`")
							jsonTag = reflect.StructTag(rawTag).Get("json")
							for _, opt := range strings.Split(jsonTag, ",")[1:] {
								if opt == "string" {
									hasStringEnc = true
									break
								}
							}
						}
						if (baseType == "int64" || baseType == "uint64") && !hasStringEnc {
							for _, sub := range suspectMoneyOrIDSubstrs {
								if strings.Contains(ident.Name, sub) {
									t.Errorf("%s.%s (%s) uses raw %s for JS-unsafe field; use MoneyDTO / SeedStr or ,string json tag", ts.Name.Name, ident.Name, name, typeName)
								}
							}
						}
						if fld.Tag != nil {
							jt := jsonTag
							if jt == "" {
								t.Errorf("%s.%s (%s) missing json tag", ts.Name.Name, ident.Name, name)
							} else if jt != "-" {
								jname := strings.Split(jt, ",")[0]
								if jname != strings.ToLower(jname) {
									t.Errorf("%s.%s (%s) json tag %q must be snake_case lowercase", ts.Name.Name, ident.Name, name, jname)
								}
							}
						}
					}
				}
			}
		}
	}
	if scannedStructs < 20 {
		t.Fatalf("expected >= 20 exported wire RPC structs scanned by AST gate, got %d", scannedStructs)
	}
}
