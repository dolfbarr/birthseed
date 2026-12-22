package business

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// applyV2130CasinoRevMod applies regulatory suspension shutdown and bounded compliance-score
// scaling to casino_venue firms.
func applyV2130CasinoRevMod(ws *kernel.WorldState, fc *modern.FirmComponent, arch string, revMult float64) float64 {
	if !modern.IsCasinoArchetype(arch) {
		return revMult
	}
	if fc.CasinoCompliance != nil && fc.CasinoCompliance.SuspendedUntilTick > ws.Clock.Tick {
		return 0.0
	}
	score := 80.0
	if fc.CasinoCompliance != nil && fc.CasinoCompliance.ComplianceScore > 0 {
		score = fc.CasinoCompliance.ComplianceScore
	}
	// Regulated venue cap: high compliance maintains baseline margins; low compliance erodes footfall.
	mult := 0.82 + (kernel.Clamp(score, 0, 100)/100.0)*0.22
	return kernel.Clamp(revMult*mult, 0.35, 1.45)
}

// tickCasinoComplianceMonthly levies the 5% monthly gaming regulatory tax to TreasuryID (SFC),
// updates compliance score, and may trigger deterministic regulatory compliance audits for the
// active actor (strictly suppressed when classroom mode is enabled in Engine.StepOneTick).
func tickCasinoComplianceMonthly(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	bid kernel.EntityID,
	fc *modern.FirmComponent,
	arch string,
	cc modern.CountryComponent,
	revenue kernel.Amount,
	scaledWage kernel.Amount,
	ownerID kernel.EntityID,
) kernel.Amount {
	if !modern.IsCasinoArchetype(arch) {
		return 0
	}
	if fc.CasinoCompliance == nil {
		fc.CasinoCompliance = &modern.CasinoComplianceState{
			LicenseActive:   true,
			ComplianceScore: 80.0,
		}
	}
	cs := fc.CasinoCompliance

	// 1. Monthly 5% gross gaming revenue regulatory tax -> Country Treasury (SFC).
	var gamingTaxPaid kernel.Amount
	if revenue > 0 && cc.TreasuryID != 0 {
		taxAmt, err := kernel.MulDiv(revenue, modern.CasinoGamingTaxBps, 10_000)
		if err == nil && taxAmt > 0 {
			pay := minAmount(taxAmt, ws.Ledger.Balance(bid, fc.Currency))
			if pay > 0 {
				if tErr := ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.TreasuryID, fc.Currency, pay, "business:casino_gaming_tax", false); tErr == nil {
					gamingTaxPaid = pay
				}
			}
			if pay < taxAmt {
				cs.ComplianceScore = kernel.Clamp(cs.ComplianceScore-5.0, 0, 100)
			}
		}
	}

	// 2. Natural compliance drift (aggressive pricing or underinvestment erodes compliance).
	drift := 0.25
	if fc.PricingLever > 0.12 {
		drift -= 1.2
	}
	if fc.IsSyndicateFront {
		drift -= 3.5
	}
	cs.ComplianceScore = kernel.Clamp(cs.ComplianceScore+drift, 0, 100)

	// 3. Periodic deterministic Gaming Commission compliance audit (active actor only, 1 pending slot guard).
	if ownerID != 0 && ownerID == ws.ActiveActorID && len(ws.PendingInterrupts) == 0 && ws.Clock.Tick >= cs.LastAuditTick+12 {
		rng := kernel.SplitRNG(ws.Seed, "biz:casino_audit", bid, ws.Clock.Tick)
		auditProb := 0.06
		if cs.ComplianceScore < 65 {
			auditProb += 0.08
		}
		if rng.Float64() < auditProb {
			cs.LastAuditTick = ws.Clock.Tick
			fineAmt, _ := kernel.MulDiv(maxAmount(scaledWage, 250_000), 6000, 10_000)
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("v213_casino_audit:%d:%d", bid, ws.Clock.Tick),
				StoryletID: modern.StoryletCasinoAudit,
				Tick:       ws.Clock.Tick,
				PhaseOrder: 43,
				EventSeq:   ws.NextEventSeq(),
				TargetID:   bid,
				Resource:   fc.Currency,
				Amount:     fineAmt,
				Title:      kernel.NewTextRef("modern.story.casino_audit.title", nil),
				Body: kernel.NewTextRef("modern.story.casino_audit.body", map[string]kernel.ParamValue{
					"Business": kernel.EntityParam(bid),
					"Score":    kernel.IntParam(int64(cs.ComplianceScore)),
				}),
				Choices: []kernel.InterruptChoice{
					{
						// Choices[0] strictly free/unblocked for MC safety.
						ID:    "cooperate_remediate",
						Label: kernel.NewTextRef("modern.story.casino_audit.choice_cooperate", nil),
					},
					{
						ID: "pay_compliance_upgrade",
						Label: kernel.NewTextRef("modern.story.casino_audit.choice_upgrade", map[string]kernel.ParamValue{
							"Amount": kernel.MoneyValParam(fineAmt, fc.Currency),
						}),
					},
				},
			})
		}
	}

	return gamingTaxPaid
}
