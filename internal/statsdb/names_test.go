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

	if got := statsdb.ExtractSurname("Alex Rivera"); got != "Rivera" {
		t.Fatalf("expected surname Rivera, got %q", got)
	}
	if got := statsdb.ExtractSurname("SingleName"); got != "SingleName" {
		t.Fatalf("expected SingleName fallback, got %q", got)
	}
	isFemale := true
	isMale := false
	mom := statsdb.GenerateRelativeIdentity(kernel.NewRNG(7, 1), "DEU", "Weber", "Вебер", &isFemale)
	dad := statsdb.GenerateRelativeIdentity(kernel.NewRNG(7, 1), "DEU", "Weber", "Вебер", &isMale)
	sib := statsdb.GenerateRelativeIdentity(kernel.NewRNG(7, 2), "ZZZ", "", "", nil)
	if mom.LastNameEN != "Weber" || mom.LastNameRU != "Вебер" || dad.LastNameEN != "Weber" || mom.FirstNameEN == dad.FirstNameEN {
		t.Fatalf("unexpected relative identities: mom=%+v dad=%+v", mom, dad)
	}
	if sib.LastNameEN == "" || sib.LastNameRU == "" || sib.NationalityEN == "" {
		t.Fatalf("expected fallback relative identity populated, got %+v", sib)
	}
	unknownEmpty := statsdb.GenerateRelativeIdentity(kernel.NewRNG(9, 1), "", "", "", nil)
	if unknownEmpty.NationalityEN != "Citizen" {
		t.Fatalf("expected Citizen fallback for empty ISO, got %q", unknownEmpty.NationalityEN)
	}
	unknownISO := statsdb.GenerateIdentity(kernel.NewRNG(11, 1), "ZZZ")
	if strings.Contains(unknownISO.NationalityEN, "ZZZ") || strings.Contains(unknownISO.NationalityRU, "ZZZ") {
		t.Fatalf("fallback nationality leaked raw ISO3 code: %+v", unknownISO)
	}
	// Verify newly added non-Anglo culture pools and explicit nationality coverage.
	for _, tc := range []struct {
		iso       string
		wantCult  string
		wantNatEN string
		wantNatRU string
	}{
		{"COD", "central_african", "Congolese", "Конголезец"},
		{"PAK", "south_asian_muslim", "Pakistani", "Пакистанец"},
		{"BGD", "south_asian_muslim", "Bangladeshi", "Бангладешец"},
		{"AFG", "persian", "Afghan", "Афганец"},
		{"IRN", "persian", "Iranian", "Иранец"},
		{"YEM", "mena", "Yemeni", "Йеменец"},
		{"SDN", "mena", "Sudanese", "Суданец"},
		{"GRC", "greek", "Greek", "Грек"},
		{"GEO", "caucasus", "Georgian", "Грузин"},
		{"FJI", "pacific", "Fijian", "Фиджиец"},
	} {
		if !statsdb.HasCulture(tc.iso) || !statsdb.HasNationality(tc.iso) {
			t.Fatalf("expected explicit culture & nationality for %s", tc.iso)
		}
		got := statsdb.GenerateIdentity(kernel.NewRNG(17, 1), tc.iso)
		if got.Culture != tc.wantCult || got.NationalityEN != tc.wantNatEN || got.NationalityRU != tc.wantNatRU {
			t.Fatalf("%s identity mismatch: got %+v, want culture=%s nat=%s/%s", tc.iso, got, tc.wantCult, tc.wantNatEN, tc.wantNatRU)
		}
	}

	// Verify sex-aware GenerateIdentityForSex produces valid deterministic names across genders and fallback ISO.
	for _, sex := range []string{"male", "female", "non_binary", ""} {
		a := statsdb.GenerateIdentityForSex(kernel.NewRNG(99, 3), "RUS", sex)
		b := statsdb.GenerateIdentityForSex(kernel.NewRNG(99, 3), "RUS", sex)
		if a != b || a.FullNameEN == "" || a.FullNameRU == "" {
			t.Fatalf("unexpected sex-aware identity for %q: %+v vs %+v", sex, a, b)
		}
	}
	fallbackSex := statsdb.GenerateIdentityForSex(kernel.NewRNG(101, 2), "ZZZ", "female")
	if fallbackSex.FullNameEN == "" || strings.Contains(fallbackSex.NationalityEN, "ZZZ") {
		t.Fatalf("unexpected ZZZ female fallback: %+v", fallbackSex)
	}
}
