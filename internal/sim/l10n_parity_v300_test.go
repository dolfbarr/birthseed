package sim_test

import (
	"strings"
	"testing"
	"unicode"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func hasCyrillic(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Cyrillic, r) {
			return true
		}
	}
	return false
}

func hasLatinLetter(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Latin, r) {
			return true
		}
	}
	return false
}

// TestCommandCatalogFullRUParity (UP-61 Gate 1) verifies that every registered command,
// category, and every field in WireCommandCatalogLocalized("ru") has localized RU copy
// with zero [missing:] placeholders and zero English Title Case fallbacks.
func TestCommandCatalogFullRUParity(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(30061, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	enCat := eng.WireCommandCatalogLocalized("en")
	ruCat := eng.WireCommandCatalogLocalized("ru")
	if len(ruCat.Commands) == 0 {
		t.Fatal("WireCommandCatalogLocalized(ru) returned zero commands")
	}

	enByType := make(map[string]int, len(enCat.Commands))
	for i, c := range enCat.Commands {
		enByType[c.Type] = i
	}

	var issues []string
	for _, c := range ruCat.Commands {
		if strings.Contains(c.Title, "[missing:") || !hasCyrillic(c.Title) {
			issues = append(issues, "command "+c.Type+" title not localized in RU: "+c.Title)
		}
		if c.CategoryLabel != "" && (strings.Contains(c.CategoryLabel, "[missing:") || !hasCyrillic(c.CategoryLabel)) {
			issues = append(issues, "command "+c.Type+" category_label not localized in RU: "+c.CategoryLabel)
		}
		enIdx, ok := enByType[c.Type]
		for fi, f := range c.Fields {
			if strings.Contains(f.Title, "[missing:") || !hasCyrillic(f.Title) {
				issues = append(issues, "command "+c.Type+" field "+f.Name+" title not localized in RU: "+f.Title)
			}
			if ok && fi < len(enCat.Commands[enIdx].Fields) && f.Title == enCat.Commands[enIdx].Fields[fi].Title {
				issues = append(issues, "command "+c.Type+" field "+f.Name+" RU title equals EN fallback: "+f.Title)
			}
		}
	}

	if len(issues) > 0 {
		t.Fatalf("TestCommandCatalogFullRUParity failed (%d issue(s)):\n- %s", len(issues), strings.Join(issues, "\n- "))
	}
}

// TestWireLaunchCatalogAndReflectionRU (UP-61 Gate 1) verifies RU localization across
// launch catalog options, reflection/cohort peers/NGOs/biography prompt/plain summary,
// elder care raw enum + localized label, and challenge summary.
func TestWireLaunchCatalogAndReflectionRU(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(30062, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 35, CountryISO3: "USA", CityDefID: "modern:city:new_york",
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. Launch catalog: zero [missing:], all bio_sex/orientation/background/family options localized.
	lc := eng.WireLaunchCatalog("ru", "", 50)
	checkOpts := func(group string, opts []sim.LaunchEnumOptionDTO) {
		if len(opts) == 0 {
			t.Errorf("launch catalog %s is empty", group)
			return
		}
		for _, opt := range opts {
			if strings.Contains(opt.Label, "[missing:") {
				t.Errorf("launch catalog %s[%q] contains [missing:]: %q", group, opt.ID, opt.Label)
			}
			if !hasCyrillic(opt.Label) {
				t.Errorf("launch catalog %s[%q] not localized in RU: %q", group, opt.ID, opt.Label)
			}
		}
	}
	checkOpts("BiologicalSexes", lc.BiologicalSexes)
	checkOpts("Genders", lc.Genders)
	checkOpts("RomanticOrientations", lc.RomanticOrientations)
	checkOpts("FamilyClasses", lc.FamilyClasses)
	checkOpts("QuickStarts", lc.QuickStarts)
	checkOpts("BirthEras", lc.BirthEras)
	checkOpts("FamilyStructures", lc.FamilyStructures)
	checkOpts("MultipleBirthModes", lc.MultipleBirthModes)
	checkOpts("BirthRegistrationModes", lc.BirthRegistrationModes)
	checkOpts("Religions", lc.Religions)
	checkOpts("Religiosities", lc.Religiosities)
	checkOpts("SocialStrata", lc.SocialStrata)
	checkOpts("TraditionalLivelihoods", lc.TraditionalLivelihoods)

	// 2. Reflection view: localized metrics, Cyrillic cohort peers, localized NGOs, biography prompt & plain summary.
	rf := eng.QueryLifeReflection("ru")
	if len(rf.Metrics) == 0 {
		t.Fatal("QueryLifeReflection(ru) returned zero metrics")
	}
	for _, m := range rf.Metrics {
		if strings.Contains(m.SourceNote, "[missing:") || !hasCyrillic(m.SourceNote) {
			t.Errorf("reflection metric %s SourceNote not localized in RU: %q", m.ID, m.SourceNote)
		}
		if strings.Contains(m.BenchmarkText, "[missing:") || (hasLatinLetter(m.BenchmarkText) && !hasCyrillic(m.BenchmarkText)) {
			t.Errorf("reflection metric %s BenchmarkText not localized in RU: %q", m.ID, m.BenchmarkText)
		}
		if strings.Contains(m.DeltaText, "[missing:") || (hasLatinLetter(m.DeltaText) && !hasCyrillic(m.DeltaText)) {
			t.Errorf("reflection metric %s DeltaText not localized in RU: %q", m.ID, m.DeltaText)
		}
	}
	for _, cp := range rf.CohortPeers {
		if !hasCyrillic(cp.Name) {
			t.Errorf("cohort peer %s name not Cyrillic in RU: %q", cp.ID, cp.Name)
		}
		if !hasCyrillic(cp.CountryName) {
			t.Errorf("cohort peer %s country not localized in RU: %q", cp.ID, cp.CountryName)
		}
	}
	for _, ngo := range rf.HumanitarianNGOs {
		if !hasCyrillic(ngo.Name) {
			t.Errorf("NGO %s name not localized in RU: %q", ngo.ID, ngo.Name)
		}
	}
	bioPrompt := eng.BuildBiographyPrompt("ru")
	if strings.Contains(bioPrompt, "[missing:") || !hasCyrillic(bioPrompt) || strings.Contains(bioPrompt, "Write a rich") {
		t.Errorf("BuildBiographyPrompt(ru) leaked English or missing key: %q", bioPrompt[:min(len(bioPrompt), 180)])
	}
	plainSum := eng.BuildPlainTextLifeSummary("ru")
	if strings.Contains(plainSum, "[missing:") || !hasCyrillic(plainSum) || strings.Contains(plainSum, "BIRTHSEED LIFE SUMMARY") {
		t.Errorf("BuildPlainTextLifeSummary(ru) leaked English or missing key: %q", plainSum[:min(len(plainSum), 180)])
	}

	// 3. Elder care wire payload: raw enum ID in self_care_mode + localized self_care_mode_text.
	ecWire, err := eng.WireQueryGenericView("ru", "query.elder_care", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.elder_care): %v", err)
	}
	scMode, _ := ecWire.Meta["self_care_mode"].(string)
	scText, _ := ecWire.Meta["self_care_mode_text"].(string)
	if scMode == "" || hasCyrillic(scMode) {
		t.Errorf("query.elder_care self_care_mode should be raw enum ID, got %q", scMode)
	}
	if !hasCyrillic(scText) {
		t.Errorf("query.elder_care self_care_mode_text should be localized RU, got %q", scText)
	}

	// 4. Challenge summary in RU.
	spec := sim.WeeklyChallengeSpec(2026, 12, "v300")
	sumRU := eng.SummarizeChallenge("ru", spec)
	if strings.Contains(sumRU.Title, "[missing:") || !hasCyrillic(sumRU.Title) || strings.Contains(sumRU.Title, "Weekly Challenge") {
		t.Errorf("SummarizeChallenge(ru) title not localized: %q", sumRU.Title)
	}

	// 5. Currency display label for "local" and known currency codes.
	locLbl := eng.DisplayCurrencyLabel("ru", "local")
	if !hasCyrillic(locLbl) {
		t.Errorf("DisplayCurrencyLabel(ru, local) not localized: %q", locLbl)
	}
	usdLbl := eng.DisplayCurrencyLabel("ru", "USD")
	if !hasCyrillic(usdLbl) {
		t.Errorf("DisplayCurrencyLabel(ru, USD) not localized: %q", usdLbl)
	}
}
