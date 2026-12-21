package sim_test

import (
	"bytes"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV212DeterminismMultiSystemAndAutopilot(t *testing.T) {
	t.Parallel()

	run := func(reloadMid bool, cad kernel.TurnCadence) []byte {
		eng, err := sim.NewPlayableModernEngine(20262128, cad, sim.LaunchOptions{
			Mode:              modern.LaunchModeCustomBirth,
			StartingAge:       24,
			CountryISO3:       "USA",
			CityDefID:         "modern:city:nyc",
			StartingCashUSD:   15_000_000,
			StartingEducation: 82,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		on := true
		ms := modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff)
		rawAP, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{
			Enabled:    &on,
			Preset:     modern.AutopilotPresetPersonality,
			Milestones: &ms,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: rawAP}); err != nil {
			t.Fatalf("enable autopilot: %v", err)
		}
		if _, err := eng.Advance(36); err != nil {
			t.Fatalf("Advance(36): %v", err)
		}
		if reloadMid {
			mid, err := eng.EncodeSnapshot()
			if err != nil {
				t.Fatalf("EncodeSnapshot mid: %v", err)
			}
			fresh, err := sim.NewModernEngine(1, cad)
			if err != nil {
				t.Fatalf("NewModernEngine: %v", err)
			}
			if _, err := fresh.LoadSnapshot(mid); err != nil {
				t.Fatalf("LoadSnapshot mid: %v", err)
			}
			eng = fresh
		}
		if _, err := eng.Advance(24); err != nil {
			t.Fatalf("Advance(24): %v", err)
		}
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("VerifyConservation: %v", err)
		}
		out, err := eng.EncodeSnapshot()
		if err != nil {
			t.Fatalf("EncodeSnapshot final: %v", err)
		}
		return out
	}

	s1 := run(false, kernel.CadenceMonthly)
	s2 := run(true, kernel.CadenceMonthly)
	if !bytes.Equal(s1, s2) {
		t.Fatal("multi-system autopilot 60-tick run diverged across mid-run Snapshot/Reload")
	}
}

func TestV212AnnualGCLineageSafetyAndSoak(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20262127, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       30,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000,
		StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State

	// Seed a dead KindPerson (must NEVER be deleted by annual GC), plus dead unreferenced
	// KindFirm, KindLoan, KindItem, an expired contract, and a zero-balance dead ledger map.
	deadPerson := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false, NameRef: kernel.NewTextRef("memorial.ancestor", nil)})
	deadFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: false})
	deadLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: false})
	deadItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: false})
	ws.Ledger.Accounts[deadFirm.ID] = map[kernel.ResourceID]kernel.Amount{"usd": 0}
	staleContract := ws.Contracts.Add(kernel.Contract{
		Kind:      "rent",
		Direction: kernel.DirectionOutflow,
		Priority:  kernel.PriorityEssential,
		Payer:     ws.ActiveActorID,
		Payee:     deadFirm.ID,
		Resource:  "usd",
		Amount:    1000,
		ExpiresAt: 1,
		Active:    false,
	})

	// Advance 24 ticks (2 annual GC cycles at tick 12 and tick 24).
	for i := 0; i < 24; i++ {
		ws.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
	}

	if ws.Entities.Get(deadPerson.ID) == nil {
		t.Fatal("annual GC violated lineage invariant by deleting a KindPerson entity")
	}
	if ws.Entities.Get(deadFirm.ID) != nil {
		t.Fatal("expected annual GC to purge unreferenced dead KindFirm")
	}
	if ws.Entities.Get(deadLoan.ID) != nil {
		t.Fatal("expected annual GC to purge unreferenced dead KindLoan")
	}
	if ws.Entities.Get(deadItem.ID) != nil {
		t.Fatal("expected annual GC to purge unreferenced dead KindItem")
	}
	if ws.Contracts.Get(staleContract.ID) != nil {
		t.Fatal("expected annual GC to purge stale expired inactive contract")
	}
	if _, exists := ws.Ledger.Accounts[deadFirm.ID]; exists {
		t.Fatal("expected annual GC to purge zero-balance dead ledger account")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation after annual GC: %v", err)
	}
}
