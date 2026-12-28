package legal

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func scaleUSDToLocalCivil(ws *kernel.WorldState, comps *kernel.ComponentRegistry, usdAmt kernel.Amount, ccy kernel.ResourceID) kernel.Amount {
	if usdAmt <= 0 {
		return 0
	}
	if ccy == "" || ccy == kernel.ReserveCurrency || ws == nil || ws.Ledger == nil {
		return modern.ScaleUSDReal2026ToLocal(usdAmt, modern.USCPIIndex(ws, comps), 1.0)
	}
	fx := ws.Ledger.FXRates[ccy]
	if fx <= 0 {
		fx = 1.0
	}
	return modern.ScaleUSDReal2026ToLocal(usdAmt, modern.USCPIIndex(ws, comps), fx)
}

func appendCivilHistory(pc *modern.PersonComponent, rec modern.CivilLawsuitRecord) {
	pc.CivilHistory = append(pc.CivilHistory, rec)
	if len(pc.CivilHistory) > 30 {
		pc.CivilHistory = pc.CivilHistory[len(pc.CivilHistory)-30:]
	}
}

// tickCivilLawsuits settles matured civil cases on the docket and occasionally serves
// non-criminal civil claims (isolated strictly from LegalStatus).
func tickCivilLawsuits(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) bool {
	ws := ctx.State
	if ws == nil || ent == nil || pc == nil || ent.ID != ws.ActiveActorID {
		return false
	}
	changed := false

	cc, hasCC := actorCountry(ws, ctx.Components, pc.ResidenceCountryID)
	cityWageScaled := kernel.Amount(0)
	if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
		if city, okC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity); okC && city.MedianFormalWage > 0 && hasCC {
			cityWageScaled = modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		}
	}

	// 1. Resolve matured civil cases on the active docket.
	if len(pc.ActiveCivilCases) > 0 {
		remaining := make([]modern.CivilLawsuit, 0, len(pc.ActiveCivilCases))
		for _, c := range pc.ActiveCivilCases {
			if ws.Clock.Tick < c.ResolveTick {
				remaining = append(remaining, c)
				continue
			}
			changed = true
			rng := kernel.SplitRNG(ws.Seed, fmt.Sprintf("civil_verdict:%s", c.CaseID), ent.ID, ws.Clock.Tick)
			won := rng.Float64() < kernel.Clamp(c.WinOdds, 0.20, 0.88)

			var netDeltaUSD kernel.Amount
			outcome := modern.CivilOutcomeLost

			if c.Role == modern.CivilRolePlaintiff {
				if won {
					outcome = modern.CivilOutcomeWon
					netDeltaUSD = c.ClaimUSD
					if hasCC && cc.HouseholdPoolID != 0 && cc.Currency != "" {
						awardLocal := scaleUSDToLocalCivil(ws, ctx.Components, c.ClaimUSD, cc.Currency)
						if awardLocal > 0 {
							_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ent.ID, cc.Currency, awardLocal, "civil:judgment_award", true)
						}
					}
					ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]+3.0, -100, 100)
					ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-4.0, 0, 100)
					if c.Kind == modern.CivilKindDiscrimination {
						pc.DiscriminationEvidenceStreak = 0
						if c.ReinstatementEligible {
							ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]+3.0, -100, 100)
						}
					}
				} else {
					costUSD := modern.CivilLawsuitCourtCostUSD(c.ClaimUSD)
					if hasCC && cc.HouseholdPoolID != 0 && cc.Currency != "" {
						costLocal := scaleUSDToLocalCivil(ws, ctx.Components, costUSD, cc.Currency)
						bal := ws.Ledger.Balance(ent.ID, cc.Currency)
						paidLocal := costLocal
						if paidLocal > bal {
							paidLocal = bal
						}
						if paidLocal > 0 {
							_ = ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, paidLocal, "civil:court_costs", false)
						}
						fx := ws.Ledger.FXRates[cc.Currency]
						if fx <= 0 {
							fx = 1.0
						}
						netDeltaUSD = -kernel.Amount(math.Round(float64(paidLocal) / fx))
					} else {
						netDeltaUSD = -costUSD
					}
					ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+5.0, 0, 100)
				}
			} else { // CivilRoleDefendant
				if won {
					outcome = modern.CivilOutcomeWon
					ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]+2.0, -100, 100)
					ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-3.0, 0, 100)
				} else {
					outcome = modern.CivilOutcomeLost
					if hasCC && cc.HouseholdPoolID != 0 && cc.Currency != "" {
						awardLocal := scaleUSDToLocalCivil(ws, ctx.Components, c.ClaimUSD, cc.Currency)
						bal := ws.Ledger.Balance(ent.ID, cc.Currency)
						paidNow := awardLocal
						if paidNow > bal {
							paidNow = bal
						}
						if paidNow > 0 {
							_ = ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, paidNow, "civil:judgment_paid", false)
						}
						remLocal := awardLocal - paidNow
						maxPlan := cityWageScaled * 12
						if maxPlan > 0 && remLocal > maxPlan {
							remLocal = maxPlan
						}
						if remLocal >= 2_400 {
							monthlyInstall := remLocal / 24
							if monthlyInstall < 100 {
								monthlyInstall = 100
							}
							ws.Contracts.Add(kernel.Contract{
								Kind:      "civil_judgment",
								Direction: kernel.DirectionOutflow,
								Priority:  kernel.PriorityUnsecuredDebt,
								Payer:     ent.ID,
								Payee:     cc.HouseholdPoolID,
								Resource:  cc.Currency,
								Amount:    monthlyInstall,
								Source:    kernel.NewTextRef("modern.civil.contract_judgment", nil),
								CreatedAt: ws.Clock.Tick,
								ExpiresAt: ws.Clock.Tick + 24,
								Active:    true,
							})
						}
					}
					netDeltaUSD = -c.ClaimUSD
					ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+7.0, 0, 100)
					ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]-2.0, -100, 100)
					// v1.1.0 Severe malpractice verdict ($150k+) triggers 6-month professional credential suspension.
					if c.Kind == modern.CivilKindMalpractice && c.ClaimUSD >= 15_000_000 {
						suspendTag := ""
						if carM, okCM, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCM && carM.EmployerID != 0 {
							switch carM.TrackID {
							case "medicine":
								suspendTag = "licensed_md"
							case "law":
								suspendTag = "bar_admitted"
							}
						}
						if suspendTag != "" {
							if pc.SuspendedCredUntil == nil {
								pc.SuspendedCredUntil = make(map[string]kernel.Tick)
							}
							untilTick := ws.Clock.Tick + 6
							if pc.SuspendedCredUntil[suspendTag] < untilTick {
								pc.SuspendedCredUntil[suspendTag] = untilTick
								ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chronicle.credential_suspended", map[string]kernel.ParamValue{
									"Tag":    kernel.StrParam(suspendTag),
									"Months": kernel.IntParam(6),
								}), nil)
							}
						}
					}
				}
			}

			appendCivilHistory(pc, modern.CivilLawsuitRecord{
				CaseID:       c.CaseID,
				Kind:         c.Kind,
				Role:         c.Role,
				Outcome:      outcome,
				NetDeltaUSD:  netDeltaUSD,
				ResolvedTick: ws.Clock.Tick,
			})
			chronKey := "modern.chron.civil_lawsuit_lost"
			if won {
				chronKey = "modern.chron.civil_lawsuit_won"
			}
			ctx.RecordChronicle("legal", kernel.NewTextRef(chronKey, map[string]kernel.ParamValue{
				"Kind": kernel.RefParam(kernel.NewTextRef("modern.civil.kind."+c.Kind, nil)),
			}), nil)
		}
		pc.ActiveCivilCases = remaining
	}

	// 2. Quarterly non-criminal civil defendant suit triggers.
	if ws.Clock.Tick == 0 || ws.Clock.Tick%3 != 0 {
		return changed
	}
	if len(pc.ActiveCivilCases) >= modern.MaxActiveCivilCases || modern.HasPendingInterruptStorylet(ws, modern.StoryletCivilLawsuit) {
		return changed
	}
	if pc.CivilCooldowns != nil && pc.CivilCooldowns["_global"] > ws.Clock.Tick {
		return changed
	}

	hasPracticeOrHealthCare, hasDisrepairRental, hasMidLargeFirm, isPublicFigure := false, false, false, false
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okC && car.EmployerID != 0 {
		if (car.SectorID == "healthcare" || car.TrackID == "medicine" || car.TrackID == "law") && car.Rung >= 2 {
			hasPracticeOrHealthCare = true
		}
		if car.Rung >= 5 {
			isPublicFigure = true
		}
	}
	if ent.BaseStats[statReputation] >= 60 || pc.CivicOffice != nil {
		isPublicFigure = true
	}
	for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelOwns) {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindBusiness:
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](target, ctx.Components, modern.CompFirm); okF && fc.PlayerOwned {
				if fc.Archetype == modern.BizArchetypePrivatePractice &&
					(fc.LicenseTag == "licensed_md" || fc.LicenseTag == "bar_admitted" || fc.LicenseTag == "clinical_psych_licensed" || fc.LicenseTag == "vet_licensed") {
					hasPracticeOrHealthCare = true
				}
				if fc.Headcount >= 8 || fc.PublicMarketID != 0 {
					hasMidLargeFirm = true
				}
			}
		case kernel.KindProperty:
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](target, ctx.Components, modern.CompProperty); okP {
				if !prop.IsPrimary && modern.NormalizePropertyUseMode(prop) == modern.PropUseRental && prop.Condition > 0 && prop.Condition < 55 {
					hasDisrepairRental = true
				}
			}
		default:
			// Other owned entities do not generate practice, rental, or IP civil exposure.
		}
	}

	type triggerCand struct {
		kind string
		prob float64
		cd   kernel.Tick
	}
	var cands []triggerCand
	if hasPracticeOrHealthCare {
		cands = append(cands, triggerCand{kind: modern.CivilKindMalpractice, prob: 0.015, cd: 48})
	}
	if hasDisrepairRental {
		cands = append(cands, triggerCand{kind: modern.CivilKindLandlordTenant, prob: 0.022, cd: 36})
	}
	if hasMidLargeFirm {
		cands = append(cands, triggerCand{kind: modern.CivilKindIPPatent, prob: 0.014, cd: 48})
	}
	if isPublicFigure {
		cands = append(cands, triggerCand{kind: modern.CivilKindDefamationNDA, prob: 0.012, cd: 48})
	}
	if len(cands) == 0 {
		return changed
	}

	var gdpUSD float64
	var iso string
	if hasCC {
		gdpUSD = cc.GDPPerCapitaUSD
		iso = cc.ISO3
	}
	var monthlyIncUSD kernel.Amount
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okC && car.EmployerID != 0 {
		monthlyIncUSD = modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, kernel.ReserveCurrency)
	}

	rng := kernel.SplitRNG(ws.Seed, "civil_trigger", ent.ID, ws.Clock.Tick)
	for _, cand := range cands {
		if pc.CivilCooldowns != nil && pc.CivilCooldowns[cand.kind] > ws.Clock.Tick {
			continue
		}
		if rng.Float64() >= cand.prob {
			continue
		}
		claimUSD := modern.CivilLawsuitBaseClaimUSD(cand.kind, gdpUSD, monthlyIncUSD)
		settleUSD := modern.CivilLawsuitSettlementUSD(claimUSD)
		if pc.CivilCooldowns == nil {
			pc.CivilCooldowns = make(map[string]kernel.Tick)
		}
		pc.CivilCooldowns[cand.kind] = ws.Clock.Tick + cand.cd
		pc.CivilCooldowns["_global"] = ws.Clock.Tick + 18

		bodyParams := map[string]kernel.ParamValue{
			"Kind":    kernel.RefParam(kernel.NewTextRef("modern.civil.kind."+cand.kind, nil)),
			"Claim":   kernel.MoneyValParam(claimUSD, kernel.ReserveCurrency),
			"Settle":  kernel.MoneyValParam(settleUSD, kernel.ReserveCurrency),
			"Country": kernel.StrParam(iso),
		}
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%s_%d", modern.StoryletCivilLawsuit, cand.kind, ws.Clock.Tick),
			StoryletID: modern.StoryletCivilLawsuit,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ws.NextEventSeq(),
			Resource:   kernel.ResourceID(cand.kind),
			Amount:     claimUSD,
			Title:      kernel.NewTextRef("modern.story.civil_lawsuit.title", bodyParams),
			Body:       kernel.NewTextRef("modern.story.civil_lawsuit.body", bodyParams),
			Choices: []kernel.InterruptChoice{
				{ID: modern.CivilChoiceProSe, Label: kernel.NewTextRef("modern.story.civil_lawsuit.choice_prose", nil)},
				{ID: modern.CivilChoiceSettle, Label: kernel.NewTextRef("modern.story.civil_lawsuit.choice_settle", bodyParams)},
				{ID: modern.CivilChoiceLitigate, Label: kernel.NewTextRef("modern.story.civil_lawsuit.choice_litigate", bodyParams)},
			},
		})
		return true
	}
	return changed
}
