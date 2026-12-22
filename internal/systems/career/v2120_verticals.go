package career

import (
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// tickV2120OperationalVerticals advances Inventor's Lab prototypes/royalties and
// Pro/Combat Sports recovery, suspension expiry, and endorsement payouts via SFC.
func (s *System) tickV2120OperationalVerticals(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws == nil || ws.Entities == nil {
		return nil
	}
	resCcy := ws.ReserveCurrency()
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !hasPC || pc.LegalStatus == modern.LegalStatusIncarcerated {
			continue
		}
		if len(pc.Prototypes) == 0 && pc.SportsProfile == nil {
			continue
		}
		cEnt := ws.Entities.Get(pc.ResidenceCountryID)
		if cEnt == nil {
			continue
		}
		cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		if !hasCC || cc.Currency == "" || cc.HouseholdPoolID == 0 {
			continue
		}
		isActive := pid == ws.ActiveActorID
		changed := false

		// 1. Inventor's Lab monthly progression & royalty payouts.
		if len(pc.Prototypes) > 0 {
			edu := ent.BaseStats[statEducation]
			lat := modern.EffectiveLatentAptitudes(pc, ws.Seed, pid)
			for i := range pc.Prototypes {
				pr := &pc.Prototypes[i]
				switch pr.Stage {
				case modern.ProtoStagePrototyping:
					changed = true
					pr.MonthsDone++
					rng := kernel.SplitRNG(ws.Seed, "inventor_proto", pid, ws.Clock.Tick+kernel.Tick(i*31))
					stepGain := 5.5 + edu*0.065 + float64(lat.Analytical)*0.45 + rng.Float64()*4.0
					pr.QualityScore = kernel.Clamp(pr.QualityScore+stepGain, 10, 100)
					if pr.MonthsDone >= pr.MonthsTotal {
						spec, okSpec := modern.LookupPrototypeDomainSpec(pr.Domain)
						if okSpec && spec.NeedsRegReview {
							pr.Stage = modern.ProtoStageRegulatoryTest
						} else {
							pr.RegulatoryPassed = true
							pr.Stage = modern.ProtoStageReady
							if isActive {
								ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.prototype_ready", map[string]kernel.ParamValue{
									"Domain": kernel.RefParam(kernel.NewTextRef("modern.inventor.domain."+pr.Domain, nil)),
								}), nil)
							}
						}
					}
				case modern.ProtoStageRegulatoryTest:
					changed = true
					spec, okSpec := modern.LookupPrototypeDomainSpec(pr.Domain)
					passBase := 0.75
					if okSpec {
						passBase = spec.RegPassBase
					}
					passProb := kernel.Clamp(passBase+(pr.QualityScore-60.0)*0.004+float64(len(pc.Patents))*0.02, 0.35, 0.96)
					rngReg := kernel.SplitRNG(ws.Seed, "inventor_reg", pid, ws.Clock.Tick+kernel.Tick(i*47))
					if rngReg.Float64() < passProb {
						pr.RegulatoryPassed = true
						pr.Stage = modern.ProtoStageReady
						if isActive {
							ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.prototype_ready", map[string]kernel.ParamValue{
								"Domain": kernel.RefParam(kernel.NewTextRef("modern.inventor.domain."+pr.Domain, nil)),
							}), nil)
						}
					} else {
						pr.Stage = modern.ProtoStageFailed
						if isActive {
							ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.prototype_failed", map[string]kernel.ParamValue{
								"Domain": kernel.RefParam(kernel.NewTextRef("modern.inventor.domain."+pr.Domain, nil)),
							}), nil)
						}
					}
				case modern.ProtoStageCommercialized:
					if pr.MonthlyRoyaltyUSD > 0 {
						changed = true
						localAmt := modern.ConvertCurrencyFX(ws, pr.MonthlyRoyaltyUSD, resCcy, cc.Currency)
						if localAmt > 0 {
							if tErr := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, pid, cc.Currency, localAmt, "inventor:product_royalty", true); tErr == nil {
								pr.LifetimeRevenueUSD += pr.MonthlyRoyaltyUSD
							}
						}
						// Quarterly 6% royalty obsolescence decay so prototypes never create infinite perpetual cash.
						if ws.Clock.Tick > pr.CommercializedTick && (ws.Clock.Tick-pr.CommercializedTick)%3 == 0 {
							nextRoy, mErr := kernel.MulDiv(pr.MonthlyRoyaltyUSD, 94, 100)
							if mErr != nil || nextRoy < 10_000 {
								pr.MonthlyRoyaltyUSD = 0
							} else {
								pr.MonthlyRoyaltyUSD = nextRoy
							}
						}
					}
				}
			}
		}

		// 2. Pro & Combat Sports monthly recovery, age-30+ attrition, suspension expiry & SFC endorsements.
		if pc.SportsProfile != nil && pc.SportsProfile.Active && !pc.SportsProfile.Retired {
			sp := pc.SportsProfile
			changed = true
			// Passive off-camp physical recovery vs age-30+ baseline wear floor.
			recov := 1.4
			if pc.AgeYears >= 30 {
				recov = math.Max(0.4, 1.4-float64(pc.AgeYears-29)*0.15)
			}
			sp.PeakWear = kernel.Clamp(sp.PeakWear-recov, 0, 100)
			if sp.SuspendedUntilTick > 0 && ws.Clock.Tick >= sp.SuspendedUntilTick {
				sp.SuspendedUntilTick = 0
				sp.SuspensionReason = ""
			}
			// Endorsement contract payout (voided immediately if suspended for anti-doping).
			if sp.EndorsementMonthlyUSD > 0 {
				if sp.SuspensionReason == modern.SportSuspendAntiDoping && sp.SuspendedUntilTick > ws.Clock.Tick {
					sp.EndorsementTier = modern.SportEndorseNone
					sp.EndorsementMonthlyUSD = 0
					sp.EndorsementUntilTick = 0
				} else if sp.EndorsementUntilTick > 0 && ws.Clock.Tick >= sp.EndorsementUntilTick {
					sp.EndorsementTier = modern.SportEndorseNone
					sp.EndorsementMonthlyUSD = 0
					sp.EndorsementUntilTick = 0
				} else {
					localEndorse := modern.ConvertCurrencyFX(ws, sp.EndorsementMonthlyUSD, resCcy, cc.Currency)
					if localEndorse > 0 {
						if tErr := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, pid, cc.Currency, localEndorse, "sports:endorsement", true); tErr == nil {
							sp.LifetimePurseUSD += sp.EndorsementMonthlyUSD
						}
					}
				}
			}
		}

		if changed {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return err
			}
		}
	}
	return nil
}
