package health

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// tickGamblingMonthly resets monthly session/loss counters, handles behavioral gambling
// compulsion therapy & self-exclusion recovery, and enqueues deterministic compulsion interrupts.
// Note: Gambling NEVER grants stress reduction; active compulsion adds real stress.
func tickGamblingMonthly(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	hc *modern.HealthComponent,
	city *modern.CityComponent,
	cc *modern.CountryComponent,
	hasGeo, isActive bool,
) bool {
	if ctx == nil || ctx.State == nil || ent == nil || hc == nil || hc.Gambling == nil {
		return false
	}
	ws := ctx.State
	g := hc.Gambling
	changed := false

	// 1. Reset rolling monthly counters when entering a new tick.
	if g.LastSessionTick < ws.Clock.Tick && (g.MonthlySessions > 0 || g.MonthlyNetLossUSD > 0) {
		g.MonthlySessions = 0
		g.MonthlyNetLossUSD = 0
		g.LastLossResetTick = ws.Clock.Tick
		changed = true
	}

	selfExcluded := g.SelfExcludedUntilTick > ws.Clock.Tick

	// 2. Therapy SFC fee when enrolled specifically in gambling recovery therapy (if not already in general therapy).
	if g.InTherapy && !hc.TherapyActive && hasGeo && cc != nil && cc.HouseholdPoolID != 0 {
		costLocal := modern.ComputeHealthServiceCostLocal(ws, ctx.Components, city, cc, 18_000, 1.0)
		if costLocal > 0 && ws.Ledger.Balance(ent.ID, cc.Currency) >= costLocal {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, costLocal, "health:gambling_therapy", false)
		}
	}

	// 3. Compulsion risk progression & recovery.
	if g.CompulsionActive {
		decay := 1.0
		if g.InTherapy || hc.TherapyActive {
			decay += 3.5
		}
		if selfExcluded {
			decay += 2.0
		}
		g.CompulsionRisk = kernel.Clamp(g.CompulsionRisk-decay, 0, 100)
		changed = true

		// Active untreated compulsion generates monthly stress strain (never positive relief).
		if !selfExcluded && !g.InTherapy {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+2.0, 0, 100)
		}

		if g.CompulsionRisk <= 15.0 {
			g.CompulsionActive = false
			g.InTherapy = false
			if isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.gambling_compulsion_recovered", nil), nil)
			}
		} else if isActive && !selfExcluded && len(ws.PendingInterrupts) == 0 && !hasPendingInterrupt(ws, modern.StoryletGamblingComp) {
			rng := kernel.SplitRNG(ws.Seed, "health:gambling_compulsion", ent.ID, ws.Clock.Tick)
			if rng.Float64() < 0.14 {
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("v213_gambling_comp:%d:%d", ent.ID, ws.Clock.Tick),
					StoryletID: modern.StoryletGamblingComp,
					Tick:       ws.Clock.Tick,
					PhaseOrder: 44,
					EventSeq:   ws.NextEventSeq(),
					TargetID:   ent.ID,
					Title:      kernel.NewTextRef("modern.story.gambling_compulsion.title", nil),
					Body:       kernel.NewTextRef("modern.story.gambling_compulsion.body", nil),
					Choices: []kernel.InterruptChoice{
						{
							ID:    "self_exclude_free",
							Label: kernel.NewTextRef("modern.story.gambling_compulsion.choice_exclude", nil),
						},
						{
							ID:    "start_therapy",
							Label: kernel.NewTextRef("modern.story.gambling_compulsion.choice_therapy", nil),
						},
						{
							ID:    "ignore_warning",
							Label: kernel.NewTextRef("modern.story.gambling_compulsion.choice_ignore", nil),
						},
					},
				})
			}
		}
	} else if g.CompulsionRisk > 0 {
		decay := 2.5
		if selfExcluded || g.InTherapy {
			decay = 5.0
		}
		g.CompulsionRisk = kernel.Clamp(g.CompulsionRisk-decay, 0, 100)
		changed = true
	}

	return changed
}
