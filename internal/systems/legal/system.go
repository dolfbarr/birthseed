package legal

import (
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

// Interrupt storylet and choice identifiers for tax/compliance enforcement hearings.
const (
	StoryletTaxEnforcement = "tax_enforcement_hearing"
	ChoiceSettleFine       = "settle_fine"
	ChoiceContestTrial     = "contest_trial"
	ChoiceDeferredPlan     = "deferred_plan"
)

const (
	statStress     kernel.StatID = "core:stat:stress"
	statReputation kernel.StatID = "core:stat:reputation"

	highWealthThresholdUSD kernel.Amount = 200_000_000 // $2M real USD
	offshoreWatchUSD       kernel.Amount = 5_000_000   // $50K offshore visibility threshold
	minEnforcementFineUSD  kernel.Amount = 1_500_000   // $15K minimum settlement
)

// System tracks wealth compliance visibility, offshore exposure, tax enforcement hearings,
// and playable incarceration arcs with clean release transitions.
type System struct{}

// New constructs the stateless legal & compliance system.
func New() *System { return &System{} }

func (*System) Name() string        { return "modern:legal" }
func (*System) Phase() kernel.Phase { return kernel.PhaseEvents }

func (*System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pc, ok, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !ok {
			continue
		}
		changed := false

		// 1. Progress active incarceration arc for any incarcerated person.
		if pc.LegalStatus == modern.LegalStatusIncarcerated {
			changed = true
			if ws.Clock.Tick >= pc.IncarceratedUntilTick {
				pc.LegalStatus = modern.LegalStatusClean
				pc.IncarceratedUntilTick = 0
				pc.FineOwedUSD = 0
				pc.ComplianceRisk = clamp(pc.ComplianceRisk*0.35, 0, 30)
				pc.ActiveTraumas = modern.UpsertTrauma(pc.ActiveTraumas, modern.StressTrauma{
					ID:          fmt.Sprintf("reentry:%d", ws.Clock.Tick),
					Kind:        "incarceration",
					SourceKey:   "modern.chron.released_prison",
					InitialLoad: 10.0,
					HalfLifeMo:  4.0,
					StartTick:   ws.Clock.Tick,
					ExpiresTick: ws.Clock.Tick + 12,
				}, ws.Clock.Tick)
				if ent.ID == ws.ActiveActorID {
					ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.released_prison", nil), nil)
				}
			} else {
				// Suspend active employment while in custody (preserving prior CareerHistory); passive contracts & holdings keep ticking safely.
				if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
					pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, car, ws.Clock.Tick, 0)
					_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, modern.CareerComponent{})
				}
				if edges := ws.Graph.Outgoing(ent.ID, kernel.RelEmployedBy); len(edges) > 0 {
					for _, e := range edges {
						ws.Graph.Remove(e.ID)
					}
					_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, modern.CareerComponent{})
				}
				ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+1.5, 62.0, 100)
				ent.BaseStats[statReputation] = clamp(ent.BaseStats[statReputation]-0.5, -100, 100)
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return err
			}
			continue
		}

		// 2. Focus-only compliance risk accumulation and enforcement escalation for adult ActiveActorID.
		if ent.ID != ws.ActiveActorID || pc.AgeYears < 18 {
			continue
		}
		status := pc.LegalStatus
		if status == "" {
			status = modern.LegalStatusClean
		}
		if status != modern.LegalStatusClean && status != modern.LegalStatusUnderAudit {
			continue
		}

		liquidUSD := modern.ComputeLiquidUSD(ws, ent.ID)
		totalNWUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, ent.ID)
		var lobbyInfluence float64
		var resISO string
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			if cc, hasC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasC {
				lobbyInfluence = cc.LobbyInfluence
				resISO = cc.ISO3
			}
		}

		var delta float64
		if pc.OffshoreBalanceUSD >= offshoreWatchUSD {
			delta += 1.2 + clamp(float64(pc.OffshoreBalanceUSD)/50_000_000.0, 0, 4.0)
		}
		switch {
		case totalNWUSD >= 2_000_000_000: // >= $20M
			delta += 0.85
		case totalNWUSD >= 500_000_000: // >= $5M
			delta += 0.50
		case totalNWUSD >= highWealthThresholdUSD: // >= $2M
			delta += 0.25
		}
		if lobbyInfluence >= 0.25 {
			delta += 0.35
		}
		if pc.ResidencyMonths >= 6 && !modern.IsTerritorialTaxISO(resISO) {
			for _, oe := range ws.Graph.Outgoing(ent.ID, kernel.RelOwns) {
				bEnt := ws.Entities.Get(oe.To)
				if bEnt == nil || !bEnt.Alive || (bEnt.Kind != kernel.KindBusiness && bEnt.Kind != kernel.KindFirm) {
					continue
				}
				fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, ctx.Components, modern.CompFirm)
				if !okF || !fc.PlayerOwned || fc.HasGM {
					continue
				}
				if bCityEnt := ws.Entities.Get(fc.CityID); bCityEnt != nil {
					if bCity, okC, _ := kernel.GetComponent[modern.CityComponent](bCityEnt, ctx.Components, modern.CompCity); okC && bCity.CountryID != 0 && bCity.CountryID != pc.ResidenceCountryID {
						delta += 0.8
						break
					}
				}
			}
		}
		if pc.LegalDefenseTier > 0 {
			delta -= 0.55 * float64(pc.LegalDefenseTier)
		}
		if pc.TaxRetainerActive || ent.Tags["retained_counsel"] {
			delta -= 0.35
		}
		if pc.OffshoreBalanceUSD < offshoreWatchUSD && totalNWUSD < highWealthThresholdUSD {
			delta -= 0.85
		}

		nextRisk := clamp(pc.ComplianceRisk+delta, 0, 100)
		if math.Abs(nextRisk-pc.ComplianceRisk) > 1e-6 {
			pc.ComplianceRisk = nextRisk
			changed = true
		}

		if pc.ComplianceRisk >= 35.0 && status == modern.LegalStatusClean {
			pc.LegalStatus = modern.LegalStatusUnderAudit
			changed = true
		} else if pc.ComplianceRisk < 25.0 && status == modern.LegalStatusUnderAudit {
			pc.LegalStatus = modern.LegalStatusClean
			changed = true
		}

		if pc.ComplianceRisk >= 65.0 && ws.StoryletCooldowns[StoryletTaxEnforcement] <= ws.Clock.Tick && !hasPendingEnforcement(ws) {
			fineUSD := computeEnforcementFineUSD(liquidUSD, totalNWUSD, pc.OffshoreBalanceUSD)
			agg := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, ent.ID, nil, nil, &pc, nil)
			if agg.AuditPenaltyDiscount > 0 {
				disc := clamp(agg.AuditPenaltyDiscount, 0, 0.60)
				if scaledFine, fErr := kernel.MulDiv(fineUSD, int64(math.Round((1.0-disc)*10_000)), 10_000); fErr == nil && scaledFine > 0 {
					fineUSD = scaledFine
				}
			}
			pc.LegalStatus = modern.LegalStatusIndicted
			pc.FineOwedUSD = fineUSD
			ws.StoryletCooldowns[StoryletTaxEnforcement] = ws.Clock.Tick + 24
			indictShock := modern.StressEventShockWithEarned(18.0, pc.Innate, pc.CongenitalTraits, pc.EarnedTraits, pc.CrisisAdaptation)
			ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+indictShock, 0, 100)
			pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, 0.20)
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("intr_%s_%d", StoryletTaxEnforcement, ws.Clock.Tick),
				StoryletID: StoryletTaxEnforcement,
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhaseEvents),
				EventSeq:   ws.NextEventSeq(),
				Title:      kernel.NewTextRef("modern.story.tax_enforcement.title", nil),
				Body:       kernel.NewTextRef("modern.story.tax_enforcement.body", nil),
				Choices: []kernel.InterruptChoice{
					{ID: ChoiceSettleFine, Label: kernel.NewTextRef("modern.story.tax_enforcement.choice_settle", nil)},
					{ID: ChoiceContestTrial, Label: kernel.NewTextRef("modern.story.tax_enforcement.choice_contest", nil)},
					{ID: ChoiceDeferredPlan, Label: kernel.NewTextRef("modern.story.tax_enforcement.choice_deferred", nil)},
				},
			})
			changed = true
		}

		if changed {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return err
			}
		}
	}
	return nil
}

// ComputeTrialAcquittalOdds returns the deterministic acquittal probability for Contest Trial.
func ComputeTrialAcquittalOdds(defenseTier int, reputation float64) float64 {
	return ComputeTrialAcquittalOddsWithRetainer(defenseTier, reputation, false)
}

// ComputeTrialAcquittalOddsWithRetainer adds a +10% acquittal bonus when retained tax counsel is active.
func ComputeTrialAcquittalOddsWithRetainer(defenseTier int, reputation float64, hasRetainer bool) float64 {
	odds := 0.35 + 0.22*float64(defenseTier) + clamp(reputation*0.002, -0.10, 0.15)
	if hasRetainer {
		odds += 0.10
	}
	return clamp(odds, 0.10, 0.90)
}

func computeEnforcementFineUSD(liquidUSD, totalNWUSD, offshoreUSD kernel.Amount) kernel.Amount {
	offPortion, _ := kernel.MulDiv(offshoreUSD, 12, 100)
	nonOffNW := totalNWUSD - offshoreUSD
	if nonOffNW < 0 {
		nonOffNW = 0
	}
	nwPortion, _ := kernel.MulDiv(nonOffNW, 15, 1000)
	fine := offPortion + nwPortion
	if fine < minEnforcementFineUSD {
		fine = minEnforcementFineUSD
	}
	capBase := liquidUSD + offshoreUSD
	if thirdNW := totalNWUSD / 3; thirdNW > capBase {
		capBase = thirdNW
	}
	capAmt, _ := kernel.MulDiv(capBase, 30, 100)
	if capAmt > minEnforcementFineUSD && fine > capAmt {
		fine = capAmt
	}
	return fine
}

func hasPendingEnforcement(ws *kernel.WorldState) bool {
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == StoryletTaxEnforcement {
			return true
		}
	}
	return false
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
