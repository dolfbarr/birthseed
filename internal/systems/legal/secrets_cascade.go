package legal

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (s *System) onSecretExposed(ctx *kernel.TickContext, ev kernel.Event) error {
	p, ok := ev.Payload.(modern.SecretExposedPayload)
	if !ok || ctx == nil || ctx.State == nil || p.SubjectID == 0 {
		return nil
	}
	ws := ctx.State
	ent := ws.Entities.Get(p.SubjectID)
	if ent == nil || !ent.Alive || ent.Kind != kernel.KindPerson {
		return nil
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
	if !hasPC {
		return nil
	}
	var cc modern.CountryComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		cc, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	}
	if cc.Currency == "" {
		cc.Currency = kernel.ReserveCurrency
	}
	if cc.CPIIndex <= 0 {
		cc.CPIIndex = 1.0
	}

	preemptMult := 1.0
	if p.Preemptive {
		preemptMult = 0.55
	}
	evTier := modern.EvidenceWeak
	if p.EvidenceStrength >= 70 {
		evTier = modern.EvidenceStrong
	} else if p.EvidenceStrength >= 35 {
		evTier = modern.EvidenceModerate
	}

	switch p.Kind {
	case modern.SecretKindUndeclaredOffshore:
		if p.StatuteExpired {
			return nil
		}
		riskAdd := kernel.Clamp((25.0+p.Severity*0.20)*preemptMult, 10, 45)
		pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+riskAdd, 0, 100)
		_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
		if ctx.Bus != nil {
			penUSD := max(minEnforcementFineUSD, kernel.Amount(math.Round(float64(p.IllicitAmountUSD)*0.30*preemptMult)))
			penLocal := modern.ConvertCurrencyFX(ws, penUSD, kernel.ReserveCurrency, cc.Currency)
			ctx.Bus.Emit(kernel.Event{
				Type: modern.EventTaxAudit,
				Tick: ws.Clock.Tick,
				Payload: modern.TaxAuditPayload{
					PersonID:   p.SubjectID,
					CountryID:  pc.ResidenceCountryID,
					Currency:   cc.Currency,
					PenaltyAmt: penLocal,
				},
			})
		}

	case modern.SecretKindInsiderTrading, modern.SecretKindAccountingFraud:
		if p.StatuteExpired {
			return nil
		}
		baseUSD := max(kernel.Amount(2_500_000), p.IllicitAmountUSD)
		fineMult := (1.0 + (p.Severity/100.0)*1.5) * preemptMult
		fineUSD := kernel.Amount(math.Round(float64(baseUSD) * fineMult))
		fineLocal := modern.ConvertCurrencyFX(ws, fineUSD, kernel.ReserveCurrency, cc.Currency)
		if fineLocal > 0 && cc.TreasuryID != 0 {
			cash := ws.Ledger.Balance(ent.ID, cc.Currency)
			payNow := min(cash, fineLocal)
			if payNow > 0 {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.TreasuryID, cc.Currency, cc.Currency, payNow, 10_000_000_000, "legal:sec_fine")
			}
			rem := fineLocal - payNow
			if rem > 0 {
				monthly := max(kernel.Amount(100), rem/24)
				ws.Contracts.Add(kernel.Contract{
					Kind:      "sec_fine_installment",
					Direction: kernel.DirectionOutflow,
					Priority:  kernel.PriorityTax,
					Payer:     ent.ID,
					Payee:     cc.TreasuryID,
					Resource:  cc.Currency,
					Amount:    monthly,
					Active:    true,
					CreatedAt: ws.Clock.Tick,
					ExpiresAt: ws.Clock.Tick + 24,
				})
				ws.Contracts.RebuildIndexes()
			}
		}
		pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+25*preemptMult, 0, 100)
		_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
		if p.EvidenceStrength >= 60 && !p.Preemptive && pc.PendingCase == nil && pc.LegalStatus != modern.LegalStatusIncarcerated {
			offID := modern.OffenseInsiderTrading
			if p.Kind == modern.SecretKindAccountingFraud {
				offID = modern.OffenseEmbezzlement
			}
			gov := modern.EffectiveCountryGovernance(cc)
			lc := modern.BuildLegalCase(kernel.SplitRNG(ws.Seed, "secrets:legal_case:"+p.SecretID, ent.ID, ws.Clock.Tick), ws.Clock.Tick, offID, modern.OffenseClassFelWhiteCol, cc.ISO3, fineUSD, len(pc.CriminalRecord), gov, false)
			lc.EvidenceStrength = evTier
			pc.PendingCase = &lc
			pc.LegalStatus = modern.LegalStatusIndicted
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
			if ent.ID == ws.ActiveActorID {
				ws.PendingInterrupts = append(ws.PendingInterrupts, modern.BuildArrestBookingInterrupt(ws.Clock.Tick, lc))
			}
		}
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.secret_sec_fine", map[string]kernel.ParamValue{
			"Amount": kernel.MoneyValParam(fineLocal, cc.Currency),
		}), nil)

	case modern.SecretKindTradeSecretTheft:
		if len(pc.ActiveCivilCases) < modern.MaxActiveCivilCases {
			baseClaim := modern.CivilLawsuitBaseClaimUSD(modern.CivilKindIPPatent, cc.GDPPerCapitaUSD, 0)
			claimUSD := kernel.Amount(math.Round(float64(baseClaim) * preemptMult))
			settleUSD := modern.CivilLawsuitSettlementUSD(claimUSD)
			cRec := modern.CivilLawsuit{
				CaseID:        fmt.Sprintf("civil_secret_%s_%d", p.SecretID, ws.Clock.Tick),
				Kind:          modern.CivilKindIPPatent,
				Role:          modern.CivilRoleDefendant,
				CountryISO3:   cc.ISO3,
				ClaimUSD:      claimUSD,
				SettlementUSD: settleUSD,
				FiledTick:     ws.Clock.Tick,
				ResolveTick:   ws.Clock.Tick + modern.CivilCaseDurationTicks,
				WinOdds:       0.35,
			}
			pc.ActiveCivilCases = append(pc.ActiveCivilCases, cRec)
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
			if ent.ID == ws.ActiveActorID {
				bodyParams := map[string]kernel.ParamValue{
					"Kind":    kernel.RefParam(kernel.NewTextRef("modern.civil.kind."+modern.CivilKindIPPatent, nil)),
					"Claim":   kernel.MoneyValParam(claimUSD, kernel.ReserveCurrency),
					"Settle":  kernel.MoneyValParam(settleUSD, kernel.ReserveCurrency),
					"Country": kernel.StrParam(cc.ISO3),
				}
				ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
					ID:         fmt.Sprintf("%s_%s_%d", modern.StoryletCivilLawsuit, cRec.CaseID, ws.Clock.Tick),
					StoryletID: modern.StoryletCivilLawsuit,
					Tick:       ws.Clock.Tick,
					PhaseOrder: int(kernel.PhaseEvents),
					Title:      kernel.NewTextRef("modern.story.civil_lawsuit.title", bodyParams),
					Body:       kernel.NewTextRef("modern.story.civil_lawsuit.body", bodyParams),
					TargetID:   p.RelatedEntityID,
					Resource:   kernel.ResourceID(modern.CivilKindIPPatent),
					Amount:     claimUSD,
					Choices: []kernel.InterruptChoice{
						{ID: modern.CivilChoiceProSe, Label: kernel.NewTextRef("modern.story.civil_lawsuit.choice_prose", nil)},
						{ID: modern.CivilChoiceSettle, Label: kernel.NewTextRef("modern.story.civil_lawsuit.choice_settle", bodyParams)},
						{ID: modern.CivilChoiceLitigate, Label: kernel.NewTextRef("modern.story.civil_lawsuit.choice_litigate", bodyParams)},
					},
				})
			}
		}

	case modern.SecretKindUnsolvedOffense:
		if p.StatuteExpired || pc.PendingCase != nil || pc.LegalStatus == modern.LegalStatusIncarcerated {
			return nil
		}
		fineUSD := max(minEnforcementFineUSD, kernel.Amount(math.Round(float64(p.IllicitAmountUSD)*preemptMult)))
		gov := modern.EffectiveCountryGovernance(cc)
		lc := modern.BuildLegalCase(kernel.SplitRNG(ws.Seed, "secrets:legal_unsolved:"+p.SecretID, ent.ID, ws.Clock.Tick), ws.Clock.Tick, modern.OffenseShellTaxFraud, modern.OffenseClassFelWhiteCol, cc.ISO3, fineUSD, len(pc.CriminalRecord), gov, false)
		lc.EvidenceStrength = evTier
		pc.PendingCase = &lc
		pc.LegalStatus = modern.LegalStatusIndicted
		_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
		if ent.ID == ws.ActiveActorID {
			ws.PendingInterrupts = append(ws.PendingInterrupts, modern.BuildArrestBookingInterrupt(ws.Clock.Tick, lc))
		}

	case modern.SecretKindInformantIdentity:
		if syn, hasSyn, _ := kernel.GetComponent[modern.SyndicateProfileComponent](ent, ctx.Components, modern.CompSyndicate); hasSyn {
			if syn.InWitnessProtection {
				syn.ProtocolBroken = true
			} else {
				syn.MarkedTraitor = true
				syn.Investigation.InformantTestifying = true
			}
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompSyndicate, syn)
		}

	default:
	}
	return nil
}
