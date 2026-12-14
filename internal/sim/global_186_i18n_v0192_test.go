package sim_test

import (
	"strings"
	"testing"
	"unicode"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n/rumorph"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/statsdb"
	"birthseed/internal/storage"
	"birthseed/packs"
)

func TestAll186CountriesEthnicityCoverage(t *testing.T) {
	t.Parallel()

	countries, _, _, _ := storage.DefaultFullEarthDataset()
	if len(countries) != packs.ExpectedWorldDataCountries {
		t.Fatalf("expected 186 countries in dataset, got %d", len(countries))
	}

	seenPools := make(map[string]bool, 64)
	for _, c := range countries {
		if !statsdb.HasCulture(c.ISO3) {
			t.Errorf("%s missing isoCultureMap entry", c.ISO3)
		}
		if !statsdb.HasNationality(c.ISO3) {
			t.Errorf("%s missing nationalityByISO entry", c.ISO3)
		}
		weights, ok := statsdb.CountryEthnicityWeights(c.ISO3)
		if !ok || len(weights) == 0 {
			t.Fatalf("%s missing CountryEthnicityWeights", c.ISO3)
		}
		sum := 0
		for _, w := range weights {
			sum += w.WeightBPS
			spec, has := statsdb.LookupEthnicity(w.EthnicityID)
			if !has {
				t.Fatalf("%s references unregistered ethnicity %q", c.ISO3, w.EthnicityID)
			}
			if spec.NamingPoolID == "" || spec.HeritageLangID == "" || !statsdb.HasCulturePool(spec.NamingPoolID) {
				t.Fatalf("%s ethnicity %q incomplete: %+v", c.ISO3, w.EthnicityID, spec)
			}
			fn, ln := statsdb.CulturePoolCounts(spec.NamingPoolID)
			if fn < 16 || fn%2 != 0 || ln < 8 {
				t.Fatalf("pool %q for %s invalid counts: fn=%d ln=%d", spec.NamingPoolID, c.ISO3, fn, ln)
			}
			seenPools[spec.NamingPoolID] = true
		}
		if sum != modern.HeritageTotalBPS {
			t.Fatalf("%s ethnicity BPS sum=%d != %d", c.ISO3, sum, modern.HeritageTotalBPS)
		}

		femEN, femRU := statsdb.ResolveNationalityForSex(c.ISO3, true)
		if femEN == "" || femRU == "" {
			t.Fatalf("%s empty ResolveNationalityForSex(true)", c.ISO3)
		}
		_, nbRU := statsdb.ResolveNationalityForGender(c.ISO3, "non_binary")
		if nbRU == "" || strings.HasPrefix(nbRU, "Человек (") {
			t.Fatalf("%s leaked fallback non-binary origin %q", c.ISO3, nbRU)
		}
	}
	if len(seenPools) < 40 {
		t.Fatalf("expected wide utilization of expanded naming pools across 186 countries, got %d", len(seenPools))
	}

	// Verify WorldData v3 bundle produces exact 186 ethnicity country groups with zero fallback gaps.
	bundle := sim.BuildFullWorldDataBundleV3()
	snap := sim.BuildPackSyncSnapshot(bundle, bundle.SchemaDigest)
	if err := packs.CheckWithWorldData(mustEmbeddedModernPack(t), snap); err != nil {
		t.Fatalf("CheckWithWorldData failed: %v", err)
	}
}

func TestAll186CountriesReligionCoverageAndZeroStatBiasInvariant(t *testing.T) {
	t.Parallel()

	countries, cities, _, _ := storage.DefaultFullEarthDataset()
	cityExists := make(map[string]bool, len(cities))
	for _, ci := range cities {
		cityExists[ci.ID] = true
	}

	isoList := modern.AllReligionProfileISO3s()
	if len(isoList) != len(countries) {
		t.Fatalf("religion ISO count %d != dataset %d", len(isoList), len(countries))
	}
	for _, c := range countries {
		prof, ok := modern.CountryReligionProfileFor(c.ISO3)
		if !ok {
			t.Fatalf("missing religion profile for %s", c.ISO3)
		}
		sum := 0
		for _, w := range prof.Affiliations {
			sum += int(w.Bps)
		}
		if sum != modern.HeritageTotalBPS {
			t.Fatalf("%s religion BPS sum=%d != 10000", c.ISO3, sum)
		}
		relSum := int(prof.Religiosity.SecularBps) + int(prof.Religiosity.CulturalBps) + int(prof.Religiosity.ObservantBps) + int(prof.Religiosity.DevoutBps)
		if relSum != modern.HeritageTotalBPS {
			t.Fatalf("%s religiosity BPS sum=%d != 10000", c.ISO3, relSum)
		}

		// Sample across all 186 countries verifying Una never receives Observant/Devout.
		for i := 0; i < 40; i++ {
			rel, lvl := modern.SampleBirthReligion(kernel.SplitRNG(19299, "rel186", kernel.EntityID(i+1), kernel.Tick(c.TZOffset+24)), c.ISO3, "", "")
			if rel == modern.ReligionUnaffiliated && (lvl == modern.ReligiosityObservant || lvl == modern.ReligiosityDevout) {
				t.Fatalf("%s rolled invalid %s/%s", c.ISO3, rel, lvl)
			}
		}
	}

	// Verify all heritage conditionals reference registered ethnicities and sum to 10,000 BPS.
	for _, hc := range modern.AllHeritageReligionConditionals() {
		if _, ok := statsdb.LookupEthnicity(hc.EthnicityID); !ok {
			t.Fatalf("heritage conditional %s:%s references unknown ethnicity", hc.ISO3, hc.EthnicityID)
		}
		sum := 0
		for _, w := range hc.Weights {
			sum += int(w.Bps)
		}
		if sum != modern.HeritageTotalBPS {
			t.Fatalf("heritage conditional %s:%s sum=%d != 10000", hc.ISO3, hc.EthnicityID, sum)
		}
	}

	// Verify zero-stat-bias invariant: sampling religion produces zero implicit stat advantage.
	for _, cityID := range []string{
		"world:city:idn_bali_denpasar", "world:city:nga_kano", "world:city:nga_ibadan",
		"world:city:nga_abuja", "world:city:deu_stuttgart", "world:city:deu_cologne",
	} {
		if !cityExists[cityID] {
			t.Fatalf("city religion override %s missing from dataset", cityID)
		}
	}
	eng, err := sim.NewPlayableModernEngine(19208, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "DEU", CityDefID: "modern:city:berlin", StartingAge: 20,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	act := eng.State.Entities.Get(eng.State.ActiveActorID)
	eduBefore := act.BaseStats["core:stat:education"]
	healthBefore := act.BaseStats["core:stat:health"]
	rawConv, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "convert", TargetReligion: string(modern.ReligionBuddhist)})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdChangeBelief, Payload: rawConv}); err != nil {
		t.Fatalf("CmdChangeBelief convert: %v", err)
	}
	if act.BaseStats["core:stat:education"] != eduBefore || act.BaseStats["core:stat:health"] != healthBefore {
		t.Fatalf("religion change mutated baseline stats unexpectedly")
	}
}

func TestAll186CountriesTuitionQualityEduReciprocityAndFiscalCoverage(t *testing.T) {
	t.Parallel()

	countries, _, _, _ := storage.DefaultFullEarthDataset()
	b := mustEmbeddedModernPack(t)
	maxTiers := modern.All186MaxUniTierMap()
	if len(maxTiers) != packs.ExpectedWorldDataCountries {
		t.Fatalf("expected 186 MaxUniTier entries, got %d", len(maxTiers))
	}

	for _, c := range countries {
		// 1. Edu family & tuition profile.
		if fam := modern.CountryEducationRegion(c.ISO3); fam == "" || fam == modern.EduRegionGlobal {
			t.Fatalf("%s fell back to EduRegionGlobal", c.ISO3)
		}
		tp := modern.CountryTuitionProfileFor(c.ISO3)
		if tp.MaxUniTier == "" {
			t.Fatalf("%s missing tuition MaxUniTier", c.ISO3)
		}
		for _, tier := range []string{"bachelors", "masters"} {
			if dur := modern.CountryDegreeDurationMonths(c.ISO3, tier, "cs"); dur <= 0 {
				t.Fatalf("%s %s invalid duration %d", c.ISO3, tier, dur)
			}
		}

		// 2. Fiscal, pension, welfare & health.
		pen := modern.PensionPolicyForISO(c.ISO3, c.GDPPerCapitaUSD)
		if pen.WrapperKey == "" {
			t.Fatalf("%s missing PensionPolicy WrapperKey", c.ISO3)
		}
		if _, okEN := b.Catalog.Bundles["en"][pen.WrapperKey]; !okEN {
			t.Fatalf("%s missing EN locale key for pension wrapper %q", c.ISO3, pen.WrapperKey)
		}
		if wTier := modern.WelfareTierForISO(c.ISO3, c.GDPPerCapitaUSD); !modern.IsValidWelfareTier(wTier) {
			t.Fatalf("%s invalid welfare tier %q", c.ISO3, wTier)
		}
		hp := modern.HealthProfileForISO(c.ISO3, c.Region, c.GDPPerCapitaUSD, c.LifeExpectancy)
		if hp.Regime == "" || hp.OOPShare <= 0 {
			t.Fatalf("%s incomplete HealthProfile: %+v", c.ISO3, hp)
		}
		if fh, okFH := modern.ForcedHeirshipForISO(c.ISO3); !okFH || fh == "" {
			t.Fatalf("%s missing ForcedHeirship", c.ISO3)
		}

		// 3. Legal, civic, marital, conscription, identity & language profiles.
		ml := modern.MaritalLawProfileForISO(c.ISO3)
		if ml.MaritalProp == "" || ml.DivorceAccess == "" {
			t.Fatalf("%s incomplete MaritalLaw: %+v", c.ISO3, ml)
		}
		gov := modern.DeriveCountryGovernance(c.ISO3, c.Region, c.RegimeType, c.GDPPerCapitaUSD, c.InitStability/100.0)
		if gov.SentencingTier == "" {
			t.Fatalf("%s missing SentencingTier", c.ISO3)
		}
		if cv := modern.CivicProfileForISO(c.ISO3); cv.CivicTrack == "" {
			t.Fatalf("%s missing CivicTrack", c.ISO3)
		}
		if _, okCon := modern.LookupCountryConscriptionPolicy(c.ISO3); !okCon {
			t.Fatalf("%s missing ConscriptionPolicy", c.ISO3)
		}
		if _, okLaw := modern.IdentityFamilyLawFor(c.ISO3); !okLaw {
			t.Fatalf("%s missing IdentityFamilyLaw", c.ISO3)
		}
		lp := modern.CountryLanguageProfileForISO(c.ISO3)
		if len(lp.PrimaryLangs) == 0 {
			t.Fatalf("%s missing LanguageProfile", c.ISO3)
		}
	}

	// Reciprocity bloc spot checks.
	if res := modern.EvaluateLicenseReciprocity("DEU", "FRA", "medical_board_license"); !res.AutomaticRecognition || res.FeeMult != 0 {
		t.Fatalf("expected EU/EEA/CH 0%% medical reciprocity DEU<->FRA, got %+v", res)
	}
	if res := modern.EvaluateLicenseReciprocity("AUS", "NZL", "medical_board_license"); !res.AutomaticRecognition || res.FeeMult != 0 {
		t.Fatalf("expected TTMRA 0%% medical reciprocity AUS<->NZL, got %+v", res)
	}
	if res := modern.EvaluateLicenseReciprocity("AUS", "NZL", "bar_exam_license"); res.AutomaticRecognition || res.FeeMult != 0.05 || res.BlocKey != "ttmra" {
		t.Fatalf("expected TTMRA 5%% bar filing AUS<->NZL, got %+v", res)
	}
	if res := modern.EvaluateLicenseReciprocity("BRA", "ARG", "medical_board_license"); res.BlocKey != "mercosur" || res.FeeMult != 0.15 {
		t.Fatalf("expected Mercosur 15%% medical reciprocity BRA<->ARG, got %+v", res)
	}
	if mask := modern.ReciprocityBlocsMaskForISO("SGP"); mask == 0 {
		t.Fatal("expected SGP non-zero reciprocity bloc mask")
	}
	if !modern.DirectLLBJurisdiction("IND") || !modern.DirectLLBJurisdiction("GBR") {
		t.Fatal("expected IND/GBR DirectLLBJurisdiction=true")
	}
}

func TestAll186CountriesLocaleAndRumorphSanity(t *testing.T) {
	t.Parallel()

	b := mustEmbeddedModernPack(t)
	enKeys := b.Catalog.Bundles["en"]
	ruKeys := b.Catalog.Bundles["ru"]
	if len(enKeys) != len(ruKeys) {
		t.Fatalf("locale key count mismatch: EN=%d RU=%d", len(enKeys), len(ruKeys))
	}
	for k := range enKeys {
		if _, ok := ruKeys[k]; !ok {
			t.Fatalf("missing RU translation for key %q", k)
		}
	}

	m := rumorph.New()
	countries, cities, _, _ := storage.DefaultFullEarthDataset()
	for _, c := range countries {
		pre := m.Inflect(c.NameRU, rumorph.CasePre, rumorph.GenderUnknown, rumorph.ClassCountry, "iso3:"+c.ISO3, "", false)
		agreed := m.AgreePrep("в", pre, "iso3:"+c.ISO3, c.NameRU)
		if agreed == "" || (!strings.HasPrefix(agreed, "в ") && !strings.HasPrefix(agreed, "во ") && !strings.HasPrefix(agreed, "на ")) {
			t.Fatalf("invalid rumorph country output for %s (%s): %q", c.ISO3, c.NameRU, agreed)
		}
	}
	// Spot-check sample cities from every region via rumorph.
	for i := 0; i < len(cities); i += 19 {
		ci := cities[i]
		pre := m.Inflect(ci.NameRU, rumorph.CasePre, rumorph.GenderUnknown, rumorph.ClassCity, "", "", false)
		agreed := m.AgreePrep("в", pre, "", ci.NameRU)
		if agreed == "" {
			t.Fatalf("empty rumorph city output for %s (%s)", ci.ID, ci.NameRU)
		}
	}

	// Verify all 10 synthetic heritage language tags resolve cleanly in EN and pure-Cyrillic RU.
	for _, tag := range []string{"RUS_NC", "KUR", "TAM", "IND_DR", "TIB", "HAU", "YOR", "IBO", "ZAF_ZU", "ZAF_XH"} {
		key := "modern.lang.tag." + strings.ToLower(tag)
		enVal, okEN := enKeys[key]
		ruVal, okRU := ruKeys[key]
		if !okEN || !okRU || enVal.Text == "" || ruVal.Text == "" {
			t.Fatalf("missing modern.lang.tag.%s EN/RU translation", strings.ToLower(tag))
		}
		if strings.Contains(enVal.Text, tag) || strings.Contains(ruVal.Text, tag) {
			t.Fatalf("synthetic tag %s leaked raw slug: EN=%q RU=%q", tag, enVal.Text, ruVal.Text)
		}
		for _, r := range ruVal.Text {
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
				t.Fatalf("RU translation for %s contains ASCII Latin %q: %q", key, string(r), ruVal.Text)
			}
			_ = unicode.IsLetter(r)
		}
	}
}

func mustEmbeddedModernPack(t *testing.T) *packs.LoadedBundle {
	t.Helper()
	b, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	return b
}
