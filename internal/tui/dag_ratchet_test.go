package tui

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTUIDomainModernImportRatchet(t *testing.T) {
	t.Parallel()

	// Frozen Wave 1 allowlist of internal/tui non-test files importing internal/domain/modern.
	// Wave 2 (v1.0.8) migrates UI views/modals to wire DTOs and removes this file once count reaches 0.
	frozenDomainModernAllowlist := []string{
		"autopilot_modal.go",
		"credit_modal.go",
		"crime_modal.go",
		"dating_modal.go",
		"desk.go",
		"drawer.go",
		"education_modal.go",
		"estate_modal.go",
		"family_plan_modal.go",
		"housing_modal.go",
		"hud.go",
		"identity_modal.go",
		"items_view.go",
		"job_search_modal.go",
		"journal_graph.go",
		"modal_stack.go",
		"modals.go",
		"model.go",
		"mortgage_modal.go",
		"preview_options.go",
		"settings_modal.go",
		"travel_wedding_modal.go",
		"view_cache.go",
		"views_v01b.go",
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir(.): %v", err)
	}

	fset := token.NewFileSet()
	var gotDomainModern []string
	var gotStorage []string

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		name := entry.Name()
		f, parseErr := parser.ParseFile(fset, filepath.Clean(name), nil, parser.ImportsOnly)
		if parseErr != nil {
			t.Fatalf("parse imports of %s: %v", name, parseErr)
		}
		isTest := strings.HasSuffix(name, "_test.go")
		for _, imp := range f.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)
			if importPath == "birthseed/internal/storage" {
				gotStorage = append(gotStorage, name)
			}
			if !isTest && importPath == "birthseed/internal/domain/modern" {
				gotDomainModern = append(gotDomainModern, name)
			}
		}
	}

	if len(gotStorage) > 0 {
		t.Fatalf("internal/tui must not import birthseed/internal/storage (found in: %v)", gotStorage)
	}

	slices.Sort(gotDomainModern)
	if !slices.Equal(gotDomainModern, frozenDomainModernAllowlist) {
		t.Fatalf("internal/tui non-test imports of birthseed/internal/domain/modern drifted from Wave 1 ratchet.\n got (%d): %v\nwant (%d): %v",
			len(gotDomainModern), gotDomainModern, len(frozenDomainModernAllowlist), frozenDomainModernAllowlist)
	}
}
