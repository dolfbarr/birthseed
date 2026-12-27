package i18n

import (
	"math"
	"testing"
)

func TestV450MutationKillsI18nTemplateAndUnits(t *testing.T) {
	t.Parallel()

	// 1. Kills template.go:115 (|| -> && on len(forms) < 2 || len(forms) > 4).
	if errs := ValidateTemplate("en", "{{pl:n:onlyone}}"); len(errs) == 0 {
		t.Fatalf("ValidateTemplate with 1 plural form must error")
	}
	if errs := ValidateTemplate("en", "{{pl:n:a|b|c|d|e}}"); len(errs) == 0 {
		t.Fatalf("ValidateTemplate with 5 plural forms must error")
	}
	if errs := ValidateTemplate("en", "{{pl:n:one|many}}"); len(errs) != 0 {
		t.Fatalf("ValidateTemplate with 2 plural forms failed: %v", errs)
	}

	// 2. Kills template.go:263 (!= -> == on entry.Gender != "" in GuessGender).
	cat := NewCatalog()
	cat.Merge("ru", map[string]Entry{
		"test.lexeme.fem": {Text: "врач", Gender: "f"},
	})
	if got := cat.GuessGender("ru", "врач", ClassGeneric, "test.lexeme.fem"); got != GenderFem {
		t.Fatalf("GuessGender with explicit ru entry.Gender=f returned %v, want GenderFem", got)
	}

	// 3. Kills template.go:319 (< -> <= on i+1 < len(tmpl) in RenderCtx).
	// A template containing a valid directive followed by a trailing lone '{' at the last byte
	// would panic with slice bounds out of range if i+1 < len(tmpl) were mutated to i+1 <= len(tmpl).
	cat.Merge("en", map[string]Entry{
		"test.trailing.brace": {Text: "hi {{.Name}} {"},
	})
	got := cat.Render("en", "test.trailing.brace", map[string]string{"Name": "Ada"}, nil)
	if got != "hi Ada {" {
		t.Fatalf("Render trailing brace = %q, want %q", got, "hi Ada {")
	}

	// 4. Kills units.go:72 (|| -> && on NaN/Inf/negative guard in FormatHeight).
	if got := FormatHeight(-15, UnitsMetric, "en"); got != "0 cm" {
		t.Fatalf("FormatHeight(-15) = %q, want %q", got, "0 cm")
	}
	if got := FormatHeight(math.NaN(), UnitsMetric, "en"); got != "0 cm" {
		t.Fatalf("FormatHeight(NaN) = %q, want %q", got, "0 cm")
	}
	if got := FormatHeight(math.Inf(1), UnitsImperial, "en"); got != `0'0"` {
		t.Fatalf("FormatHeight(+Inf) = %q, want %q", got, `0'0"`)
	}

	// 5. Kills units.go:132 (|| -> && on NaN/Inf/negative guard in FormatSpeed).
	if got := FormatSpeed(-40, UnitsMetric, "en"); got != "0 km/h" {
		t.Fatalf("FormatSpeed(-40) = %q, want %q", got, "0 km/h")
	}
	if got := FormatSpeed(math.NaN(), UnitsImperial, "en"); got != "0 mph" {
		t.Fatalf("FormatSpeed(NaN) = %q, want %q", got, "0 mph")
	}
}
