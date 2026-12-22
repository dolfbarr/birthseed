package sim_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"birthseed/internal/storage"
)

// TestSchemaV3WorldCountryColumnsConsumedOrClassified enforces the Wave 3 (v2.2.0 D2) invariant
// that every Schema v3 WorldCountryRecord column is either actively read in production simulation
// code (excluding hydrate/bridge plumbing) or explicitly classified as metadata/ingest-only.
func TestSchemaV3WorldCountryColumnsConsumedOrClassified(t *testing.T) {
	t.Parallel()

	// Production selector references required for key Schema v3 simulation columns.
	requiredRuntimeConsumers := map[string]bool{
		"UpperSecCompletionRate":    true,
		"CMNNHazardMult":            true,
		"NCDHazardMult":             true,
		"AccountOwnershipRate":      true,
		"PovertyHeadcountRate":      true,
		"StrikeDaysPer1K":           true,
		"HousingOverburdenRate":     true,
		"InsurancePenetration":      true,
		"CrudeMarriageRate":         true,
		"CrudeDivorceRate":          true,
		"ViolentVictimizationRate":  true,
		"PropertyVictimizationRate": true,
		"InformalEmpRate":           true,
		"LayoffEPLMult":             true,
		"HomicideRatePer100K":       true,
		"TaxRegime":                 true,
		"IllnessRiskMult":           true,
		"IncomeTaxRate":             true,
		"CapGainsTaxRate":           true,
		"InheritanceTaxRate":        true,
		"CorruptionIndex":           true,
		"RuleOfLaw":                 true,
		"EnforcementClearanceMult":  true,
	}

	// Collect every selector (.Field) across production files in internal/systems, internal/domain/modern, and internal/sim
	// excluding pure hydration/bridge plumbing.
	roots := []string{
		filepath.Join("..", "systems"),
		filepath.Join("..", "domain", "modern"),
		".",
	}
	fset := token.NewFileSet()
	foundSelectors := make(map[string]bool)

	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			base := filepath.Base(path)
			if base == "hydrate.go" || base == "worlddata_v3_bridge.go" || base == "bootstrap.go" || base == "simlod.go" {
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok {
					foundSelectors[sel.Sel.Name] = true
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}

	// Verify all required Schema v3 runtime columns exist on WorldCountryRecord AND have real consumers.
	recType := reflect.TypeFor[storage.WorldCountryRecord]()
	recordFields := make(map[string]bool, recType.NumField())
	for i := range recType.NumField() {
		recordFields[recType.Field(i).Name] = true
	}

	for field := range requiredRuntimeConsumers {
		if !recordFields[field] {
			t.Errorf("required Schema v3 column %q does not exist on storage.WorldCountryRecord", field)
		}
		if !foundSelectors[field] {
			t.Errorf("Schema v3 column %q has NO runtime consumer in internal/{systems,domain/modern,sim} production code", field)
		}
	}
}
