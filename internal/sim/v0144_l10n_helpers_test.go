package sim

import (
	"errors"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestV0144SimL10nHelpersAndCoverageBranches(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(14499, kernel.CadenceMonthly, LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 2_000_000, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	if cmds := eng.RegisteredCommands(); len(cmds) == 0 {
		t.Fatal("expected non-empty RegisteredCommands")
	}
	var nilEng *Engine
	if cmds := nilEng.RegisteredCommands(); cmds != nil {
		t.Fatalf("expected nil RegisteredCommands on nil engine, got %v", cmds)
	}
	if note := eng.RenderAutopilotPausedNote("ru", "modern.autopilot.pause.crisis"); note == "" || strings.Contains(note, "[missing:") {
		t.Fatalf("expected valid RU RenderAutopilotPausedNote, got %q", note)
	}
	if empty := nilEng.RenderAutopilotPausedNote("en", "modern.autopilot.pause.crisis"); empty != "" {
		t.Fatalf("expected empty note on nil engine, got %q", empty)
	}

	if currencies := AllDisplayCurrencies(); len(currencies) < 8 {
		t.Fatalf("expected >= 8 display currencies, got %d", len(currencies))
	}

	blocked := &ActionBlockedError{Detail: "test_detail"}
	if !errors.Is(blocked, ErrInvalidCommand) || blocked.Error() == "" {
		t.Fatalf("expected ActionBlockedError to unwrap to ErrInvalidCommand: err=%v unwrap=%v", blocked.Error(), blocked.Unwrap())
	}

	// Cover all item tag labels in EN & RU.
	itemTags := []string{
		"drivers_license", "property_insured", "term_life_insured", "basic_insured",
		"insured", "retained_counsel", "home_cooking", "grid_resilient",
		"climate_controlled", "ergonomic_setup", "connected_mobile", "active_commute",
		"remote_ready", "pro_gear", "vehicle", "ev_drivetrain", "executive_polish",
		"status", "leadership", "fitness_gear", "arts_gear", "maker_gear", "transit_pass", "custom_tag",
	}
	for _, tag := range itemTags {
		if got := formatItemTagLabel(tag, false); got == "" {
			t.Fatalf("formatItemTagLabel(%q, en) returned empty", tag)
		}
		if got := formatItemTagLabel(tag, true); got == "" {
			t.Fatalf("formatItemTagLabel(%q, ru) returned empty", tag)
		}
	}

	// Cover debt kinds in EN & RU.
	for _, kind := range []string{"mortgage", "student_loan_gov", "personal_loan", "business_loan", "debt", "credit_line"} {
		for _, lang := range []string{"en", "ru"} {
			if got := debtKindLabel(lang, kind); got == "" {
				t.Fatalf("debtKindLabel(%q, %q) returned empty", lang, kind)
			}
		}
	}

	// Cover store aisle order and life stage keys.
	for i, aisle := range []string{"tech_office", "mobility", "home_appliances", "personal_luxury", "hobby_fitness", "ultra_luxury", "other"} {
		if got := storeAisleOrder(aisle); got != i {
			t.Fatalf("storeAisleOrder(%q) = %d, want %d", aisle, got, i)
		}
	}
	for _, age := range []int{2, 8, 15, 35, 65} {
		if got := lifeStageKey(age); got == "" {
			t.Fatalf("lifeStageKey(%d) returned empty", age)
		}
	}

	// Cover hobby career gate reason translations in EN & RU.
	reasons := []string{
		"age < 17",
		"pro athlete rookie window closes at age 26",
		"mobility impairment blocks active pro athlete career",
		"requires sports hobby skill >= 78",
		"requires prior pro athlete standing, sports skill >= 78, and physical eligibility",
		"requires age 18+",
		"requires former pro athlete history or elite youth squad + Bachelor's degree",
		"requires Pro Starter+ career or 5y coaching experience",
		"requires senior coaching record, Reputation >= 55, and Charisma >= 12",
		"requires age 18+ and arts hobby skill >= 72",
		"requires arts skill >= 72 and 1+ published work",
		"requires arts skill >= 72 and 2+ published works",
		"requires arts skill >= 72, 4+ published works, and Reputation >= 65",
		"requires age 18+ and chess skill >= 78",
		"requires chess skill >= 86",
		"requires chess skill >= 94 and competition medal",
		"requires custom condition",
		"unhandled_gate",
	}
	for _, reason := range reasons {
		if got := localizeHobbyCareerGateReason(reason, false); got == "" {
			t.Fatalf("localizeHobbyCareerGateReason(%q, en) returned empty", reason)
		}
		if got := localizeHobbyCareerGateReason(reason, true); got == "" {
			t.Fatalf("localizeHobbyCareerGateReason(%q, ru) returned empty", reason)
		}
	}

	// Cover classifyCommandError branches in EN & RU.
	if st, badge, _ := eng.classifyCommandError("ru", nil); st == "" || badge == "" {
		t.Fatal("expected ready status on nil error in ru")
	}
	errMsgs := []string{
		"sandbox mode only",
		"available for ages 12-17",
		"outside parenting range",
		"age >= 55",
		"age 17+",
		"age 8+",
		"age 18+",
		"insufficient funds",
		"cooldown active",
		"interview already in progress",
		"already hold license",
		"credit score below 580",
		"exceeds 45% DTI",
		"requires degree",
		"requires regulated faculty",
		"requires license",
		"retired character cannot",
		"active bankruptcy window",
		"requires a living spouse",
		"marry_requires_partner",
		"marry_requires_engagement",
		"already_in_exclusive_relationship",
		"aromantic_dating_blocked",
		"not currently employed",
		"no holdings in market",
		"no eligible granted patent",
		"academic publishing requires",
		"patent filing requires",
		"generic error",
	}
	for _, msg := range errMsgs {
		for _, lang := range []string{"en", "ru"} {
			st, badge, _ := eng.classifyCommandError(lang, errors.New(msg))
			if st == "" || badge == "" {
				t.Fatalf("classifyCommandError(%q, %q) returned empty status/badge", lang, msg)
			}
		}
	}
}
