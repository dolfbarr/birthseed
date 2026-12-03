package statsdb_test

import (
	"strings"
	"testing"

	"worldline/internal/kernel"
	"worldline/internal/statsdb"
)

func TestGenerateIdentityDeterminismAndCulturalCoverage(t *testing.T) {
	t.Parallel()

	isos := []string{"DEU", "USA", "JPN", "NGA", "TUR", "SGP", "SRB", "RUS", "FRA", "BRA", "IND", "ARE", "SWE", "ITA", "KOR", "KEN", "ZZZ", ""}
	for _, iso := range isos {
		r1 := kernel.NewRNG(42, 1)
		r2 := kernel.NewRNG(42, 1)
		id1 := statsdb.GenerateIdentity(r1, iso)
		id2 := statsdb.GenerateIdentity(r2, iso)
		if id1 != id2 {
			t.Fatalf("non-deterministic identity for %q: %+v vs %+v", iso, id1, id2)
		}
		if !strings.Contains(id1.FullNameEN, " ") || !strings.Contains(id1.FullNameRU, " ") {
			t.Fatalf("expected First + Last name for %q, got EN=%q RU=%q", iso, id1.FullNameEN, id1.FullNameRU)
		}
		if id1.NationalityEN == "" || id1.NationalityRU == "" {
			t.Fatalf("missing nationality for %q: %+v", iso, id1)
		}
	}
}
