package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// TestV450MultiCountryLifecycleAutopilotSweeps runs deterministic multi-year autopilot lives across
// diverse jurisdictions, starting ages, and presets, exercising real simulation loops, storylets,
// proactive autopilot surfaces, TurnDiff, LifeReview, and bilingual query surfaces.
func TestV450MultiCountryLifecycleAutopilotSweeps(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		seed   uint64
		iso3   string
		age    int
		cash   kernel.Amount
		preset modern.AutopilotPreset
		ticks  int64
	}{
		{"usa_young_ambitious", 45101, "USA", 18, 800_000_00, modern.AutopilotPresetAmbitious, 36},
		{"deu_mid_balanced", 45102, "DEU", 32, 3_000_000_00, modern.AutopilotPresetBalanced, 36},
		{"jpn_senior_cautious", 45103, "JPN", 60, 5_000_000_00, modern.AutopilotPresetCautious, 36},
		{"bra_underworld", 45104, "BRA", 24, 250_000_00, modern.AutopilotPresetUnderworld, 36},
		{"nga_child_personality", 45105, "NGA", 10, 50_000_00, modern.AutopilotPresetPersonality, 36},
		{"sau_adult_personality", 45106, "SAU", 28, 2_000_000_00, modern.AutopilotPresetPersonality, 24},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			eng, err := NewPlayableModernEngine(tc.seed, kernel.CadenceMonthly, LaunchOptions{
				Mode:            LaunchModeCustomBirth,
				CountryISO3:     tc.iso3,
				StartingAge:     tc.age,
				StartingCashUSD: tc.cash,
			})
			if err != nil {
				t.Fatalf("NewPlayableModernEngine(%s): %v", tc.name, err)
			}
			ws := eng.State
			actor := ws.Entities.Get(ws.ActiveActorID)
			pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			pc.Autopilot.Enabled = true
			pc.Autopilot.Preset = tc.preset
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

			var executed int64
			for step := 0; step < 8 && executed < tc.ticks; step++ {
				if len(ws.PendingInterrupts) > 0 {
					head := ws.PendingInterrupts[0]
					cid := "ok"
					if len(head.Choices) > 0 {
						cid = head.Choices[0].ID
					}
					raw, _ := MarshalPayload(ResolveInterruptPayload{InterruptID: head.ID, ChoiceID: cid})
					_ = eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdResolveInterrupt, Payload: raw})
				}
				rem := tc.ticks - executed
				if rem > 12 {
					rem = 12
				}
				res, errAdv := eng.Advance(rem)
				if errAdv != nil {
					t.Fatalf("%s Advance error: %v", tc.name, errAdv)
				}
				executed += res.TicksExecuted
				if a := ws.Entities.Get(ws.ActiveActorID); a == nil || !a.Alive {
					break
				}
			}
			if executed == 0 {
				t.Fatalf("%s executed 0 ticks", tc.name)
			}

			// Exercise bilingual query surfaces after real multi-year evolution.
			_ = eng.QueryHUD("en", "")
			_ = eng.QueryHUD("ru", "")
			_ = eng.QueryCharacter("en")
			_ = eng.QuerySocial("ru")
			_ = eng.QueryWorld("en")
			_ = eng.QueryActionsHub("en", ActionHubContext{})
			_ = eng.QueryLifeSummary("en")
			_ = eng.QueryLifeReflection("ru")
		})
	}
}
