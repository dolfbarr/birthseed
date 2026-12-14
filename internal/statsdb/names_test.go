package statsdb_test

import (
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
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

func TestResolveNationalityForGender(t *testing.T) {
	t.Parallel()

	enM, ruM := statsdb.ResolveNationalityForGender("DEU", "man")
	enF, ruF := statsdb.ResolveNationalityForGender("DEU", "woman")
	enNB, ruNB := statsdb.ResolveNationalityForGender("DEU", "non_binary")
	if enM != "German" || ruM != "Немец" {
		t.Fatalf("man DEU mismatch: %q / %q", enM, ruM)
	}
	if enF != "German" || ruF != "Немка" {
		t.Fatalf("woman DEU mismatch: %q / %q", enF, ruF)
	}
	if enNB != "German" || ruNB != "Из Германии" {
		t.Fatalf("non_binary DEU mismatch: %q / %q", enNB, ruNB)
	}

	_, cypNB := statsdb.ResolveNationalityForGender("CYP", "nb")
	if cypNB != "С Кипра" {
		t.Fatalf("non_binary CYP mismatch: got %q, want %q", cypNB, "С Кипра")
	}

	// Country using "Житель X" template should yield "Из X" for non_binary.
	_, geoNB := statsdb.ResolveNationalityForGender("LUX", "non_binary")
	if geoNB == "" {
		t.Fatal("expected non-empty LUX non_binary origin")
	}

	_, tonNB := statsdb.ResolveNationalityForGender("TON", "non_binary")
	if tonNB != "С Тонга" {
		t.Fatalf("non_binary TON mismatch: got %q, want %q", tonNB, "С Тонга")
	}

	// Non-Slavic (Turkish) female relative keeps invariant surname (no -а/-ова appended to Шахин/Айдын).
	isFem := true
	trRel := statsdb.GenerateRelativeIdentity(kernel.NewRNG(55, 1), "TUR", "Sahin", "Шахин", &isFem)
	if trRel.LastNameEN != "Sahin" || trRel.LastNameRU != "Шахин" {
		t.Fatalf("Turkish female surname mutated: EN=%q RU=%q", trRel.LastNameEN, trRel.LastNameRU)
	}

	// Generic ZZZ fallback for non_binary avoids gendered Гражданин/Гражданка.
	enZZZ, ruZZZ := statsdb.ResolveNationalityForGender("ZZZ", "non_binary")
	if strings.Contains(enZZZ, "ZZZ") || ruZZZ != "Житель" {
		t.Fatalf("non_binary ZZZ mismatch: %q / %q", enZZZ, ruZZZ)
	}
}

func TestPatronymicFromFather(t *testing.T) {
	t.Parallel()

	cases := []struct {
		father string
		female bool
		want   string
	}{
		{"Иван", false, "Иванович"},
		{"Иван", true, "Ивановна"},
		{"Сергей", false, "Сергеевич"},
		{"Сергей", true, "Сергеевна"},
		{"Дмитрий", false, "Дмитриевич"},
		{"Дмитрий", true, "Дмитриевна"},
		{"Василий", false, "Васильевич"},
		{"Василий", true, "Васильевна"},
		{"Евгений", false, "Евгеньевич"},
		{"Евгений", true, "Евгеньевна"},
		{"Юрий", false, "Юрьевич"},
		{"Юрий", true, "Юрьевна"},
		{"Виталий", false, "Витальевич"},
		{"Виталий", true, "Витальевна"},
		{"Игорь", false, "Игоревич"},
		{"Игорь", true, "Игоревна"},
		{"Илья", false, "Ильич"},
		{"Илья", true, "Ильинична"},
		{"Никита", false, "Никитич"},
		{"Никита", true, "Никитична"},
		{"Пётр", false, "Петрович"},
		{"Пётр", true, "Петровна"},
		{"Лев", false, "Львович"},
		{"Лев", true, "Львовна"},
		{"Павел", false, "Павлович"},
		{"Павел", true, "Павловна"},
		{"Михаил", false, "Михайлович"},
		{"Михаил", true, "Михайловна"},
		{"John", false, ""},
		{"", true, ""},
	}
	for _, tc := range cases {
		if got := statsdb.PatronymicFromFather(tc.father, tc.female); got != tc.want {
			t.Errorf("PatronymicFromFather(%q, female=%v) = %q, want %q", tc.father, tc.female, got, tc.want)
		}
	}
}
