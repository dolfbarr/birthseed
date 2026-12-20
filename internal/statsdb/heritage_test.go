package statsdb_test

import (
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

func TestEthnicity186CoverageCitiesPoolsAndInflectionV131(t *testing.T) {
	t.Parallel()

	iso3s := statsdb.AllCountryEthnicityISO3s()
	if len(iso3s) < 5 {
		t.Fatalf("expected hydrated country ethnicity tables, got %d", len(iso3s))
	}

	for _, iso := range iso3s {
		weights, ok := statsdb.CountryEthnicityWeights(iso)
		if !ok || len(weights) == 0 {
			t.Fatalf("missing ethnicity weights for %s", iso)
		}
		sum := 0
		for _, w := range weights {
			sum += w.WeightBPS
			spec, has := statsdb.LookupEthnicity(w.EthnicityID)
			if !has {
				t.Fatalf("%s references unregistered ethnicity %q", iso, w.EthnicityID)
			}
			if spec.LabelEN == "" || spec.LabelRU == "" || spec.HeritageLangID == "" || !statsdb.HasCulturePool(spec.NamingPoolID) {
				t.Fatalf("%s ethnicity %q has incomplete metadata/pool: %+v", iso, w.EthnicityID, spec)
			}
			fn, ln := statsdb.CulturePoolCounts(spec.NamingPoolID)
			if fn < 16 || fn%2 != 0 || ln < 8 {
				t.Fatalf("pool %q for %s has insufficient/unpaired names fn=%d ln=%d (want >=16 even, >=8 last)", spec.NamingPoolID, iso, fn, ln)
			}
		}
		if sum != 10000 {
			t.Fatalf("%s ethnicity weight sum %d != 10000", iso, sum)
		}
	}

	for _, cityID := range []string{
		"modern:city:lagos", "world:city:nga_kano", "modern:city:nyc", "world:city:usa_miami",
		"modern:city:berlin", "modern:city:frankfurt", "world:city:rus_kazan", "world:city:gbr_london",
	} {
		cw, ok := statsdb.CityEthnicityWeights(cityID)
		if !ok {
			t.Fatalf("missing city override %s", cityID)
		}
		sum := 0
		for _, w := range cw {
			sum += w.WeightBPS
		}
		if sum != 10000 {
			t.Fatalf("city %s sum %d != 10000", cityID, sum)
		}
	}

	// GCC citizenOnly vs resident expat pool contrast.
	citARE := statsdb.SampleBirthEthnicity("ARE", "", true, kernel.NewRNG(13110, 1))
	if citARE != "emirati_arab" {
		t.Fatalf("expected citizenOnly ARE birth to sample emirati_arab, got %q", citARE)
	}

	// Empirical divergence: Lagos Yoruba majority vs Kano Hausa majority; Miami Hispanic majority.
	yorCount := 0
	hauCount := 0
	for i := 0; i < 100; i++ {
		if statsdb.SampleBirthEthnicity("NGA", "modern:city:lagos", false, kernel.SplitRNG(13120, "lagos", kernel.EntityID(i+1), 0)) == "yoruba" {
			yorCount++
		}
		if statsdb.SampleBirthEthnicity("NGA", "world:city:nga_kano", false, kernel.SplitRNG(13120, "kano", kernel.EntityID(i+1), 0)) == "hausa_fulani" {
			hauCount++
		}
	}
	if yorCount < 40 || hauCount < 65 {
		t.Fatalf("unexpected Lagos/Kano city ethnic divergence yor=%d/100 hau=%d/100", yorCount, hauCount)
	}

	// Feminine Russian surname declension & demonyms.
	if got := statsdb.InflectSurnameRU("Иванов", "slavic_possessive", true); got != "Иванова" {
		t.Fatalf("expected Иванова, got %q", got)
	}
	if got := statsdb.InflectSurnameRU("Ковальский", "slavic_adjectival", true); got != "Ковальская" {
		t.Fatalf("expected Ковальская, got %q", got)
	}
	if got := statsdb.InflectSurnameRU("Ким", "consonant_foreign", true); got != "Ким" {
		t.Fatalf("expected Ким unchanged for female, got %q", got)
	}
	if got := statsdb.InflectSurnameRU("Шевченко", "indeclinable_all", true); got != "Шевченко" {
		t.Fatalf("expected Шевченко unchanged, got %q", got)
	}
	if _, ru := statsdb.ResolveNationalityForSex("USA", true); ru != "Американка" {
		t.Fatalf("expected Американка, got %q", ru)
	}
	if _, ru := statsdb.ResolveNationalityForSex("DEU", true); ru != "Немка" {
		t.Fatalf("expected Немка, got %q", ru)
	}
	id := statsdb.GenerateIdentityForPool(kernel.NewRNG(13130, 5), "DEU", "turkish", "female", "consonant_foreign")
	if id.Culture != "turkish" || id.NationalityRU != "Немка" || id.FullNameEN == "" {
		t.Fatalf("unexpected GenerateIdentityForPool result: %+v", id)
	}
	if en := statsdb.InflectSurnameEN("Sokolov", "slavic_possessive", true); en != "Sokolova" {
		t.Fatalf("expected Sokolova, got %q", en)
	}
	if en := statsdb.InflectSurnameEN("Kowalski", "slavic_adjectival", true); en != "Kowalska" {
		t.Fatalf("expected Kowalska, got %q", en)
	}
	isFem := true
	relID := statsdb.GenerateRelativeIdentityForPool(kernel.NewRNG(13131, 9), "RUS", "east_slavic", "Sokolov", "Соколов", "slavic_possessive", &isFem)
	if relID.LastNameEN != "Sokolova" || relID.LastNameRU != "Соколова" || relID.NationalityRU != "Россиянка" {
		t.Fatalf("unexpected relative female Slavic inflection: %+v", relID)
	}
	nonMix := statsdb.SampleNonMixedBirthEthnicity("USA", "modern:city:nyc", "anglo_euro_american", kernel.NewRNG(13132, 3))
	if nonMix == "" || nonMix == "mixed_draw" || nonMix == "anglo_euro_american" {
		t.Fatalf("expected non-mixed non-excluded NYC ethnicity, got %q", nonMix)
	}
	topDE := statsdb.TopCountryEthnicities("DEU", 4)
	if len(topDE) != 4 || topDE[0].ID != "german" {
		t.Fatalf("unexpected TopCountryEthnicities DEU: %+v", topDE)
	}
	if statsdb.LookupEthnicityDeclension("polish") != "slavic_adjectival" {
		t.Fatal("expected polish declension class slavic_adjectival")
	}

	// PT-005: Bi-directional Slavic surname de-inflection for males and multi-word surname particles.
	if got := statsdb.InflectSurnameRU("Иванова", "slavic_possessive", false); got != "Иванов" {
		t.Fatalf("expected Иванов de-inflected from Иванова, got %q", got)
	}
	if got := statsdb.InflectSurnameRU("Ковальская", "slavic_adjectival", false); got != "Ковальский" {
		t.Fatalf("expected Ковальский de-inflected from Ковальская, got %q", got)
	}
	if got := statsdb.InflectSurnameEN("Sokolova", "slavic_possessive", false); got != "Sokolov" {
		t.Fatalf("expected Sokolov de-inflected from Sokolova, got %q", got)
	}
	if got := statsdb.InflectSurnameEN("Kowalska", "slavic_adjectival", false); got != "Kowalski" {
		t.Fatalf("expected Kowalski de-inflected from Kowalska, got %q", got)
	}
	isMale := false
	sonID := statsdb.GenerateRelativeIdentityForPool(kernel.NewRNG(13135, 7), "RUS", "east_slavic", "Sokolova", "Соколова", "slavic_possessive", &isMale)
	if sonID.LastNameEN != "Sokolov" || sonID.LastNameRU != "Соколов" {
		t.Fatalf("expected male son de-inflected surname Sokolov/Соколов, got %+v", sonID)
	}
	if got := statsdb.ExtractSurname("Ludwig van Beethoven"); got != "van Beethoven" {
		t.Fatalf("expected ExtractSurname multi-word particle preserved, got %q", got)
	}
	if got := statsdb.ExtractSurname("Jan van der Meer"); got != "van der Meer" {
		t.Fatalf("expected ExtractSurname 2-word particle preserved, got %q", got)
	}

	// v0.19.2: Bi-directional -ой<->-ая and Czech -ny/-ны inflections, fixed female demonyms, and 186 neutral origins.
	if got := statsdb.InflectSurnameRU("Толстой", "slavic_adjectival", true); got != "Толстая" {
		t.Fatalf("expected Толстая, got %q", got)
	}
	if got := statsdb.InflectSurnameRU("Толстая", "slavic_adjectival", false); got != "Толстой" {
		t.Fatalf("expected Толстой de-inflected from Толстая, got %q", got)
	}
	if got := statsdb.InflectSurnameEN("Novotny", "slavic_adjectival", true); got != "Novotna" {
		t.Fatalf("expected Novotna, got %q", got)
	}
	if got := statsdb.InflectSurnameEN("Novotna", "slavic_adjectival", false); got != "Novotny" {
		t.Fatalf("expected Novotny, got %q", got)
	}
	if got := statsdb.InflectSurnameRU("Новотны", "slavic_adjectival", true); got != "Новотна" {
		t.Fatalf("expected Новотна, got %q", got)
	}
	if got := statsdb.InflectSurnameRU("Новотна", "slavic_adjectival", false); got != "Новотны" {
		t.Fatalf("expected Новотны, got %q", got)
	}
	for _, tc := range []struct{ iso, want string }{
		{"KOR", "Южнокореянка"},
		{"HUN", "Венгерка"},
		{"BRA", "Бразильянка"},
		{"LAO", "Лаотянка"},
		{"NER", "Жительница Нигера"},
		{"BRN", "Брунейка"},
	} {
		if _, got := statsdb.ResolveNationalityForSex(tc.iso, true); got != tc.want {
			t.Fatalf("ResolveNationalityForSex(%s, true) = %q, want %q", tc.iso, got, tc.want)
		}
	}
	for _, iso := range iso3s {
		_, nb := statsdb.ResolveNationalityForGender(iso, "non_binary")
		if nb == "" || (len(nb) >= 15 && nb[:15] == "Человек (") {
			t.Fatalf("expected natural neutralOriginRU for %s, got %q", iso, nb)
		}
	}
}
