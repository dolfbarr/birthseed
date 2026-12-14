package sim_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/statsdb"
	"birthseed/internal/storage"
)

func TestV081Full186CountryCultureNationalityAndCore6BirthParity(t *testing.T) {
	t.Parallel()

	countries, _, _, _ := storage.DefaultFullEarthDataset()
	if len(countries) != 186 {
		t.Fatalf("expected 186 countries, got %d", len(countries))
	}

	// 1. 186/186 cultural name pools and bilingual demonyms (zero Anglo mis-fallbacks, zero raw ISO3 demonyms).
	nonAngloSamples := map[string]bool{
		"COD": true, "SDN": true, "AFG": true, "YEM": true, "NER": true,
		"TCD": true, "SOM": true, "MMR": true, "MDG": true, "BFA": true,
		"MWI": true, "GIN": true, "PAK": true, "BGD": true, "IRN": true,
	}
	rng := kernel.NewRNG(8101, 1)
	for _, c := range countries {
		if !statsdb.HasCulture(c.ISO3) {
			t.Fatalf("country %s (%s) missing explicit isoCultureMap entry", c.ISO3, c.NameEN)
		}
		if !statsdb.HasNationality(c.ISO3) {
			t.Fatalf("country %s (%s) missing explicit nationalityByISO entry", c.ISO3, c.NameEN)
		}
		id := statsdb.GenerateIdentity(rng, c.ISO3)
		if nonAngloSamples[c.ISO3] && id.Culture == "anglo" {
			t.Fatalf("country %s fell back to anglo culture pool", c.ISO3)
		}
		if strings.Contains(id.NationalityEN, "Citizen") || strings.Contains(id.NationalityEN, c.ISO3) ||
			strings.Contains(id.NationalityRU, "Гражданин") || strings.Contains(id.NationalityRU, c.ISO3) {
			t.Fatalf("country %s printed fallback nationality: EN=%q RU=%q", c.ISO3, id.NationalityEN, id.NationalityRU)
		}
	}

	// 2. Exact AnnualBirths parity between packs/modern-2026/geography.yaml and storage.DefaultFullEarthDataset().
	eng, err := sim.NewModernEngine(8102, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	byISO := make(map[string]storage.WorldCountryRecord, len(countries))
	for _, c := range countries {
		byISO[c.ISO3] = c
	}
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](eng.State.Entities.Get(cid), eng.Components, modern.CompCountry)
		if !ok {
			continue
		}
		rec, exists := byISO[cc.ISO3]
		if !exists {
			t.Fatalf("core pack country %s missing from fullearth.go", cc.ISO3)
		}
		if cc.AnnualBirths != rec.AnnualBirths {
			t.Fatalf("core country %s AnnualBirths mismatch: geography.yaml=%d vs fullearth.go=%d", cc.ISO3, cc.AnnualBirths, rec.AnnualBirths)
		}
	}
}

func TestV081Global186BirthDistribution5000Draws(t *testing.T) {
	t.Parallel()

	countries, cities, _, _ := storage.DefaultFullEarthDataset()
	slices.SortFunc(countries, func(a, b storage.WorldCountryRecord) int {
		return strings.Compare(a.ISO3, b.ISO3)
	})

	weights := make([]uint64, len(countries))
	citiesByISO := make(map[string][]storage.WorldCityRecord, len(countries))
	for _, ci := range cities {
		citiesByISO[ci.CountryISO3] = append(citiesByISO[ci.CountryISO3], ci)
	}
	for i, c := range countries {
		weights[i] = uint64(c.AnnualBirths)
	}
	tbl, err := statsdb.NewAliasTable(weights)
	if err != nil {
		t.Fatalf("NewAliasTable: %v", err)
	}

	const N = 5000
	rng := kernel.NewRNG(20260801, 7)
	countsByISO := make(map[string]int, 186)
	europeCount := 0
	for draw := 0; draw < N; draw++ {
		c := countries[tbl.Sample(rng)]
		countsByISO[c.ISO3]++
		if storage.MatchesBirthRegion(c.ISO3, c.Region, sim.BirthRegionEurope) {
			europeCount++
		}
		// Verify city selection inside sampled country never produces synthetic placeholder cities.
		var eligible []storage.WorldCityRecord
		for _, ci := range citiesByISO[c.ISO3] {
			if !ci.IsCapital && storage.IsSyntheticCityName(c.NameEN, ci.NameEN) {
				continue
			}
			eligible = append(eligible, ci)
		}
		if len(eligible) == 0 {
			t.Fatalf("country %s has zero eligible authentic birth cities", c.ISO3)
		}
		for _, ci := range eligible {
			if storage.IsSyntheticCityName(c.NameEN, ci.NameEN) {
				t.Fatalf("synthetic city %q slipped into eligible pool for %s", ci.NameEN, c.ISO3)
			}
		}
	}

	checkShare := func(label string, count int, targetPct, tolPct float64) {
		t.Helper()
		pct := 100.0 * float64(count) / float64(N)
		if math.Abs(pct-targetPct) > tolPct {
			t.Fatalf("%s birth share = %.2f%% (%d/%d), expected %.2f%% ± %.2f%%", label, pct, count, N, targetPct, tolPct)
		}
	}
	checkShare("IND", countsByISO["IND"], 17.3, 1.8)
	checkShare("CHN", countsByISO["CHN"], 6.5, 1.3)
	checkShare("NGA", countsByISO["NGA"], 5.8, 1.2)
	checkShare("USA", countsByISO["USA"], 2.8, 1.0)
	checkShare("Europe", europeCount, 4.8, 1.2)
	if len(countsByISO) < 100 {
		t.Fatalf("expected broad global diversity across 5,000 draws, only saw %d distinct countries", len(countsByISO))
	}
}

func TestV081RegionFiltersAndQueryBirthRegions(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewModernEngine(8105, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	regions := eng.QueryBirthRegions()
	if len(regions) != 7 {
		t.Fatalf("expected 7 birth regions, got %d", len(regions))
	}
	for _, r := range regions {
		if r.CountryCount <= 0 || r.CityCount <= 0 || r.TotalBirths <= 0 || len(r.TopShares) == 0 {
			t.Fatalf("invalid birth region summary: %+v", r)
		}
	}

	countries, _, _, _ := storage.DefaultFullEarthDataset()
	regionByISO := make(map[string]string, len(countries))
	nameByISO := make(map[string]string, len(countries))
	for _, c := range countries {
		regionByISO[c.ISO3] = c.Region
		nameByISO[c.ISO3] = c.NameEN
	}

	for rIdx, filter := range sim.BirthRegionOrder() {
		for s := 0; s < 12; s++ {
			seed := uint64(9000 + rIdx*100 + s)
			opts := sim.DefaultLaunchOptions()
			opts.BirthRegion = filter
			e, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, opts)
			if err != nil {
				t.Fatalf("filter=%s seed=%d: %v", filter, seed, err)
			}
			hud := e.QueryHUD("en", "main")
			if !sim.MatchesBirthRegion(hud.CountryISO3, regionByISO[hud.CountryISO3], filter) {
				t.Fatalf("filter=%s seed=%d spawned in mismatched country %s (region=%s)",
					filter, seed, hud.CountryISO3, regionByISO[hud.CountryISO3])
			}
			if storage.IsSyntheticCityName(nameByISO[hud.CountryISO3], hud.CityName) {
				t.Fatalf("filter=%s seed=%d spawned in synthetic placeholder city %q (%s)",
					filter, seed, hud.CityName, hud.CountryISO3)
			}
		}
	}
}

func TestV081Tick0SimLODPromotionFirmsJobsAndConservationAcrossAllTraps(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		iso3        string
		cityDefID   string
		wantCityEN  string
		wantCityRU  string
		wantNatEN   string
		wantCountry string
	}{
		{"IND Bengaluru non-capital", "IND", "world:city:ind_bengaluru", "Bengaluru", "Бангалор", "Indian", "IND"},
		{"BRA Rio non-capital", "BRA", "world:city:bra_rio_de_janeiro", "Rio de Janeiro", "Рио-де-Жанейро", "Brazilian", "BRA"},
		{"PAK Karachi non-capital", "PAK", "world:city:pak_karachi", "Karachi", "Карачи", "Pakistani", "PAK"},
		{"COD Lubumbashi non-capital", "COD", "world:city:cod_lubumbashi", "Lubumbashi", "Лубумбаши", "Congolese", "COD"},
		{"RUS St Petersburg non-capital", "RUS", "world:city:rus_saint_petersburg", "Saint Petersburg", "Санкт-Петербург", "Russian", "RUS"},
		{"AFG Kabul capital", "AFG", "world:city:afg_kabul", "Kabul", "Кабул", "Afghan", "AFG"},
		{"DEU Munich unpromoted core", "DEU", "world:city:deu_munich", "Munich", "Мюнхен", "German", "DEU"},
		{"USA San Francisco unpromoted core", "USA", "world:city:usa_san_francisco", "San Francisco", "Сан-Франциско", "American", "USA"},
		{"JPN Osaka unpromoted core", "JPN", "world:city:jpn_osaka", "Osaka", "Осака", "Japanese", "JPN"},
		{"TUR Ankara unpromoted core", "TUR", "world:city:tur_ankara", "Ankara", "Анкара", "Turkish", "TUR"},
		{"NGA Abuja unpromoted core", "NGA", "world:city:nga_abuja", "Abuja", "Абуджа", "Nigerian", "NGA"},
		{"CMR Douala named", "CMR", "world:city:cmr_douala", "Douala", "Дуала", "Cameroonian", "CMR"},
	}

	for idx, tc := range cases {
		tc := tc
		idx := idx
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			eng, err := sim.NewPlayableModernEngine(uint64(8200+idx), kernel.CadenceMonthly, sim.LaunchOptions{
				Mode:                modern.LaunchModeCustomBirth,
				StartingAge:         22,
				CountryISO3:         tc.iso3,
				CityDefID:           tc.cityDefID,
				StartingCashUSD:     5_000_000,
				StartingEducation:   75,
				AutoPilotGuardrails: true,
			})
			if err != nil {
				t.Fatalf("NewPlayableModernEngine(%s): %v", tc.name, err)
			}

			// 1. Conservation at Tick 0.
			if err := eng.State.Ledger.VerifyConservation(); err != nil {
				t.Fatalf("Tick-0 conservation failed: %v", err)
			}

			// 2. Bilingual HUD city, country, and authentic nationality.
			hudEN := eng.QueryHUD("en", "main")
			hudRU := eng.QueryHUD("ru", "main")
			if hudEN.CountryISO3 != tc.wantCountry || hudEN.CityName != tc.wantCityEN || hudRU.CityName != tc.wantCityRU {
				t.Fatalf("HUD mismatch: en=(%s,%s) ru=(%s,%s), want (%s,%s/%s)",
					hudEN.CountryISO3, hudEN.CityName, hudRU.CountryISO3, hudRU.CityName,
					tc.wantCountry, tc.wantCityEN, tc.wantCityRU)
			}
			if hudEN.Nationality != tc.wantNatEN || strings.Contains(hudEN.Nationality, "Citizen") || strings.Contains(hudRU.Nationality, tc.wantCountry) {
				t.Fatalf("nationality mismatch: en=%q ru=%q want=%q", hudEN.Nationality, hudRU.Nationality, tc.wantNatEN)
			}

			// 3. All 8 sectors (incl. healthcare & legal) have an alive hiring firm in birth city at Tick 0!
			actor := eng.State.Entities.Get(eng.State.ActiveActorID)
			pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			sectorsPresent := make(map[string]bool, 8)
			for _, fid := range eng.State.Entities.ByKind(kernel.KindFirm) {
				fEnt := eng.State.Entities.Get(fid)
				if fEnt == nil || !fEnt.Alive {
					continue
				}
				fc, ok, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm)
				if ok && fc.CityID == pc.ResidenceCityID {
					sectorsPresent[fc.SectorID] = true
				}
			}
			for _, sec := range eng.Bundle.SectorList() {
				if !sectorsPresent[sec.ID] {
					t.Fatalf("city %s missing Tick-0 hiring firm for sector %q", tc.wantCityEN, sec.ID)
				}
			}

			// 4. apply_job Preview & Apply succeed immediately at Tick 0 in this city!
			rawJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{
				CareerDefID:  "retail_associate",
				TargetCityID: pc.ResidenceCityID,
				RemoteTier:   modern.RemoteOnsite,
			})
			prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob})
			if !prev.Valid {
				t.Fatalf("apply_job retail_associate invalid in %s: %s", tc.wantCityEN, prev.ErrorText)
			}
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob}); err != nil {
				t.Fatalf("apply_job failed in %s: %v", tc.wantCityEN, err)
			}

			// 5. Step 12 ticks cleanly with zero unresolved EN/RU TextRefs and exact conservation.
			for m := 0; m < 12; m++ {
				for len(eng.State.PendingInterrupts) > 0 {
					intr := eng.State.PendingInterrupts[0]
					r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
					_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
				}
				if _, err := eng.StepOneTick(); err != nil {
					t.Fatalf("StepOneTick %d in %s: %v", m, tc.wantCityEN, err)
				}
			}
			if err := eng.State.Ledger.VerifyConservation(); err != nil {
				t.Fatalf("post-12m conservation failed in %s: %v", tc.wantCityEN, err)
			}
			for _, entry := range eng.State.Chronicle {
				for _, lang := range []string{"en", "ru"} {
					if txt := eng.RenderTextRef(lang, entry.Text); txt == "" || strings.Contains(txt, "{{") || txt == entry.Text.Key {
						t.Fatalf("unresolved chronicle (%s) in %s: key=%q rendered=%q", lang, tc.wantCityEN, entry.Text.Key, txt)
					}
				}
			}
		})
	}

	t.Run("CMR random empty CityDefID picks authentic city", func(t *testing.T) {
		t.Parallel()
		eng, err := sim.NewPlayableModernEngine(8299, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:                modern.LaunchModeCustomBirth,
			StartingAge:         22,
			CountryISO3:         "CMR",
			StartingCashUSD:     5_000_000,
			StartingEducation:   75,
			AutoPilotGuardrails: true,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine(CMR random): %v", err)
		}
		hudEN := eng.QueryHUD("en", "main")
		hudRU := eng.QueryHUD("ru", "main")
		if hudEN.CityName == "" || hudRU.CityName == "" || storage.IsSyntheticCityName("Cameroon", hudEN.CityName) {
			t.Fatalf("expected authentic non-synthetic CMR city, got EN=%q RU=%q", hudEN.CityName, hudRU.CityName)
		}
	})
}

func TestV081PromoteAndRelocateToUnpromotedCoreCityAndSandboxSearch(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(8301, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         24,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     15_000_000,
		StartingEducation:   75,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Verify QueryLaunchSandboxCities returns 8 core + curated global cities when query is empty,
	// and bilingual search finds Munich & Bengaluru cleanly.
	curated := eng.QueryLaunchSandboxCities("en", "", 30)
	if len(curated) < 15 || !curated[0].Promoted {
		t.Fatalf("expected curated quick-select list starting with active core cities, got len=%d", len(curated))
	}
	munichRU := eng.QueryLaunchSandboxCities("ru", "мюнх", 10)
	if len(munichRU) == 0 || munichRU[0].CityID != "world:city:deu_munich" || munichRU[0].CityName != "Мюнхен" {
		t.Fatalf("expected Cyrillic Munich match, got %+v", munichRU)
	}
	bengaluruEN := eng.QueryLaunchSandboxCities("en", "bengaluru", 10)
	if len(bengaluruEN) == 0 || bengaluruEN[0].CityID != "world:city:ind_bengaluru" {
		t.Fatalf("expected Bengaluru match, got %+v", bengaluruEN)
	}

	// Relocate from Berlin -> unpromoted core city Munich via PromoteAndRelocate!
	raw, _ := sim.MarshalPayload(sim.PromoteAndRelocatePayload{GlobalCityID: "world:city:deu_munich"})
	prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPromoteAndRelocate, Payload: raw})
	if !prev.Valid {
		t.Fatalf("PromoteAndRelocate to Munich preview invalid: %s", prev.ErrorText)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPromoteAndRelocate, Payload: raw}); err != nil {
		t.Fatalf("PromoteAndRelocate to Munich failed: %v", err)
	}
	hudEN := eng.QueryHUD("en", "main")
	hudRU := eng.QueryHUD("ru", "main")
	if hudEN.CityName != "Munich" || hudRU.CityName != "Мюнхен" {
		t.Fatalf("expected HUD in Munich / Мюнхен after promote_and_relocate, got en=%q ru=%q", hudEN.CityName, hudRU.CityName)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed after Berlin->Munich promote_and_relocate: %v", err)
	}
}

func TestV081EdgeCasesSearchTiersPromoteCityAndBareFallback(t *testing.T) {
	t.Parallel()

	// 1. NormalizeBirthRegion wrapper and SearchGlobalCities ranking tiers + limit edge cases.
	if sim.NormalizeBirthRegion("EUROPE") != sim.BirthRegionEurope ||
		sim.NormalizeBirthRegion("") != sim.BirthRegionWholeWorld {
		t.Fatal("sim.NormalizeBirthRegion failed")
	}

	eng, err := sim.NewModernEngine(8401, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	// Empty query with default limit <= 0.
	if rows := eng.SearchGlobalCities("en", "", 0); len(rows) != 20 {
		t.Fatalf("expected default limit 20 for empty query, got %d", len(rows))
	}
	// Exact ISO3, exact city, prefix city, exact country, prefix country, substring city, substring country.
	for _, q := range []string{"deu", "berlin", "berl", "germany", "germa", "rlin", "rmany", "россия", "карачи", "мюнх"} {
		rows := eng.SearchGlobalCities("ru", q, 10)
		if len(rows) == 0 {
			t.Fatalf("expected matches for query %q", q)
		}
	}
	if small := eng.QueryLaunchSandboxCities("ru", "", 5); len(small) != 5 {
		t.Fatalf("expected limit 5 on QueryLaunchSandboxCities, got %d", len(small))
	}
	if defLim := eng.QueryLaunchSandboxCities("en", "", 0); len(defLim) < 20 {
		t.Fatalf("expected default curated rows >= 20, got %d", len(defLim))
	}

	// 2. PromoteCityToActive validation errors and idempotent re-promotion.
	if _, _, err := eng.PromoteCityToActive(""); err == nil {
		t.Fatal("expected error for empty cityDefID")
	}
	if _, _, err := eng.PromoteCityToActive("world:city:does_not_exist"); err == nil {
		t.Fatal("expected error for unknown cityDefID")
	}
	c1, ci1, err := eng.PromoteCityToActive("modern:city:berlin")
	if err != nil || c1 == 0 || ci1 == 0 {
		t.Fatalf("idempotent PromoteCityToActive(berlin) failed: c=%d ci=%d err=%v", c1, ci1, err)
	}
	c2, ci2, err := eng.PromoteCityToActive("world:city:deu_munich")
	if err != nil || c2 != c1 || ci2 == 0 {
		t.Fatalf("PromoteCityToActive(munich) failed: c=%d ci=%d err=%v", c2, ci2, err)
	}
	// Second call on Munich is idempotent.
	c3, ci3, err := eng.PromoteCityToActive("world:city:deu_munich")
	if err != nil || c3 != c2 || ci3 != ci2 {
		t.Fatalf("idempotent PromoteCityToActive(munich) mismatch: (%d,%d) vs (%d,%d) err=%v", c3, ci3, c2, ci2, err)
	}

	// 3. Bare engine fallback when SimLOD pool is absent (covers fallback paths in QueryBirthRegions, SearchGlobalCities, SpawnCharacter).
	engBare, err := sim.NewModernEngine(8402, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine bare: %v", err)
	}
	for _, pid := range engBare.State.Entities.ByKind(kernel.KindPool) {
		ent := engBare.State.Entities.Get(pid)
		if ent != nil && ent.DefID == "modern:pool:simlod" {
			ent.Alive = false
		}
	}
	if reg := engBare.QueryBirthRegions(); len(reg) != 7 || reg[0].CountryCount != 0 {
		t.Fatalf("expected empty birth regions without SimLOD pool, got %+v", reg)
	}
	if got := engBare.SearchGlobalCities("en", "berlin", 5); len(got) != 0 {
		t.Fatalf("expected nil global search without SimLOD pool, got %+v", got)
	}
	if got := engBare.QueryLaunchSandboxCities("en", "", 5); len(got) != 0 {
		t.Fatalf("expected nil launch sandbox cities without SimLOD pool, got %+v", got)
	}
	if _, _, err := engBare.PromoteCityToActive("modern:city:berlin"); err == nil {
		t.Fatal("expected error promoting city without SimLOD pool")
	}
	// Random birth & custom ISO3 fallback without SimLOD pool still spawns cleanly on active core entities.
	if _, err := engBare.SpawnCharacter(sim.DefaultLaunchOptions()); err != nil {
		t.Fatalf("bare SpawnCharacter random_birth failed: %v", err)
	}
	if _, err := engBare.SpawnCharacter(sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "DEU",
	}); err != nil {
		t.Fatalf("bare SpawnCharacter custom DEU failed: %v", err)
	}
}
