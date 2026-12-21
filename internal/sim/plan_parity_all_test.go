package sim_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// TestAllRegisteredCommandsPlanReadOnlyAndDeltaParity enforces two-phase Plan/Execute invariants
// across 100% of registered commands:
//  1. Every command in eng.RegisteredCommands() is strictly read-only on Preview("en") and Preview("ru")
//     for both empty/invalid payloads and malformed JSON (zero state/PRNG mutation, zero unresolved i18n markers).
//  2. Representative commands across every domain execute cleanly with full Ledger.VerifyConservation() parity.
func TestAllRegisteredCommandsPlanReadOnlyAndDeltaParity(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20262129, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         28,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     50_000_000,
		StartingEducation:   85,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = nil

	cmds := eng.RegisteredCommands()
	if len(cmds) < 170 {
		t.Fatalf("expected >= 170 registered commands, got %d", len(cmds))
	}

	baselineSnap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot baseline: %v", err)
	}

	// 1. Exhaustive read-only & localization sweep across ALL registered commands (empty + malformed payloads).
	for _, cmdType := range cmds {
		for _, raw := range []json.RawMessage{json.RawMessage(`{}`), json.RawMessage(`{"invalid":1}`), json.RawMessage(`not-json`)} {
			for _, lang := range []string{"en", "ru"} {
				prev := eng.Preview(lang, kernel.CommandEnvelope{Type: cmdType, Payload: raw})
				if i18n.HasUnresolvedMarkers(prev.BadgeText) {
					t.Errorf("Preview(%s, %s) unresolved BadgeText markers: %q", cmdType, lang, prev.BadgeText)
				}
				if i18n.HasUnresolvedMarkers(prev.ErrorText) {
					t.Errorf("Preview(%s, %s) unresolved ErrorText markers: %q", cmdType, lang, prev.ErrorText)
				}
				for _, d := range prev.GuaranteedDeltas {
					if i18n.HasUnresolvedMarkers(d.Label.Text) || i18n.HasUnresolvedMarkers(d.Delta) {
						t.Errorf("Preview(%s, %s) unresolved delta markers: %+v", cmdType, lang, d)
					}
				}
			}
		}
	}
	afterSweepSnap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot after sweep: %v", err)
	}
	if !bytes.Equal(baselineSnap, afterSweepSnap) {
		t.Fatal("exhaustive Preview sweep across all registered commands mutated WorldState or RNG")
	}

	// 2. Multi-domain valid Preview -> Apply -> VerifyConservation parity checks.
	on := true
	off := false
	validCases := []struct {
		cmdType string
		payload any
	}{
		{sim.CmdSetFocus, sim.SetFocusPayload{Focus: kernel.FocusUpskill}},
		{sim.CmdSetFocus, sim.SetFocusPayload{Focus: kernel.FocusRecover}},
		{sim.CmdSetCadence, sim.SetCadencePayload{Cadence: "1m"}},
		{sim.CmdToggleAutopilot, sim.ToggleAutopilotPayload{Enabled: &on, Preset: modern.AutopilotPresetBalanced}},
		{sim.CmdToggleAutopilot, sim.ToggleAutopilotPayload{Enabled: &off}},
		{sim.CmdSetLifestyle, sim.SetLifestylePayload{Tier: modern.LifestyleFrugal}},
		{sim.CmdSetLifestyle, sim.SetLifestylePayload{Tier: modern.LifestyleModest}},
		{sim.CmdSetPronounPolicy, sim.SetPronounPolicyPayload{Policy: "historical"}},
		{sim.CmdSetWill, sim.SetWillPayload{Preset: modern.WillPresetEqualFamily}},
		{sim.CmdSetSocialPriority, sim.SetSocialPriorityPayload{Circle: modern.AllCircles[0], Priority: modern.PrioHigh}},
		{sim.CmdDonateCharity, sim.DonateCharityPayload{Amount: 100_000}},
	}

	for _, vc := range validCases {
		raw, mErr := sim.MarshalPayload(vc.payload)
		if mErr != nil {
			t.Fatalf("marshal %s: %v", vc.cmdType, mErr)
		}
		env := kernel.CommandEnvelope{Type: vc.cmdType, Payload: raw}
		before, _ := eng.EncodeSnapshot()
		pEN := eng.Preview("en", env)
		pRU := eng.Preview("ru", env)
		if !pEN.Valid || !pRU.Valid {
			t.Fatalf("expected valid EN/RU preview for %s: en=%+v ru=%+v", vc.cmdType, pEN, pRU)
		}
		afterPrev, _ := eng.EncodeSnapshot()
		if !bytes.Equal(before, afterPrev) {
			t.Fatalf("Preview(%s) mutated state", vc.cmdType)
		}
		if _, aErr := eng.Apply(env); aErr != nil {
			t.Fatalf("Apply(%s) failed after valid Preview: %v", vc.cmdType, aErr)
		}
		if cErr := eng.State.Ledger.VerifyConservation(); cErr != nil {
			t.Fatalf("VerifyConservation failed after %s: %v", vc.cmdType, cErr)
		}
	}
}
