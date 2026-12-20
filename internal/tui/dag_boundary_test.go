package tui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestTUIStrictBoundaryInvariants(t *testing.T) {
	t.Parallel()

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir(.): %v", err)
	}

	fset := token.NewFileSet()
	var domainImports []string
	var storageImports []string
	var forbiddenSelectors []string
	var forbiddenShowBools []string

	allowedShowFields := map[string]bool{
		"ShowDrawer":   true,
		"ShowBookMode": true,
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		name := entry.Name()
		isTest := strings.HasSuffix(name, "_test.go")

		mode := parser.Mode(0)
		if isTest {
			mode = parser.ImportsOnly
		}
		f, parseErr := parser.ParseFile(fset, filepath.Clean(name), nil, mode)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", name, parseErr)
		}

		for _, imp := range f.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)
			if importPath == "birthseed/internal/storage" {
				storageImports = append(storageImports, name)
			}
			if !isTest && strings.HasPrefix(importPath, "birthseed/internal/domain/") {
				domainImports = append(domainImports, name+":"+importPath)
			}
		}

		if isTest {
			continue
		}

		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.SelectorExpr:
				if node.Sel != nil {
					switch node.Sel.Name {
					case "State", "Components", "Bundle":
						pos := fset.Position(node.Pos())
						forbiddenSelectors = append(forbiddenSelectors, pos.String()+":."+node.Sel.Name)
					}
				}
			case *ast.TypeSpec:
				if node.Name != nil && node.Name.Name == "Model" {
					if st, ok := node.Type.(*ast.StructType); ok && st.Fields != nil {
						for _, field := range st.Fields.List {
							for _, ident := range field.Names {
								if strings.HasPrefix(ident.Name, "Show") && !allowedShowFields[ident.Name] {
									forbiddenShowBools = append(forbiddenShowBools, ident.Name)
								}
							}
						}
					}
				}
			}
			return true
		})
	}

	if len(storageImports) > 0 {
		t.Fatalf("internal/tui must not import birthseed/internal/storage: %v", storageImports)
	}
	if len(domainImports) > 0 {
		t.Fatalf("internal/tui non-test files must not import internal/domain/*: %v", domainImports)
	}
	if len(forbiddenSelectors) > 0 {
		t.Fatalf("internal/tui non-test files must not dereference .State/.Components/.Bundle: %v", forbiddenSelectors)
	}
	if len(forbiddenShowBools) > 0 {
		t.Fatalf("tui.Model must not re-introduce Show* modal bools (use modalStack): %v", forbiddenShowBools)
	}
}

// pureSimClient wraps *sim.InProcessClient without matching *sim.InProcessClient concrete type assertions,
// proving NewModelWithClient runs end-to-end with m.Engine == nil.
type pureSimClient struct {
	sim.SimClient
}

func TestNewModelWithClientNilEngineAndOverlayAPI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewModernEngine(20260808, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	wrapped := pureSimClient{SimClient: sim.NewInProcessClient(eng)}
	m := NewModelWithClient(wrapped, Options{
		Lang:        "en",
		Width:       120,
		Height:      36,
		StartOnFork: true,
	})
	if m.Engine != nil {
		t.Fatal("expected NewModelWithClient with non-InProcessClient to keep m.Engine == nil")
	}
	if !m.HasModal("launch_fork") || m.ActiveModalID() != "launch_fork" {
		t.Fatalf("expected launch_fork active, has=%v top=%q", m.HasModal("launch_fork"), m.ActiveModalID())
	}
	if frame := m.RenderFrame(); frame == "" {
		t.Fatal("expected non-empty launch frame with nil m.Engine")
	}

	// Verify Z-order priority: opening help before settings still keeps help topmost.
	m.OpenModal("help")
	m.OpenModal("settings")
	if got := m.ActiveModalID(); got != "help" {
		t.Fatalf("expected help above settings in priority order, got %q", got)
	}
	_ = m.CloseTopModal()
	if got := m.ActiveModalID(); got != "settings" {
		t.Fatalf("expected settings topmost after closing help, got %q", got)
	}
	m.ClearModals()
	if m.ActiveModalID() != "" {
		t.Fatalf("expected empty overlay stack after ClearModals, got %q", m.ActiveModalID())
	}

	// Launch, advance, render, and restart cleanly without ever touching m.Engine.
	m.OpenModal("launch_fork")
	_ = m.launchCharacterFromFork()
	if m.HasModal("launch_fork") {
		t.Fatal("expected launch_fork closed after launch")
	}
	m.AdvanceTurn()
	if frame := m.RenderFrame(); frame == "" {
		t.Fatal("expected non-empty live HUD frame with nil m.Engine")
	}
	m.RestartNewLife()
	if !m.HasModal("launch_fork") || m.Engine != nil {
		t.Fatalf("expected RestartNewLife to return to launch_fork with nil Engine, has=%v eng=%v", m.HasModal("launch_fork"), m.Engine != nil)
	}
}
