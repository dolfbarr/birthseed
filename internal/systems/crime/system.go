package crime

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// System handles illicit heat decay, solo underground rackets, delayed T2/T3 investigations,
// high-heat enforcement stings, and restrictive public-expression enforcement citations.
type System struct {
	capPoolID           kernel.EntityID
	contentFilter       string
	leaveOutFrightening bool
}

// SetContentFilter configures classroom mode (suppresses criminal rackets, victimization, and syndicate escalation).
func (s *System) SetContentFilter(mode string) {
	if s == nil {
		return
	}
	if mode == "classroom" {
		s.contentFilter = "classroom"
	} else {
		s.contentFilter = "standard"
	}
}

// SetLeaveOutFrightening suppresses frightening violent victimization, citations, and syndicate retaliation.
func (s *System) SetLeaveOutFrightening(v bool) {
	if s != nil {
		s.leaveOutFrightening = v
	}
}

// New constructs the criminal operations & enforcement tick system.
func New(capPoolID kernel.EntityID) *System {
	return &System{capPoolID: capPoolID}
}

func (*System) Name() string        { return "modern:crime" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Subscribe attaches currency redenomination and firm bankruptcy listeners.
func (s *System) Subscribe(bus *kernel.EventBus) {
	if bus == nil {
		return
	}
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
	bus.Subscribe(modern.EventFirmBankrupt, s.onFirmBankrupt)
	bus.Subscribe(modern.EventSecretExposed, s.onSecretExposed)
}

func (*System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 || ctx == nil || ctx.State == nil {
		return nil
	}
	ws := ctx.State
	scaleSyndicateBribesOnRedenom(ws, ctx.Components, p.Currency, p.Factor)
	if p.Currency != ws.ReserveCurrency() {
		return nil
	}
	scaleTaintedFirmsOnRedenom(ws, ctx.Components, p.Factor)
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil {
			continue
		}
		pc, has, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !has || pc.DirtyProceedsUSD <= 0 {
			continue
		}
		if scaled, mErr := kernel.MulDiv(pc.DirtyProceedsUSD, 1, p.Factor); mErr == nil {
			pc.DirtyProceedsUSD = maxAmt(scaled, 100)
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
		}
	}
	return nil
}

func (*System) onFirmBankrupt(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.FirmBankruptPayload)
	if !ok || ctx == nil || ctx.State == nil {
		return nil
	}
	deactivateFirmSyndicateRackets(ctx.State, ctx.Components, p.FirmID)
	return nil
}

// Tick runs monthly crime heat decay, active racket cashflows/exposure, delayed tails, and public-expression citations.
func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws == nil {
		return nil
	}

	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pcPtr, hasPC, err := kernel.BorrowComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !hasPC || pcPtr.AgeYears < 16 {
			continue
		}
		if pcPtr.IllicitHeat <= 0 && ent.ID != ws.ActiveActorID {
			continue
		}
		pc := *pcPtr
		changed := false

		// 1. Monthly IllicitHeat decay for all persons with nonzero heat.
		if pc.IllicitHeat > 0 {
			decay := 1.5
			switch {
			case pc.LegalStatus == modern.LegalStatusIncarcerated:
				decay = 3.0
			case pc.RacketActive:
				decay = 0.5
			}
			pc.IllicitHeat = kernel.Clamp(pc.IllicitHeat-decay, 0, 100)
			changed = true
		}

		// 2. Player-specific active criminal paths, delayed investigations, stings & citations.
		if ent.ID != ws.ActiveActorID {
			if changed {
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
					return err
				}
			}
			continue
		}

		cc, city, hasGeo := actorGeoContext(ws, ctx.Components, pc)
		gov := modern.EffectiveCountryGovernance(cc)
		fx := 1.0
		if hasGeo && ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
			fx = ws.Ledger.FXRates[cc.Currency]
		}
		hasFront := hasActiveBusinessFront(ws, ent.ID)
		_, priorFelonies := modern.CountActiveConvictions(pc.CriminalRecord)
		offshoreOK := pc.OffshoreBalanceUSD >= 5_000_000

		classroom := s.contentFilter == "classroom"
		leaveOutFright := s.leaveOutFrightening

		// 2a. Solo Underground Racket recurring loop (suppressed in classroom mode).
		if pc.RacketActive {
			changed = true
			if classroom {
				pc.RacketActive = false
			} else if pc.LegalStatus == modern.LegalStatusIncarcerated || pc.LegalStatus == modern.LegalStatusArrested {
				pc.RacketActive = false
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.racket_toggled", nil), nil)
			} else if hasGeo && cc.HouseholdPoolID != 0 {
				rngPay := kernel.SplitRNG(ws.Seed, "racket_payout", ent.ID, ws.Clock.Tick)
				mult := (1.20 + rngPay.Float64()*1.30) * modern.CivicTaskforceRacketMult(cc, ws.Clock.Tick)
				if city.LocalPolicingBonusUntil > ws.Clock.Tick {
					mult *= 0.90
				}
				baseWageLocal := modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
				if baseWageLocal <= 0 {
					baseWageLocal = kernel.Amount(math.Round(350_000 * fx))
				}
				payoutLocal := kernel.Amount(math.Round(float64(baseWageLocal) * mult))
				if payoutLocal < 50_000 {
					payoutLocal = 50_000
				}
				if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ent.ID, cc.Currency, payoutLocal, "crime:racket_income", true); err != nil {
					return err
				}
				payoutUSD := kernel.Amount(math.Round(float64(payoutLocal) / fx))
				if payoutUSD < 10_000 {
					payoutUSD = 10_000
				}
				pc.DirtyProceedsUSD += payoutUSD
				pc.IllicitHeat = kernel.Clamp(pc.IllicitHeat+5.0, 0, 100)
				pc.UnderworldRep = kernel.Clamp(pc.UnderworldRep+2.0, 0, 100)

				rktDef, _ := modern.OffenseDefByID(modern.OffenseUndergroundRkt)
				_, activeConv := modern.CountActiveConvictions(pc.CriminalRecord)
				effClear := gov.EnforcementClearanceMult
				if cc.AntiCorruptionUntilTick > ws.Clock.Tick {
					effClear += 0.10
				}
				if city.LocalPolicingBonusUntil > ws.Clock.Tick {
					effClear += 0.08
				}
				detOdds := modern.ComputeOffenseDetectionOdds(modern.OffenseDetectionInput{
					Def:               rktDef,
					Innate:            pc.Innate,
					ClearanceMult:     effClear,
					IllicitHeat:       pc.IllicitHeat,
					ActiveConvictions: activeConv,
					StakeUSD:          payoutUSD,
					HasBizFront:       hasFront,
					LegalDefenseTier:  pc.LegalDefenseTier,
					OffshoreCustodyOK: offshoreOK,
				})
				rngBust := kernel.SplitRNG(ws.Seed, "racket_bust", ent.ID, ws.Clock.Tick)
				if rngBust.Float64() < detOdds.FinalOdds && pc.PendingCase == nil && !modern.HasPendingInterruptStorylet(ws, modern.StoryletCriminalArrestBooking) {
					illicitUSD := maxAmt(payoutUSD*2, 500_000)
					pc.RacketActive = false
					pc.LegalStatus = modern.LegalStatusArrested
					lc := modern.BuildLegalCase(rngBust, ws.Clock.Tick, modern.OffenseUndergroundRkt, modern.OffenseClassFelOrganized, cc.ISO3, illicitUSD, priorFelonies, gov, false)
					pc.PendingCase = &lc
					intr := modern.BuildArrestBookingInterrupt(ws.Clock.Tick, lc)
					intr.EventSeq = ws.NextEventSeq()
					ws.EnqueueInterrupt(intr)
					ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.crime_arrested", map[string]kernel.ParamValue{
						"Op": kernel.RefParam(kernel.NewTextRef("modern.crime.offense."+modern.OffenseUndergroundRkt, nil)),
					}), nil)
				}
			}
		}

		// 2b. Delayed T2/T3 white-collar / fencing investigation tails (suppressed in classroom mode).
		if !classroom && len(pc.DelayedInvestigations) > 0 {
			kept := pc.DelayedInvestigations[:0]
			triggered := false
			for i, inv := range pc.DelayedInvestigations {
				if ws.Clock.Tick > inv.ExpiresTick {
					changed = true
					continue
				}
				if !triggered && pc.PendingCase == nil &&
					pc.LegalStatus != modern.LegalStatusIncarcerated &&
					pc.LegalStatus != modern.LegalStatusArrested &&
					!modern.HasPendingInterruptStorylet(ws, modern.StoryletCriminalArrestBooking) {
					clr := gov.EnforcementClearanceMult
					if clr <= 0 {
						clr = 1.0
					}
					pTick := modern.AnnualToTickHazard(inv.AnnualHazard, 12) * clr
					if pc.LegalDefenseTier >= 2 {
						pTick *= 0.75
					}
					pTick = kernel.Clamp(pTick, 0.002, 0.45)
					rngInv := kernel.SplitRNG(ws.Seed, fmt.Sprintf("crime_tail_%d_%s", i, inv.OffenseID), ent.ID, ws.Clock.Tick)
					if rngInv.Float64() < pTick {
						triggered = true
						changed = true
						pc.LegalStatus = modern.LegalStatusArrested
						lc := modern.BuildLegalCase(rngInv, ws.Clock.Tick, inv.OffenseID, inv.Class, cc.ISO3, inv.IllicitUSD, priorFelonies, gov, false)
						pc.PendingCase = &lc
						intr := modern.BuildArrestBookingInterrupt(ws.Clock.Tick, lc)
						intr.EventSeq = ws.NextEventSeq()
						ws.EnqueueInterrupt(intr)
						ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.crime_arrested", map[string]kernel.ParamValue{
							"Op": kernel.RefParam(kernel.NewTextRef("modern.crime.offense."+inv.OffenseID, nil)),
						}), nil)
						continue
					}
				}
				kept = append(kept, inv)
			}
			pc.DelayedInvestigations = kept
		}

		// 2c. Proactive high-heat sting (IllicitHeat >= 65; suppressed in classroom mode).
		if !classroom && pc.IllicitHeat >= 65 && pc.PendingCase == nil &&
			pc.LegalStatus != modern.LegalStatusIncarcerated &&
			pc.LegalStatus != modern.LegalStatusArrested &&
			!modern.HasPendingInterruptStorylet(ws, modern.StoryletCriminalArrestBooking) {
			clr := gov.EnforcementClearanceMult
			if clr <= 0 {
				clr = 1.0
			}
			stingP := kernel.Clamp((pc.IllicitHeat-60.0)*0.0025*clr, 0.01, 0.12)
			rngSting := kernel.SplitRNG(ws.Seed, "crime_heat_sting", ent.ID, ws.Clock.Tick)
			if rngSting.Float64() < stingP {
				illicitUSD := maxAmt(500_000, pc.DirtyProceedsUSD/2)
				pc.LegalStatus = modern.LegalStatusArrested
				lc := modern.BuildLegalCase(rngSting, ws.Clock.Tick, modern.OffenseFenceGoods, modern.OffenseClassFelProperty, cc.ISO3, illicitUSD, priorFelonies, gov, false)
				pc.PendingCase = &lc
				intr := modern.BuildArrestBookingInterrupt(ws.Clock.Tick, lc)
				intr.EventSeq = ws.NextEventSeq()
				ws.EnqueueInterrupt(intr)
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.crime_arrested", map[string]kernel.ParamValue{
					"Op": kernel.RefParam(kernel.NewTextRef("modern.crime.offense."+modern.OffenseFenceGoods, nil)),
				}), nil)
				changed = true
			}
		}

		// 2d. v0.13.1 non-discreet identity public-expression citation in restrictive jurisdictions
		// (suppressed under classroom / leaveOutFrightening).
		if !classroom && !leaveOutFright && pc.AgeYears >= 18 && hasGeo && pc.LegalStatus == modern.LegalStatusClean && pc.PendingCase == nil &&
			ws.StoryletCooldowns[modern.StoryletPublicExpressionCitation] <= ws.Clock.Tick &&
			ws.StoryletCooldowns[modern.StoryletIdentityExpressionCitation] <= ws.Clock.Tick &&
			ws.StoryletCooldowns[modern.StoryletIdentityPoliceInvestigationWarn] <= ws.Clock.Tick &&
			!modern.HasPendingInterruptStorylet(ws, modern.StoryletPublicExpressionCitation) &&
			!modern.HasPendingInterruptStorylet(ws, modern.StoryletIdentityExpressionCitation) &&
			!modern.HasPendingInterruptStorylet(ws, modern.StoryletIdentityPoliceInvestigationWarn) &&
			!hasActiveSameSexPartner(ws, ctx.Components, ent, pc) {
			cityDefID := ""
			if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
				cityDefID = cEnt.DefID
			}
			discreet, openlyVisible := isActorDiscreetAndOptedIn(ws, ent, pc)
			if openlyVisible && modern.IsPublicExpressionExposed(cc.ISO3, cityDefID, pc.BiologicalSex, pc.GenderIdentity, pc.RomanticOrientation, discreet) {
				rngPub := kernel.SplitRNG(ws.Seed, "public_expr_cite", ent.ID, ws.Clock.Tick)
				if rngPub.Float64() < modern.AnnualToTickHazard(0.18, 12) {
					ws.StoryletCooldowns[modern.StoryletPublicExpressionCitation] = ws.Clock.Tick + 12
					ws.StoryletCooldowns[modern.StoryletIdentityExpressionCitation] = ws.Clock.Tick + 12
					ws.EnqueueInterrupt(kernel.PendingInterrupt{
						ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletPublicExpressionCitation, ws.Clock.Tick),
						StoryletID: modern.StoryletPublicExpressionCitation,
						Tick:       ws.Clock.Tick,
						PhaseOrder: int(kernel.PhasePlayer),
						EventSeq:   ws.NextEventSeq(),
						Title:      kernel.NewTextRef("modern.story.public_expression_citation.title", nil),
						Body:       kernel.NewTextRef("modern.story.public_expression_citation.body", nil),
						Choices: []kernel.InterruptChoice{
							{ID: "go_discreet", Label: kernel.NewTextRef("modern.story.public_expression_citation.discreet", nil)},
							{ID: "pay_fine", Label: kernel.NewTextRef("modern.story.public_expression_citation.fine", nil)},
							{ID: "contest_charge", Label: kernel.NewTextRef("modern.story.public_expression_citation.contest", nil)},
						},
					})
					ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.public_expression_cited", nil), nil)
					changed = true
				}
			}
		}

		// 2e. Schema v3 ambient crime victimization (log-odds age/city/policing/lifestyle stratified with separate channels).
		if !classroom && ent.ID == ws.ActiveActorID && hasGeo && pc.AgeYears >= 16 && pc.LegalStatus != modern.LegalStatusIncarcerated &&
			(cc.PropertyVictimizationRate > 0 || cc.ViolentVictimizationRate > 0) {
			agg := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, ent.ID, nil, nil, &pc, nil)
			var vicFactors []modern.LogOddsFactor
			if agg.CrimeHazardDiscount > 0 {
				vicFactors = append(vicFactors, modern.LogOddsFactor{LabelKey: "modern.odds.security", LogOddsDelta: -kernel.Clamp(agg.CrimeHazardDiscount*2.0, 0, 1.4)})
			}
			if city.LocalPolicingBonusUntil > ws.Clock.Tick {
				vicFactors = append(vicFactors, modern.LogOddsFactor{LabelKey: "modern.odds.policing", LogOddsDelta: -0.35})
			}
			if pc.LifestyleTier == modern.LifestyleLuxury || pc.LifestyleTier == modern.LifestyleUltra {
				vicFactors = append(vicFactors, modern.LogOddsFactor{LabelKey: "modern.odds.neighborhood", LogOddsDelta: -0.30})
			} else if pc.HousingMode == modern.HousingEmergency {
				vicFactors = append(vicFactors, modern.LogOddsFactor{LabelKey: "modern.odds.shelter", LogOddsDelta: 0.65})
			}
			if city.Population >= 2_000_000 {
				vicFactors = append(vicFactors, modern.LogOddsFactor{LabelKey: "modern.odds.metro", LogOddsDelta: 0.25})
			}
			if pc.AgeYears >= 16 && pc.AgeYears <= 25 {
				vicFactors = append(vicFactors, modern.LogOddsFactor{LabelKey: "modern.odds.youth_exposure", LogOddsDelta: 0.35})
			} else if pc.AgeYears >= 55 {
				vicFactors = append(vicFactors, modern.LogOddsFactor{LabelKey: "modern.odds.older_exposure", LogOddsDelta: -0.45})
			}

			rngVic := kernel.SplitRNG(ws.Seed, "ambient_crime_victim", ent.ID, ws.Clock.Tick)
			if cc.PropertyVictimizationRate > 0 && ws.StoryletCooldowns["crime_victim_prop_cd"] <= ws.Clock.Tick {
				propAnn := modern.ComputeLogOddsProb(kernel.Clamp(cc.PropertyVictimizationRate*0.50, 0.002, 0.35), vicFactors, 0.001, 0.40)
				if rngVic.Float64() < modern.AnnualToTickHazard(propAnn, 12) {
					ws.StoryletCooldowns["crime_victim_prop_cd"] = ws.Clock.Tick + 18
					ent.BaseStats["core:stat:stress"] = kernel.Clamp(ent.BaseStats["core:stat:stress"]+2.5, 0, 100)
					cash := ws.Ledger.Balance(ent.ID, cc.Currency)
					if cash > 0 && cc.HouseholdPoolID != 0 {
						scaledW := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
						capLoss := (scaledW * 35) / 100
						loss := (cash * 3) / 100
						if capLoss > 0 && loss > capLoss {
							loss = capLoss
						}
						if loss > cash {
							loss = cash
						}
						if loss > 0 {
							_ = ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, loss, "crime:property_theft", false)
						}
					}
					ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.crime_victim_property", map[string]kernel.ParamValue{
						"City": kernel.EntityParam(pc.ResidenceCityID),
					}), nil)
				}
			}
			if !leaveOutFright && cc.ViolentVictimizationRate > 0 && ws.StoryletCooldowns["crime_victim_viol_cd"] <= ws.Clock.Tick {
				violAnn := modern.ComputeLogOddsProb(kernel.Clamp(cc.ViolentVictimizationRate*0.65, 0.001, 0.25), vicFactors, 0.0005, 0.30)
				if rngVic.Float64() < modern.AnnualToTickHazard(violAnn, 12) {
					ws.StoryletCooldowns["crime_victim_viol_cd"] = ws.Clock.Tick + 24
					ent.BaseStats["core:stat:health"] = kernel.Clamp(ent.BaseStats["core:stat:health"]-4.0, 5, 100)
					ent.BaseStats["core:stat:stress"] = kernel.Clamp(ent.BaseStats["core:stat:stress"]+4.5, 0, 100)
					ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.crime_victim_violent", map[string]kernel.ParamValue{
						"City": kernel.EntityParam(pc.ResidenceCityID),
					}), nil)
				}
			}
		}

		if !classroom && !leaveOutFright {
			synChangedPC, errSyn := tickSyndicateProfile(ctx, ws, ent, &pc, cc, city, gov, hasGeo, fx)
			if errSyn != nil {
				return errSyn
			}
			if synChangedPC {
				changed = true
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

func actorGeoContext(ws *kernel.WorldState, reg *kernel.ComponentRegistry, pc modern.PersonComponent) (modern.CountryComponent, modern.CityComponent, bool) {
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cEnt == nil {
		return modern.CountryComponent{}, modern.CityComponent{}, false
	}
	cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
	if !okC {
		return modern.CountryComponent{}, modern.CityComponent{}, false
	}
	var city modern.CityComponent
	if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
		city, _, _ = kernel.GetComponent[modern.CityComponent](ciEnt, reg, modern.CompCity)
	}
	return cc, city, true
}

func hasActiveBusinessFront(ws *kernel.WorldState, actorID kernel.EntityID) bool {
	if ws == nil || ws.Graph == nil || actorID == 0 {
		return false
	}
	for _, e := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		bEnt := ws.Entities.Get(e.To)
		if bEnt != nil && bEnt.Alive && (bEnt.Kind == kernel.KindBusiness || bEnt.Kind == kernel.KindFirm) {
			return true
		}
	}
	return false
}

func hasActiveSameSexPartner(ws *kernel.WorldState, reg *kernel.ComponentRegistry, actor *kernel.Entity, pc modern.PersonComponent) bool {
	if ws == nil || ws.Graph == nil || reg == nil || actor == nil {
		return false
	}
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, rel := range ws.Graph.Outgoing(actor.ID, kind) {
			st := modern.RelationStage(rel)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
				continue
			}
			other := ws.Entities.Get(rel.OtherEnd(actor.ID))
			if other == nil || !other.Alive {
				continue
			}
			if opc, okO, _ := kernel.GetComponent[modern.PersonComponent](other, reg, modern.CompPerson); okO && modern.IsSameSexCouple(pc, opc) {
				return true
			}
		}
	}
	return false
}

func isActorDiscreetAndOptedIn(ws *kernel.WorldState, actor *kernel.Entity, pc modern.PersonComponent) (discreet, openlyVisible bool) {
	if actor == nil {
		return false, false
	}
	if actor.Tags["discreet_mode"] {
		return true, false
	}
	optOut := actor.Tags["discreet_opt_out"] || (pc.TransitionState != "" && pc.TransitionState != modern.TransitionNone)
	if ws != nil && ws.Graph != nil {
		for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
			for _, e := range ws.Graph.Outgoing(actor.ID, kind) {
				st := modern.RelationStage(e)
				if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
					continue
				}
				if slices.Contains(e.Tags, "discreet_mode") {
					return true, false
				}
				if slices.Contains(e.Tags, "discreet_opt_out") {
					optOut = true
				}
			}
		}
	}
	return false, optOut
}

func maxAmt(a, b kernel.Amount) kernel.Amount {
	if a >= b {
		return a
	}
	return b
}
