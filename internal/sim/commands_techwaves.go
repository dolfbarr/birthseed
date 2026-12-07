package sim

import (
	"encoding/json"
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
	"worldline/internal/systems/techwaves"
)

// CmdBiotechTherapy purchases a cellular longevity protocol extending effective lifespan
// and installing a permanent ModifierStack health bonus.
const CmdBiotechTherapy = "biotech_therapy"

const (
	biotechBaseCostUSD kernel.Amount = 5_000_000 // $50,000 in 2026 real USD
	maxBioAgeOffset    float64       = 20.0
)

// TechWaveRow projects one active/emerging structural tech wave for TUI display.
type TechWaveRow struct {
	ID                 string
	Name               string
	Phase              string
	PhaseText          string
	Maturity           float64
	BoostSectorID      string
	DisruptSectorID    string
	AutomationPressure float64
	LongevityUnlock    bool
}

func (e *Engine) registerTechWaveCommands() {
	e.RegisterCommand(CmdBiotechTherapy, &biotechTherapyHandler{eng: e})
}

// QueryTechWaves returns localized structural tech wave projections and global longevity bonus years.
func (e *Engine) QueryTechWaves(lang string) ([]TechWaveRow, float64) {
	ws := e.State
	for _, id := range ws.Entities.ByKind(kernel.KindPool) {
		ent := ws.Entities.Get(id)
		if ent == nil || !ent.Alive || ent.DefID != techwaves.PoolDefID {
			continue
		}
		tw, ok, _ := kernel.GetComponent[modern.TechWavesComponent](ent, e.Components, modern.CompTechWaves)
		if !ok {
			continue
		}
		rows := make([]TechWaveRow, 0, len(tw.Waves))
		for _, w := range tw.Waves {
			rows = append(rows, TechWaveRow{
				ID:                 w.ID,
				Name:               e.RenderTextRef(lang, kernel.NewTextRef("modern.techwave."+w.ID, nil)),
				Phase:              w.Phase,
				PhaseText:          e.RenderTextRef(lang, kernel.NewTextRef("modern.wavephase."+w.Phase, nil)),
				Maturity:           w.Maturity,
				BoostSectorID:      w.BoostSectorID,
				DisruptSectorID:    w.DisruptSectorID,
				AutomationPressure: w.AutomationPressure,
				LongevityUnlock:    w.LongevityUnlock,
			})
		}
		return rows, tw.GlobalLongevityYears
	}
	return nil, 0
}

type biotechTherapyPlan struct {
	ActorID      kernel.EntityID
	HHPoolID     kernel.EntityID
	Currency     kernel.ResourceID
	CostLocal    kernel.Amount
	DepthUSD     kernel.Amount
	BioYearsGain float64
	HealthGain   float64
}

type biotechTherapyHandler struct{ eng *Engine }

func isBiotechLongevityWaveUnlocked(state *kernel.WorldState, comps *kernel.ComponentRegistry) bool {
	if state == nil || comps == nil {
		return false
	}
	for _, id := range state.Entities.ByKind(kernel.KindPool) {
		ent := state.Entities.Get(id)
		if ent == nil || !ent.Alive || ent.DefID != techwaves.PoolDefID {
			continue
		}
		tw, ok, _ := kernel.GetComponent[modern.TechWavesComponent](ent, comps, modern.CompTechWaves)
		if !ok {
			continue
		}
		for _, w := range tw.Waves {
			if (w.LongevityUnlock || w.ID == "biotech_longevity") && w.Phase != modern.WavePhaseDormant && w.Maturity > 0 {
				return true
			}
		}
	}
	return false
}

func (h *biotechTherapyHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot undergo cellular therapy while incarcerated",
		}
	}
	if !isBiotechLongevityWaveUnlocked(state, h.eng.Components) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Biotech Wave (2036+)",
			PrereqTextRU: "Волна биотех (2036+)",
			Detail:       "biotech longevity wave has not emerged yet",
		}
	}
	if pc.BioAgeOffsetYears >= maxBioAgeOffset {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: fmt.Sprintf("maximum longevity protocol reached (+%.0fy)", maxBioAgeOffset),
		}
	}

	fx := state.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	costLocal := kernel.Amount(math.Round(float64(biotechBaseCostUSD) * fx * math.Max(cc.CPIIndex, 1.0)))
	if costLocal < 100_000 {
		costLocal = 100_000
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: costLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for biotech longevity therapy",
		}
	}

	gainYears := 4.0
	if pc.BioAgeOffsetYears+gainYears > maxBioAgeOffset {
		gainYears = maxBioAgeOffset - pc.BioAgeOffsetYears
	}
	curHP := actor.BaseStats["core:stat:health"]
	nextHP := clampFloat(curHP+8, 0, 100)

	return ActionPlan{
		CommandType: CmdBiotechTherapy,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.longevity", nil),
				Before: fmt.Sprintf("+%.0fy", pc.BioAgeOffsetYears),
				After:  fmt.Sprintf("+%.0fy", pc.BioAgeOffsetYears+gainYears),
				Delta:  fmt.Sprintf("+%.0fy / -%s", gainYears, h.eng.FormatDisplayMoney(costLocal, cc.Currency)),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.health", nil),
				Before: fmt.Sprintf("%.0f", curHP),
				After:  fmt.Sprintf("%.0f", nextHP),
				Delta:  fmt.Sprintf("%+.0f", nextHP-curHP),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: biotechTherapyPlan{
			ActorID:      actor.ID,
			HHPoolID:     cc.HouseholdPoolID,
			Currency:     cc.Currency,
			CostLocal:    costLocal,
			DepthUSD:     city.MonthlyDepthUSD,
			BioYearsGain: gainYears,
			HealthGain:   8.0,
		},
	}, nil
}

func (h *biotechTherapyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(biotechTherapyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid biotech_therapy plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, depth, "tech:biotech_therapy"); err != nil {
		return err
	}

	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.BioAgeOffsetYears = clampFloat(pc.BioAgeOffsetYears+p.BioYearsGain, 0, maxBioAgeOffset)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+p.HealthGain, 0, 100)

	// Attach permanent ModifierStack longevity bonus so [i] Inspect Drawer surfaces exact provenance!
	_ = ws.Modifiers.Add(kernel.Modifier{
		ID:        fmt.Sprintf("biotech:%d", p.ActorID),
		EntityID:  p.ActorID,
		Stat:      "core:stat:health",
		Op:        kernel.ModAdd,
		Value:     pc.BioAgeOffsetYears * 0.5,
		Source:    kernel.NewTextRef("modern.mod.biotech_longevity", nil),
		SourceTag: fmt.Sprintf("biotech:%d", p.ActorID),
	})

	ctx.RecordChronicle("tech", kernel.NewTextRef("modern.chron.biotech_therapy", map[string]kernel.ParamValue{
		"Years": kernel.IntParam(int64(pc.BioAgeOffsetYears)),
	}), nil)
	return nil
}
