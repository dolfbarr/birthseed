package server

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func exprContainsDotErrorCall(expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if found || n == nil {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if ok && sel.Sel.Name == "Error" && len(call.Args) == 0 {
			found = true
			return false
		}
		return true
	})
	return found
}

// TestUP71ServerErrorContractForbidsRawErrErrorAST statically scans every non-test Go file
// in internal/server to guarantee raw err.Error() is never passed directly into wire.RPCError.Message.
func TestUP71ServerErrorContractForbidsRawErrErrorAST(t *testing.T) {
	t.Parallel()

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	fset := token.NewFileSet()
	checkedFiles := 0

	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".go") || strings.HasSuffix(ent.Name(), "_test.go") {
			continue
		}
		checkedFiles++
		f, pErr := parser.ParseFile(fset, filepath.Clean(ent.Name()), nil, 0)
		if pErr != nil {
			t.Fatalf("parse %s: %v", ent.Name(), pErr)
		}

		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.CompositeLit:
				// Detect &wire.RPCError{..., Message: <contains .Error()>}
				if sel, ok := node.Type.(*ast.SelectorExpr); ok && sel.Sel.Name == "RPCError" {
					for _, elt := range node.Elts {
						kv, okKV := elt.(*ast.KeyValueExpr)
						if !okKV {
							continue
						}
						if keyIdent, okID := kv.Key.(*ast.Ident); okID && keyIdent.Name == "Message" {
							if exprContainsDotErrorCall(kv.Value) {
								pos := fset.Position(kv.Pos())
								t.Errorf("%s:%d: raw .Error() passed directly into wire.RPCError.Message; use s.rpcError(...)", pos.Filename, pos.Line)
							}
						}
					}
				}
			case *ast.CallExpr:
				// Detect rpcErrResp(..., ..., <contains .Error()>)
				if id, ok := node.Fun.(*ast.Ident); ok && id.Name == "rpcErrResp" && len(node.Args) >= 3 {
					if exprContainsDotErrorCall(node.Args[2]) {
						pos := fset.Position(node.Pos())
						t.Errorf("%s:%d: raw .Error() passed directly into rpcErrResp; sanitize error first", pos.Filename, pos.Line)
					}
				}
			}
			return true
		})
	}
	if checkedFiles == 0 {
		t.Fatal("expected >= 1 non-test Go file in internal/server")
	}
}

func TestUP71ServerRPCErrorsAreSanitized(t *testing.T) {
	ctx := context.Background()
	srv, err := New(ctx, Config{
		DataDir:     t.TempDir(),
		Seed:        71055,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "ru",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Invalid JSON params on sim.advance must not leak Go json.SyntaxError text.
	resp := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "sim.advance",
		Params:  json.RawMessage(`{invalid json`),
	})
	if resp.Error == nil {
		t.Fatal("expected RPC error for malformed params")
	}
	if strings.Contains(resp.Error.Message, "invalid character") || strings.Contains(resp.Error.Message, "looking for") {
		t.Fatalf("raw Go JSON error leaked into RPCError.Message: %q", resp.Error.Message)
	}

	// Empty transition_step payload via sim.apply must return clean Russian message without "unknown transition step".
	applyParams, _ := json.Marshal(map[string]any{
		"type":    "transition_step",
		"payload": map[string]any{},
	})
	resp2 := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`2`),
		Method:  "sim.apply",
		Params:  applyParams,
	})
	if resp2.Error == nil {
		t.Fatal("expected RPC error for empty transition_step")
	}
	if strings.Contains(strings.ToLower(resp2.Error.Message), "unknown transition step") || strings.Contains(resp2.Error.Message, `""`) {
		t.Fatalf("raw transition_step error leaked into RU RPCError.Message: %q", resp2.Error.Message)
	}
}
