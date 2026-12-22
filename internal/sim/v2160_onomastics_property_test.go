package sim_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/statsdb"
)

func ensureNamesHydratedSimV2160(t *testing.T) {
	t.Helper()
	if _, err := sim.NewModernEngine(216001, kernel.CadenceMonthly); err != nil {
		t.Fatalf("NewModernEngine hydrate: %v", err)
	}
}

func TestV2160Property10000FamiliesZeroCollisionsAndEraCohortShift(t *testing.T) {
	ensureNamesHydratedSimV2160(t)

	// 1. Subcommunity composite routing checks against all 7 hydrated YAML shards.
	if r := statsdb.ResolveOnomasticsRoute("IND", "", "sikh", "", 2020); r.PoolID != "indian_sikh" {
		t.Fatalf("IND+sikh routed to %q, want indian_sikh", r.PoolID)
	}
	if r := statsdb.ResolveOnomasticsRoute("CHN", "uyghur", "", "", 2020); r.PoolID != "uyghur" {
		t.Fatalf("CHN+uyghur routed to %q, want uyghur", r.PoolID)
	}
	if r := statsdb.ResolveOnomasticsRoute("TWN", "taiwan_indigenous", "", "", 2020); r.PoolID != "taiwan_indigenous" {
		t.Fatalf("TWN+indigenous routed to %q, want taiwan_indigenous", r.PoolID)
	}
	if r := statsdb.ResolveOnomasticsRoute("JPN", "ainu", "", "", 2020); r.PoolID != "ainu" {
		t.Fatalf("JPN+ainu routed to %q, want ainu", r.PoolID)
	}
	if r := statsdb.ResolveOnomasticsRoute("NGA", "yoruba", "", "modern:city:lagos", 2020); r.PoolID != "nigerian_yoruba" || r.HonorificSystem != "yoruba_twin" {
		t.Fatalf("NGA+yoruba routed to %+v", r)
	}
	if r := statsdb.ResolveOnomasticsRoute("ESP", "", "", "", 2020); r.DualSurname != statsdb.DualSurnameSpanish || !r.WifeRetains {
		t.Fatalf("ESP route mismatch: %+v", r)
	}
	if r := statsdb.ResolveOnomasticsRoute("BRA", "", "", "", 2020); r.DualSurname != statsdb.DualSurnamePortuguese {
		t.Fatalf("BRA route mismatch: %+v", r)
	}

	// 2. 10,000-family property test across 20 diverse global pools:
	// 0.0% intra-family NameGuard collisions, 0.0% Chinese bìhuì violations, 0.0% Korean syllable collisions.
	isos := []string{"USA", "RUS", "CHN", "KOR", "JPN", "ESP", "BRA", "IND", "NGA", "LTU", "GRC", "POL", "CZE", "ISL", "EGY", "IRN", "IDN", "VNM", "ETH", "MEX"}
	rng := kernel.NewRNG(216010000, 1)

	const totalFamilies = 10_000
	familyCollisions := 0
	chineseBihuiViolations := 0
	koreanSylViolations := 0

	for f := 0; f < totalFamilies; f++ {
		iso := isos[f%len(isos)]
		guard := statsdb.NewNameGuard()
		father := statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{
			ISO3: iso, Sex: "male", BirthYear: 1990,
		}, guard)
		guard.RecordPerson(father.FirstNameEN, father.FullNameEN, splitSimCSV(father.PyCSV), father.Hz, splitSimCSV(father.SylCSV), true, false)

		mother := statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{
			ISO3: iso, Sex: "female", BirthYear: 1992, Married: !father.WifeRetains,
		}, guard)
		guard.RecordPerson(mother.FirstNameEN, mother.FullNameEN, splitSimCSV(mother.PyCSV), mother.Hz, splitSimCSV(mother.SylCSV), true, false)

		seenGiven := map[string]bool{
			strings.ToLower(father.FirstNameEN): true,
			strings.ToLower(mother.FirstNameEN): true,
		}
		for c := 0; c < 3; c++ {
			sex := "male"
			if (f+c)%2 == 1 {
				sex = "female"
			}
			ch := statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{
				ISO3:               iso,
				Sex:                sex,
				BirthYear:          2022,
				SurnameEN:          father.Surname1EN,
				SurnameRU:          father.Surname1RU,
				Surname2EN:         mother.Surname1EN,
				Surname2RU:         mother.Surname1RU,
				FatherGivenEN:      father.FirstNameEN,
				FatherGivenRU:      father.FirstNameRU,
				BirthOrderInFamily: c + 1,
			}, guard)
			low := strings.ToLower(ch.FirstNameEN)
			if seenGiven[low] {
				familyCollisions++
			}
			seenGiven[low] = true
			if iso == "CHN" && ch.Hz != "" && father.Hz != "" {
				for _, r := range ch.Hz {
					if strings.ContainsRune(father.Hz, r) {
						chineseBihuiViolations++
					}
				}
			}
			if iso == "KOR" && ch.SylCSV != "" {
				_, _, surSyl := statsdb.LookupEntryTags("korean", father.Surname1EN)
				if len(surSyl) > 0 {
					for _, cs := range splitSimCSV(ch.SylCSV) {
						if strings.EqualFold(cs, surSyl[0]) {
							koreanSylViolations++
						}
					}
				}
			}
			guard.RecordPerson(ch.FirstNameEN, ch.FullNameEN, splitSimCSV(ch.PyCSV), ch.Hz, splitSimCSV(ch.SylCSV), false, true)
		}
	}

	if familyCollisions > 0 {
		t.Fatalf("expected 0 intra-family NameGuard collisions across %d families, got %d", totalFamilies, familyCollisions)
	}
	if chineseBihuiViolations > 0 {
		t.Fatalf("expected 0 Chinese bihui hanzi ascendant collisions, got %d", chineseBihuiViolations)
	}
	if koreanSylViolations > 0 {
		t.Fatalf("expected 0 Korean surname-syllable collisions, got %d", koreanSylViolations)
	}

	// 3. Era cohort distribution shift: 1960 vs 2026 in USA & RUS must show strong TVD (>= 0.20).
	for _, iso := range []string{"USA", "RUS"} {
		c1960 := make(map[string]int)
		c2026 := make(map[string]int)
		const N = 2500
		r1 := kernel.NewRNG(196001, 1)
		r2 := kernel.NewRNG(202601, 2)
		for i := 0; i < N; i++ {
			id60 := statsdb.GenerateIdentityV2160(r1, statsdb.NameGenRequest{ISO3: iso, Sex: "female", BirthYear: 1962}, nil)
			id26 := statsdb.GenerateIdentityV2160(r2, statsdb.NameGenRequest{ISO3: iso, Sex: "female", BirthYear: 2024}, nil)
			c1960[id60.FirstNameEN]++
			c2026[id26.FirstNameEN]++
		}
		allKeys := make(map[string]bool)
		for k := range c1960 {
			allKeys[k] = true
		}
		for k := range c2026 {
			allKeys[k] = true
		}
		tvd := 0.0
		for k := range allKeys {
			tvd += math.Abs(float64(c1960[k])/N - float64(c2026[k])/N)
		}
		tvd *= 0.5
		if tvd < 0.20 {
			t.Fatalf("expected strong 1960 vs 2026 era cohort shift (TVD >= 0.20) for %s, got TVD=%.3f", iso, tvd)
		}
	}

	// 4. QueryNamePool search.
	insp := statsdb.QueryNamePool("ESP", "", "", "", "female", 2024, "", 25)
	if insp.DualSurname != statsdb.DualSurnameSpanish || len(insp.GivenNames) == 0 || len(insp.Surnames) == 0 {
		t.Fatalf("unexpected ESP QueryNamePool result: %+v", insp)
	}
	_ = fmt.Sprintf("verified %d families", totalFamilies)
}

func splitSimCSV(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}
