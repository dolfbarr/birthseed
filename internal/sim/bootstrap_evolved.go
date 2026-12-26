package sim

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// EvolveWorldToYear advances the living world headlessly (with ActiveActorID == 0) until targetYear
// so macro regimes, CPI, FX, TechWaves, and 186-country SimLOD cohorts evolve deterministically.
func (e *Engine) EvolveWorldToYear(targetYear int) error {
	if e == nil || e.State == nil {
		return fmt.Errorf("sim: engine is nil")
	}
	ws := e.State
	curYear := ws.Clock.Year(ws.Clock.Tick)
	if targetYear <= curYear {
		return nil
	}
	tpy := max(ws.Clock.Calendar.TicksPerYear, 12)
	targetTick := kernel.Tick((targetYear - ws.Clock.Calendar.StartYear) * int(tpy))
	prevActor := ws.ActiveActorID
	ws.ActiveActorID = 0
	for ws.Clock.Tick < targetTick {
		ws.PendingInterrupts = nil
		if _, err := e.StepOneTick(); err != nil {
			ws.ActiveActorID = prevActor
			return fmt.Errorf("evolve world to %d at tick %d: %w", targetYear, ws.Clock.Tick, err)
		}
	}
	ws.ActiveActorID = prevActor
	ws.PendingInterrupts = nil
	ws.Opportunities = nil
	e.mutSeq++
	return nil
}

// SpawnNewLifeInEvolvedWorld starts a brand-new unrelated character inside the current evolved world
// (preserving Clock.Tick, CPI, FX, TechWaves, SimLOD, businesses, markets, and prior dynasties).
func (e *Engine) SpawnNewLifeInEvolvedWorld(opts LaunchOptions) (kernel.EntityID, error) {
	if e == nil || e.State == nil {
		return 0, fmt.Errorf("sim: engine is nil")
	}
	ws := e.State
	ws.Opportunities = nil
	ws.PendingInterrupts = nil
	ws.StoryletCooldowns = make(map[string]kernel.Tick)
	ws.Focus = kernel.FocusRecover
	ws.WorldOriginEpoch++
	// PT-59: Keep world news history clean from prior personal timeline chronicle bleed.
	if len(ws.Chronicle) > 0 {
		kept := ws.Chronicle[:0]
		for _, ce := range ws.Chronicle {
			if kernel.IsWorldNewsEntry(ce) {
				kept = append(kept, ce)
			}
		}
		ws.Chronicle = kept
	}
	// Clear prior scenario pool state when starting a fresh unrelated life unless the new life is a scenario.
	if scEnt, _, ok := modern.FindScenarioState(ws, e.Components); ok && scEnt != nil && opts.ScenarioID == "" {
		_ = kernel.SetComponent(scEnt, e.Components, modern.CompScenario, modern.ScenarioRuntimeComponent{})
	}
	id, err := e.SpawnCharacter(opts)
	if err != nil {
		return 0, err
	}
	e.mutSeq++
	return id, nil
}
