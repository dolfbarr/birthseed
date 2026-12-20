package packs

import (
	"fmt"
	"strings"

	"birthseed/internal/domain/modern"
)

func checkScenariosWithLangs(b *LoadedBundle, reqLangs []string) []string {
	var errs []string
	for _, sc := range b.ScenarioList() {
		if strings.TrimSpace(sc.ID) == "" {
			errs = append(errs, "scenario missing id")
			continue
		}
		if !modern.IsValidScenarioDifficulty(sc.Difficulty) {
			errs = append(errs, fmt.Sprintf("scenario %q invalid difficulty %q", sc.ID, sc.Difficulty))
		}
		if !modern.IsValidScenarioCategory(sc.Category) {
			errs = append(errs, fmt.Sprintf("scenario %q invalid category %q", sc.ID, sc.Category))
		}
		if sc.Start.StartingAge < 0 || sc.Start.StartingAge > 80 {
			errs = append(errs, fmt.Sprintf("scenario %q starting_age %d out of [0,80]", sc.ID, sc.Start.StartingAge))
		}
		if sc.Start.StartingCashUSD < 0 {
			errs = append(errs, fmt.Sprintf("scenario %q starting_cash_usd %d < 0", sc.ID, sc.Start.StartingCashUSD))
		}
		if !modern.IsValidQuickStartPreset(sc.Start.QuickStartPreset) {
			errs = append(errs, fmt.Sprintf("scenario %q invalid quick_start_preset %q", sc.ID, sc.Start.QuickStartPreset))
		}
		if !modern.IsValidMacroShockKind(sc.Start.InitialMacroShock) {
			errs = append(errs, fmt.Sprintf("scenario %q invalid initial_macro_shock %q", sc.ID, sc.Start.InitialMacroShock))
		}
		if sc.Start.StorytellerPreset != "" {
			switch strings.ToLower(strings.TrimSpace(sc.Start.StorytellerPreset)) {
			case "calm", "balanced", "intense":
			default:
				errs = append(errs, fmt.Sprintf("scenario %q invalid storyteller_preset %q", sc.ID, sc.Start.StorytellerPreset))
			}
		}
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "scenario", sc.ID, sc.TitleKey)...)
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "scenario", sc.ID, sc.SummaryKey)...)

		reqCount := 0
		objSeen := make(map[string]bool, len(sc.Objectives))
		for _, obj := range sc.Objectives {
			if obj.ID == "" {
				errs = append(errs, fmt.Sprintf("scenario %q objective missing id", sc.ID))
				continue
			}
			if objSeen[obj.ID] {
				errs = append(errs, fmt.Sprintf("scenario %q duplicate objective id %q", sc.ID, obj.ID))
			}
			objSeen[obj.ID] = true
			if !modern.IsValidScenarioObjectiveKind(obj.Kind) {
				errs = append(errs, fmt.Sprintf("scenario %q objective %q invalid kind %q", sc.ID, obj.ID, obj.Kind))
			}
			if !modern.IsValidScenarioMedal(obj.MedalTier) {
				errs = append(errs, fmt.Sprintf("scenario %q objective %q invalid medal_tier %q", sc.ID, obj.ID, obj.MedalTier))
			}
			if obj.Required {
				reqCount++
			}
			errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "scenario_objective", sc.ID+"."+obj.ID, obj.LabelKey)...)
		}
		if reqCount == 0 {
			errs = append(errs, fmt.Sprintf("scenario %q must define at least 1 required objective", sc.ID))
		}

		failSeen := make(map[string]bool, len(sc.FailRules))
		for _, fr := range sc.FailRules {
			if fr.ID == "" {
				errs = append(errs, fmt.Sprintf("scenario %q fail_rule missing id", sc.ID))
				continue
			}
			if failSeen[fr.ID] {
				errs = append(errs, fmt.Sprintf("scenario %q duplicate fail_rule id %q", sc.ID, fr.ID))
			}
			failSeen[fr.ID] = true
			if !modern.IsValidScenarioFailRuleKind(fr.Kind) {
				errs = append(errs, fmt.Sprintf("scenario %q fail_rule %q invalid kind %q", sc.ID, fr.ID, fr.Kind))
			}
			errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "scenario_fail_rule", sc.ID+"."+fr.ID, fr.LabelKey)...)
		}
	}
	return errs
}
