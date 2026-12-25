package sim_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

var (
	snakeCaseIdentRe = regexp.MustCompile(`\b[a-z][a-z0-9]*_[a-z0-9_]+\b`)
	ruEnglishLeakRe  = regexp.MustCompile(`\b[A-Za-z]{4,}\s+[A-Za-z]{3,}\b`)
)

func assertCleanPlayerError(t *testing.T, lang, ctxLabel, msg string) {
	t.Helper()
	if strings.TrimSpace(msg) == "" {
		return
	}
	if strings.Contains(msg, "sim:") {
		t.Errorf("[%s/%s] raw sim: prefix leaked: %q", lang, ctxLabel, msg)
	}
	if strings.Contains(msg, `""`) {
		t.Errorf("[%s/%s] empty %%q quotes leaked: %q", lang, ctxLabel, msg)
	}
	if strings.Contains(msg, "[missing:") {
		t.Errorf("[%s/%s] unresolved locale marker leaked: %q", lang, ctxLabel, msg)
	}
	if m := snakeCaseIdentRe.FindString(msg); m != "" {
		t.Errorf("[%s/%s] raw snake_case identifier %q leaked in: %q", lang, ctxLabel, m, msg)
	}
	if lang == "ru" {
		if m := ruEnglishLeakRe.FindString(msg); m != "" {
			// Allow well-known proper nouns / acronyms that legitimately appear in Russian financial copy.
			low := strings.ToLower(m)
			if !strings.Contains(low, "family office") && !strings.Contains(low, "green card") {
				t.Errorf("[ru/%s] raw English prose %q leaked in Russian error: %q", ctxLabel, m, msg)
			}
		}
	}
}

func TestUP71ErrorContractRuntimePreviewSweepENAndRU(t *testing.T) {
	t.Parallel()

	scenarios := []struct {
		name string
		age  int
		cash kernel.Amount
	}{
		{name: "child_age_8", age: 8, cash: 0},
		{name: "adult_age_28_broke", age: 28, cash: 0},
		{name: "adult_age_28_funded", age: 28, cash: 1_000_000},
	}

	for _, sc := range scenarios {
		opts := sim.DefaultLaunchOptions()
		opts.Mode = modern.LaunchModeCustomBirth
		opts.CountryISO3 = "USA"
		opts.StartingAge = sc.age
		opts.StartingCashUSD = sc.cash

		eng, err := sim.NewPlayableModernEngine(71001+uint64(sc.age), kernel.CadenceMonthly, opts)
		if err != nil {
			t.Fatalf("NewPlayableModernEngine(%s): %v", sc.name, err)
		}

		catalog := eng.WireCommandCatalog()
		if len(catalog.Commands) < 100 {
			t.Fatalf("expected >= 100 registered commands, got %d", len(catalog.Commands))
		}

		for _, lang := range []string{"en", "ru"} {
			for _, cmd := range catalog.Commands {
				for _, payload := range []json.RawMessage{json.RawMessage(`{}`), json.RawMessage(`{"invalid_unknown_field":123}`)} {
					prev := eng.Preview(lang, kernel.CommandEnvelope{
						Type:    cmd.Type,
						Payload: payload,
					})
					if !prev.Valid {
						assertCleanPlayerError(t, lang, sc.name+":"+cmd.Type, prev.ErrorText)
					}
				}
			}
		}
	}
}

func TestUP71ErrorContractBlocksRawDeveloperPassthrough(t *testing.T) {
	t.Parallel()

	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.StartingAge = 25

	eng, err := sim.NewPlayableModernEngine(71099, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	rawSamples := []error{
		fmt.Errorf("%w: unknown transition step %q", sim.ErrInvalidCommand, ""),
		&sim.ActionBlockedError{Detail: "civic_party_not_found_or_banned"},
		&sim.ActionBlockedError{Detail: "ipo_already_public"},
		&sim.ActionBlockedError{Detail: "crime_blocked_in_custody"},
		fmt.Errorf("sim: internal_unmapped_dev_bug %q", ""),
	}

	for _, lang := range []string{"en", "ru"} {
		for _, sample := range rawSamples {
			out := eng.FormatCommandError(lang, sample)
			if strings.TrimSpace(out) == "" {
				t.Fatalf("[%s] empty formatted error for %v", lang, sample)
			}
			assertCleanPlayerError(t, lang, sample.Error(), out)
			if strings.Contains(out, "internal_unmapped_dev_bug") || strings.Contains(out, "unknown transition step") {
				t.Fatalf("[%s] developer error leaked into player output: %q", lang, out)
			}
		}
	}
}
