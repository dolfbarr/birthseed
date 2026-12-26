package sim_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

// TestV320ASTAllActionBlockedErrorsMappedAndLocalized parses every non-test Go file in internal/sim,
// finds every ActionBlockedError composite literal, and verifies that EVERY Detail maps to a specific
// localized error (never falling back to modern.err.unavailable or leaking [missing:] / raw English in RU).
func TestV320ASTAllActionBlockedErrorsMappedAndLocalized(t *testing.T) {
	t.Parallel()

	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.StartingAge = 28
	opts.StartingCashUSD = 1_000_000

	eng, err := sim.NewPlayableModernEngine(320901, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	unavailEN := eng.RenderTextRef("en", kernel.NewTextRef("modern.err.unavailable", nil))
	unavailRU := eng.RenderTextRef("ru", kernel.NewTextRef("modern.err.unavailable", nil))

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	fset := token.NewFileSet()
	scanned := 0

	extractSample := func(expr ast.Expr) (string, bool) {
		switch x := expr.(type) {
		case *ast.BasicLit:
			if x.Kind == token.STRING {
				s, uErr := strconv.Unquote(x.Value)
				return s, uErr == nil
			}
		case *ast.CallExpr:
			sel, okSel := x.Fun.(*ast.SelectorExpr)
			if !okSel || sel.Sel.Name != "Sprintf" || len(x.Args) == 0 {
				return "", false
			}
			lit, okLit := x.Args[0].(*ast.BasicLit)
			if !okLit || lit.Kind != token.STRING {
				return "", false
			}
			tmpl, uErr := strconv.Unquote(lit.Value)
			if uErr != nil {
				return "", false
			}
			// Synthesize deterministic representative format arguments.
			sample := tmpl
			repls := [][2]string{
				{"%%", "%"},
				{"%q", `"bachelors"`},
				{"%.0f", "50"},
				{"%.1f", "50.0"},
				{"%.2f", "1.50"},
				{"%f", "50"},
				{"%d", "18"},
				{"%v", "USA"},
				{"%s", "USA"},
			}
			for _, r := range repls {
				sample = strings.ReplaceAll(sample, r[0], r[1])
			}
			return sample, true
		}
		return "", false
	}

	extractStatus := func(expr ast.Expr) wire.ActionAvailabilityStatus {
		sel, ok := expr.(*ast.SelectorExpr)
		if !ok {
			return ""
		}
		switch sel.Sel.Name {
		case "ActionStatusNeedCash":
			return wire.ActionStatusNeedCash
		case "ActionStatusAgeLocked":
			return wire.ActionStatusAgeLocked
		case "ActionStatusCooldown":
			return wire.ActionStatusCooldown
		case "ActionStatusInProgress":
			return wire.ActionStatusInProgress
		case "ActionStatusCompleted":
			return wire.ActionStatusCompleted
		case "ActionStatusPrereq":
			return wire.ActionStatusPrereq
		case "ActionStatusSandboxOnly":
			return wire.ActionStatusSandboxOnly
		case "ActionStatusBlocked":
			return wire.ActionStatusBlocked
		}
		return ""
	}

	for _, de := range entries {
		name := de.Name()
		if de.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, pErr := parser.ParseFile(fset, filepath.Clean(name), nil, 0)
		if pErr != nil {
			t.Fatalf("ParseFile(%s): %v", name, pErr)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			id, okID := cl.Type.(*ast.Ident)
			if !okID || id.Name != "ActionBlockedError" {
				return true
			}
			var code, detail, prereqKey string
			var status wire.ActionAvailabilityStatus
			hasMinAge, hasMaxAge, hasCooldown, hasReqMinor, hasReqCcy := false, false, false, false, false
			hasDetailExpr := false
			for _, elt := range cl.Elts {
				kv, okKV := elt.(*ast.KeyValueExpr)
				if !okKV {
					continue
				}
				kIdent, okK := kv.Key.(*ast.Ident)
				if !okK {
					continue
				}
				switch kIdent.Name {
				case "Code":
					if s, okS := extractSample(kv.Value); okS {
						code = s
					}
				case "Status":
					status = extractStatus(kv.Value)
				case "Detail":
					hasDetailExpr = true
					if s, okS := extractSample(kv.Value); okS {
						detail = s
					}
				case "PrereqKey":
					if s, okS := extractSample(kv.Value); okS {
						prereqKey = s
					}
				case "MinAge":
					hasMinAge = true
				case "MaxAge":
					hasMaxAge = true
				case "CooldownMonths":
					hasCooldown = true
				case "RequiredMinor":
					hasReqMinor = true
				case "RequiredCcy":
					hasReqCcy = true
				}
			}
			if !hasDetailExpr && code == "" {
				return true
			}
			if detail == "" && code == "" {
				return true
			}
			scanned++
			pos := fset.Position(cl.Pos())
			loc := fmt.Sprintf("%s:%d", name, pos.Line)

			sampleErr := &sim.ActionBlockedError{
				Code:      sim.ErrorCode(code),
				Status:    status,
				Detail:    detail,
				PrereqKey: prereqKey,
			}
			if hasMinAge {
				sampleErr.MinAge = 18
			}
			if hasMaxAge {
				sampleErr.MaxAge = 6
			}
			if hasCooldown {
				sampleErr.CooldownMonths = 6
			}
			if hasReqMinor {
				sampleErr.RequiredMinor = 50_000
			}
			if hasReqCcy {
				sampleErr.RequiredCcy = kernel.ReserveCurrency
			}

			for _, lang := range []string{"en", "ru"} {
				out := eng.FormatCommandError(lang, sampleErr)
				if strings.TrimSpace(out) == "" {
					t.Errorf("%s [%s] empty output for Detail=%q Code=%q", loc, lang, detail, code)
					continue
				}
				if (lang == "en" && out == unavailEN) || (lang == "ru" && out == unavailRU) {
					t.Errorf("%s [%s] fell back to modern.err.unavailable for Status=%q Detail=%q Code=%q", loc, lang, status, detail, code)
				}
				assertCleanPlayerError(t, lang, loc+":"+detail, out)
			}

			// Stricter contract: when Code is unset and Status is not NeedCash/AgeLocked, Detail itself
			// must resolve to a specific message in error_codes.go (not fall back to modern.err.unavailable).
			if code == "" && detail != "" && status != wire.ActionStatusNeedCash && status != wire.ActionStatusAgeLocked {
				bareErr := &sim.ActionBlockedError{Detail: detail}
				enBare := eng.FormatCommandError("en", bareErr)
				ruBare := eng.FormatCommandError("ru", bareErr)
				if enBare == unavailEN || ruBare == unavailRU {
					t.Errorf("%s Detail=%q (Status=%q) is UNMAPPED in error_codes.go (bare lookup -> modern.err.unavailable)", loc, detail, status)
				}
			}
			return true
		})
	}

	if scanned < 200 {
		t.Fatalf("expected >= 200 ActionBlockedError literals scanned in internal/sim, got %d", scanned)
	}
}
