package politics

import (
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (s *System) tickActorCivicOffice(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws == nil || ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return nil
	}
	pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !hasPC {
		return err
	}
	// v2.19.0 I4: Everyday Jury Duty civic summons for adult citizens (36m cooldown).
	if actor.Alive && pc.AgeYears >= 18 && pc.AgeYears <= 72 && pc.LegalStatus == modern.LegalStatusClean &&
		len(ws.PendingInterrupts) == 0 && (pc.LastJuryDutyTick == 0 || ws.Clock.Tick-pc.LastJuryDutyTick >= 36) &&
		pc.ResidenceCountryID != 0 && pc.ResidenceCountryID == pc.CitizenshipCountryID {
		if rEnt := ws.Entities.Get(pc.ResidenceCountryID); rEnt != nil {
			if rcc, okRC, _ := kernel.BorrowComponent[modern.CountryComponent](rEnt, ctx.Components, modern.CompCountry); okRC && rcc.RuleOfLaw >= 45 {
				jRNG := kernel.SplitRNG(ws.Seed, "civic_jury_v2190", actor.ID, ws.Clock.Tick)
				if jRNG.Float64() < 0.004 {
					pc.LastJuryDutyTick = ws.Clock.Tick
					_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
					ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
						ID:         "v2190_jury_" + rcc.ISO3,
						StoryletID: modern.StoryletCivicJuryDuty,
						Title:      kernel.NewTextRef("modern.storylet.v2190_civic_jury_duty.title", nil),
						Body:       kernel.NewTextRef("modern.storylet.v2190_civic_jury_duty.body", nil),
						Choices: []kernel.InterruptChoice{
							{ID: "serve_jury", Label: kernel.NewTextRef("modern.storylet.v2190_civic_jury_duty.c_serve", nil)},
							{ID: "request_deferral", Label: kernel.NewTextRef("modern.storylet.v2190_civic_jury_duty.c_defer", nil)},
							{ID: "skip_summons", Label: kernel.NewTextRef("modern.storylet.v2190_civic_jury_duty.c_skip", nil)},
						},
					})
				}
			}
		}
	}
	if pc.CivicOffice == nil {
		return nil
	}
	co := pc.CivicOffice
	cEnt := ws.Entities.Get(co.CountryID)
	if cEnt == nil {
		return nil
	}
	cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	if !hasCC {
		return nil
	}
	prof := modern.EffectiveCountryCivic(cc)
	changed := false

	// 1. Vacate office/campaign cleanly if dead, emigrated, stripped of citizenship, or arrested/incarcerated.
	hasCit := pc.CitizenshipCountryID == co.CountryID || (co.CountryISO3 != "" && slices.Contains(pc.CitizenshipISO3s, co.CountryISO3))
	inCustody := pc.LegalStatus == modern.LegalStatusIncarcerated ||
		pc.LegalStatus == modern.LegalStatusArrested ||
		pc.LegalStatus == modern.LegalStatusFugitive ||
		pc.LegalStatus == modern.LegalStatusIndicted
	if !actor.Alive || pc.ResidenceCountryID != co.CountryID || !hasCit || inCustody {
		if err := refundCampaignWarChest(ws, cc, co); err != nil {
			return err
		}
		if co.Rung > 0 || co.CampaignActive {
			titleKey := co.TitleKey
			if titleKey == "" {
				titleKey = modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, co.Rung, co.OfficeRole, co.CabinetPortfolio)
			}
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_vacated", map[string]kernel.ParamValue{
				"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
			}), nil)
			co.Rung = 0
			co.OfficeRole = ""
			co.CabinetPortfolio = ""
			co.TitleKey = ""
			co.CampaignActive = false
			co.CampaignTargetRung = 0
			co.CampaignTargetRole = ""
			co.CampaignTargetPortfolio = ""
			co.CampaignResolveTick = 0
			co.CampaignOpposition = false
			co.CampaignBoostLogOdds = 0
			co.CampaignRivalIDs = nil
			changed = true
		}
		if changed {
			return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
		return nil
	}

	var city modern.CityComponent
	if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
		city, _, _ = kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity)
	}
	fx := 1.0
	if ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
		fx = ws.Ledger.FXRates[cc.Currency]
	}
	wageLocal := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	if wageLocal <= 0 {
		wageLocal = kernel.Amount(math.Round(350_000 * fx))
	}

	gdp := cEnt.BaseStats["modern:stat:gdp_growth"]
	infl := cEnt.BaseStats["modern:stat:inflation"]
	unemp := cEnt.BaseStats["modern:stat:unemployment"]
	stab := cEnt.BaseStats["modern:stat:stability"]
	rep := actor.BaseStats["core:stat:reputation"]

	// 2. Monthly public office salary (Treasury -> Actor, SFC conserved) & approval drift.
	if co.Rung >= 1 && cc.TreasuryID != 0 {
		sal := kernel.Amount(math.Round(float64(wageLocal) * modern.CivicRoleSalaryMult(co.OfficeRole, co.Rung)))
		if sal > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, actor.ID, cc.Currency, sal, "politics:civic_salary", true); err != nil {
				return err
			}
			modern.WithholdIncomeTaxWithReason(ws, ctx.Components, actor.ID, pc, cc.Currency, sal, true, pc.ResidenceCountryID, "tax:civic_income_tax")
		}
		drift := 1.2*(gdp*100.0-1.5) - 0.8*(infl*100.0-2.5) + 0.04*(rep-50.0) - 0.14*co.ScandalHeat
		if city.LocalPolicingBonusUntil > ws.Clock.Tick {
			drift += 0.35
		}
		co.ApprovalRating = kernel.Clamp(co.ApprovalRating+drift*0.25, 5, 95)
		changed = true
	}

	// 2b. v2.20.0 J4: Monthly Post-Presidency statutory pension (Treasury -> Actor) & memoir royalties (Pool -> Actor), SFC conserved.
	if co.Rung == 0 && co.PostOffice != nil {
		po := co.PostOffice
		if po.PensionActive && po.MonthlyPensionLocal > 0 && cc.TreasuryID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, actor.ID, cc.Currency, po.MonthlyPensionLocal, "politics:ex_leader_pension", true); err != nil {
				return err
			}
			modern.WithholdIncomeTaxWithReason(ws, ctx.Components, actor.ID, pc, cc.Currency, po.MonthlyPensionLocal, false, pc.ResidenceCountryID, "tax:ex_leader_pension")
		}
		if po.MemoirRemainingMonths > 0 && po.MemoirMonthlyRoyalty > 0 && cc.HouseholdPoolID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, po.MemoirMonthlyRoyalty, "politics:memoir_royalty", true); err != nil {
				return err
			}
			modern.WithholdIncomeTaxWithReason(ws, ctx.Components, actor.ID, pc, cc.Currency, po.MemoirMonthlyRoyalty, false, pc.ResidenceCountryID, "tax:memoir_royalty")
			po.MemoirRemainingMonths--
			changed = true
		}
	}

	// 3. Resolve scheduled election/appointment campaign.
	if co.CampaignActive && ws.Clock.Tick >= co.CampaignResolveTick {
		targetRung := co.CampaignTargetRung
		if targetRung < 1 || targetRung > 5 {
			targetRung = 1
		}
		targetRole := co.CampaignTargetRole
		targetPortfolio := co.CampaignTargetPortfolio
		spentLocal := co.CampaignWarChestLocal
		if err := refundCampaignWarChestWithReason(ws, cc, co, "politics:campaign_media_spend"); err != nil {
			return err
		}
		hasPolicyOrLaw, hasAnyDeg, clout := civicActorQualifications(ws, ctx.Components, actor, pc)

		nominationBoost := 0.0
		switch co.NominationPath {
		case modern.NominationMajor:
			if co.PrimaryWon {
				nominationBoost = 0.28
			} else {
				nominationBoost = 0.12
			}
		case modern.NominationMinor:
			if prof.CivicTrack == modern.CivicTrackCPARM {
				nominationBoost = 0.16
			} else {
				nominationBoost = 0.06
			}
		case modern.NominationIndependent:
			nominationBoost = 0.10
		}

		var winProb float64
		if co.Track == modern.CivicModeBureaucratic || co.Track == modern.CivicModeAppointive {
			winProb = modern.ComputeCivicAppointmentOdds(modern.CivicAppointmentInput{
				TargetRung:           targetRung,
				CurrentRung:          co.Rung,
				Education:            actor.BaseStats["core:stat:education"],
				HasPolicyOrLawDegree: hasPolicyOrLaw,
				HasAnyDegree:         hasAnyDeg,
				Intellect:            float64(pc.Innate.Intellect),
				Charisma:             float64(pc.Innate.Charisma),
				Reputation:           rep,
				Stability:            stab,
				GDPGrowth:            gdp,
				CampaignBoostLogOdds: co.CampaignBoostLogOdds + nominationBoost,
				ScandalHeat:          co.ScandalHeat,
				EndorsementClout:     clout,
			}).FinalOdds
		} else {
			winProb = modern.ComputeCivicElectionOdds(modern.CivicElectionInput{
				TargetRung:            targetRung,
				Charisma:              float64(pc.Innate.Charisma),
				Reputation:            rep,
				WarChestLocal:         spentLocal,
				MedianWageLocal:       wageLocal,
				CampaignBoostLogOdds:  co.CampaignBoostLogOdds + nominationBoost,
				IsIncumbent:           co.Rung >= 1 && co.Rung == targetRung && co.OfficeRole == targetRole,
				CountryIncumbentBonus: prof.IncumbentBonus,
				GDPGrowth:             gdp,
				Inflation:             infl,
				Unemployment:          unemp,
				HasPolicyDegree:       hasPolicyOrLaw,
				EndorsementClout:      clout,
				ScandalHeat:           co.ScandalHeat,
				IllicitFundsTaken:     co.IllicitFundsTaken,
				OppositionChallenger:  co.CampaignOpposition,
				ApprovalRating:        co.ApprovalRating,
			}).FinalOdds
		}

		titleKey := modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, targetRung, targetRole, targetPortfolio)
		rngWin := kernel.SplitRNG(ws.Seed, "civic_election_resolve", actor.ID, ws.Clock.Tick)
		if rngWin.Float64() < winProb {
			co.Rung = targetRung
			co.OfficeRole = targetRole
			co.CabinetPortfolio = targetPortfolio
			co.TitleKey = titleKey
			co.TermStartTick = ws.Clock.Tick
			cyc := prof.ElectionCycleTicks
			if cyc <= 0 {
				cyc = ElectionCycleTicks
			}
			co.TermEndTick = ws.Clock.Tick + cyc
			if targetRung > co.PeakRung {
				co.PeakRung = targetRung
			}
			if modern.IsHeadOfGovernment(co, prof.CivicTrack) {
				co.ExecTermsServed++
			} else {
				co.ExecTermsServed = 0
			}
			co.ApprovalRating = kernel.Clamp(55.0+(rep-50.0)*0.20, 40, 78)
			actor.BaseStats["core:stat:reputation"] = kernel.Clamp(rep+6.0, 0, 100)
			chronKey := "modern.chron.civic_elected"
			if co.Track == modern.CivicModeBureaucratic || co.Track == modern.CivicModeAppointive {
				chronKey = "modern.chron.civic_appointed"
			}
			ctx.RecordChronicle("politics", kernel.NewTextRef(chronKey, map[string]kernel.ParamValue{
				"Title":   kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				"Country": kernel.EntityParam(co.CountryID),
			}), nil)
		} else {
			if co.Rung > 0 && ws.Clock.Tick >= co.TermEndTick {
				unlockPostOfficeIfEligible(co, prof.CivicTrack, wageLocal)
				co.Rung = 0
				co.OfficeRole = ""
				co.CabinetPortfolio = ""
				co.TitleKey = ""
				if targetRung < 4 {
					co.ExecTermsServed = 0
				}
			}
			if co.CampaignOpposition {
				pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+12.0, 0, 100)
			}
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_election_lost", map[string]kernel.ParamValue{
				"Title":   kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				"Country": kernel.EntityParam(co.CountryID),
			}), nil)
		}
		co.CampaignActive = false
		co.CampaignTargetRung = 0
		co.CampaignTargetRole = ""
		co.CampaignTargetPortfolio = ""
		co.CampaignResolveTick = 0
		co.CampaignOpposition = false
		co.CampaignActionsUsed = 0
		co.CampaignBoostLogOdds = 0
		co.CampaignRivalIDs = nil
		co.PrimaryWon = false
		changed = true
	}

	// 4. Statutory term expiration when incumbent has not won/started a renewal campaign.
	if co.Rung >= 1 && !co.CampaignActive && co.TermEndTick > 0 && ws.Clock.Tick >= co.TermEndTick {
		titleKey := co.TitleKey
		if titleKey == "" {
			titleKey = modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, co.Rung, co.OfficeRole, co.CabinetPortfolio)
		}
		if prof.CivicTrack == modern.CivicTrackCPRES && modern.IsHeadOfGovernment(co, prof.CivicTrack) && prof.ExecTermLimit > 0 && co.ExecTermsServed >= prof.ExecTermLimit {
			actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+8.0, 0, 100)
			unlockPostOfficeIfEligible(co, prof.CivicTrack, wageLocal)
			co.Rung = 0
			co.OfficeRole = ""
			co.CabinetPortfolio = ""
			co.TitleKey = ""
			co.ExecTermsServed = 0
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_term_limited", map[string]kernel.ParamValue{
				"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
			}), nil)
			changed = true
		} else if prof.CivicTrack == modern.CivicTrackCPARM || prof.CivicTrack == modern.CivicTrackOPB || prof.CivicTrack == modern.CivicTrackMJA {
			renewOdds := kernel.Clamp(0.45+(co.ApprovalRating-50.0)*0.008+(stab-50.0)*0.003-co.ScandalHeat*0.006, 0.12, 0.88)
			if kernel.SplitRNG(ws.Seed, "civic_term_renew", actor.ID, ws.Clock.Tick).Float64() < renewOdds {
				cyc := prof.ElectionCycleTicks
				if cyc <= 0 {
					cyc = ElectionCycleTicks
				}
				co.TermEndTick = ws.Clock.Tick + cyc
			} else {
				unlockPostOfficeIfEligible(co, prof.CivicTrack, wageLocal)
				co.Rung = 0
				co.OfficeRole = ""
				co.CabinetPortfolio = ""
				co.TitleKey = ""
				ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_term_ended", map[string]kernel.ParamValue{
					"Title":   kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
					"Country": kernel.EntityParam(co.CountryID),
				}), nil)
			}
			changed = true
		} else {
			unlockPostOfficeIfEligible(co, prof.CivicTrack, wageLocal)
			co.Rung = 0
			co.OfficeRole = ""
			co.CabinetPortfolio = ""
			co.TitleKey = ""
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_term_ended", map[string]kernel.ParamValue{
				"Title":   kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				"Country": kernel.EntityParam(co.CountryID),
			}), nil)
			changed = true
		}
	}

	// 5. Passive clean scandal-heat decay when clean and uncompromised.
	if co.ScandalHeat > 0 && co.IllicitFundsTaken == 0 && pc.OffshoreBalanceUSD == 0 && pc.DirtyProceedsUSD == 0 {
		co.ScandalHeat = kernel.Clamp(co.ScandalHeat-1.0, 0, 100)
		changed = true
	}

	// 6. Bidirectional Organized-Crime cross-coupling: syndicate backing feeds federal wiretap evidence.
	syn, hasSyn, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, ctx.Components, modern.CompSyndicate)
	synDirty := false
	if hasSyn && syn.Rank > modern.SyndRankNone && co.IllicitFundsTaken > 0 && (co.Rung >= 1 || co.CampaignActive) {
		syn.Investigation.WiretapEvidence = kernel.Clamp(syn.Investigation.WiretapEvidence+2.5, 0, 100)
		synDirty = true
	}

	// 7. Interactive Civic Interrupts: debate during campaign, kickback offer, reshuffle, constitutional impeachment/recall, or ethics scandal hearing.
	if co.CampaignActive && (co.Track == modern.CivicModeElectoral || co.Track == modern.CivicModeOpposition) &&
		ws.Clock.Tick >= ws.StoryletCooldowns[modern.StoryletCivicMediaDebate] &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletCivicMediaDebate) {
		if kernel.SplitRNG(ws.Seed, "civic_debate_roll", actor.ID, ws.Clock.Tick).Float64() < 0.25 {
			ws.StoryletCooldowns[modern.StoryletCivicMediaDebate] = ws.Clock.Tick + 24
			debOdds := kernel.Clamp(0.35+(actor.BaseStats["core:stat:education"]-50.0)*0.005+float64(pc.Innate.Charisma-10)*0.025, 0.20, 0.85)
			intr := modern.BuildCivicMediaDebateInterrupt(ws.Clock.Tick, debOdds)
			intr.EventSeq = ws.NextEventSeq()
			ws.EnqueueInterrupt(intr)
		}
	}

	gov := modern.EffectiveCountryGovernance(cc)
	if co.Rung >= 2 && ws.Clock.Tick >= ws.StoryletCooldowns[modern.StoryletCivicKickback] &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletCivicKickback) {
		hazKick := modern.AnnualToTickHazard(kernel.Clamp(0.10*(100.0-gov.CorruptionIndex)/55.0, 0.02, 0.16), 12)
		if kernel.SplitRNG(ws.Seed, "civic_kickback_roll", actor.ID, ws.Clock.Tick).Float64() < hazKick {
			ws.StoryletCooldowns[modern.StoryletCivicKickback] = ws.Clock.Tick + 36
			kickUSD := kernel.Amount(math.Round(float64(wageLocal*3) / fx))
			if kickUSD < 250_000 {
				kickUSD = 250_000
			}
			intr := modern.BuildCivicKickbackInterrupt(ws.Clock.Tick, modern.FormatUSDDisplay(kickUSD))
			intr.Amount = kickUSD
			intr.EventSeq = ws.NextEventSeq()
			ws.EnqueueInterrupt(intr)
		}
	}

	if co.Rung >= 2 && (prof.CivicTrack == modern.CivicTrackMJA || prof.CivicTrack == modern.CivicTrackMDP) && stab > 0 && stab < 40 &&
		ws.Clock.Tick >= ws.StoryletCooldowns[modern.StoryletCivicCoupReshuffle] &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletCivicCoupReshuffle) {
		if kernel.SplitRNG(ws.Seed, "civic_reshuffle_roll", actor.ID, ws.Clock.Tick).Float64() < modern.AnnualToTickHazard(0.18, 12) {
			ws.StoryletCooldowns[modern.StoryletCivicCoupReshuffle] = ws.Clock.Tick + 24
			surv := kernel.Clamp(0.35+(rep-45.0)*0.008+(co.ApprovalRating-45.0)*0.005, 0.15, 0.85)
			intr := modern.BuildCivicCoupReshuffleInterrupt(ws.Clock.Tick, surv)
			intr.EventSeq = ws.NextEventSeq()
			ws.EnqueueInterrupt(intr)
		}
	}

	// v2.20.0 J3: Formal Constitutional Impeachment (decoupled from criminal embezzlement).
	if co.Rung >= 3 && co.IllicitFundsTaken == 0 &&
		((co.ApprovalRating > 0 && co.ApprovalRating < 28 && co.ScandalHeat >= 45) || co.ConstitutionalOverreach >= 3) &&
		ws.Clock.Tick >= ws.StoryletCooldowns[modern.StoryletConstitutionalImpeachment] &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletConstitutionalImpeachment) {
		ws.StoryletCooldowns[modern.StoryletConstitutionalImpeachment] = ws.Clock.Tick + 24
		titleKey := co.TitleKey
		if titleKey == "" {
			titleKey = modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, co.Rung, co.OfficeRole, co.CabinetPortfolio)
		}
		surv := kernel.Clamp(0.58+(co.ApprovalRating-30.0)*0.008+(rep-50.0)*0.005-co.ScandalHeat*0.005, 0.15, 0.88)
		intr := modern.BuildConstitutionalImpeachmentInterrupt(ws.Clock.Tick, surv, titleKey)
		intr.EventSeq = ws.NextEventSeq()
		ws.EnqueueInterrupt(intr)
	}

	// v2.20.0 J3: Voter Recall Election for low-approval elected officials.
	if co.Rung >= 1 && co.ApprovalRating > 0 && co.ApprovalRating < 24 &&
		(prof.CivicTrack == modern.CivicTrackCPRES || prof.CivicTrack == modern.CivicTrackCPARM) &&
		ws.Clock.Tick >= ws.StoryletCooldowns[modern.StoryletVoterRecall] &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletVoterRecall) {
		if kernel.SplitRNG(ws.Seed, "civic_recall_roll", actor.ID, ws.Clock.Tick).Float64() < 0.18 {
			ws.StoryletCooldowns[modern.StoryletVoterRecall] = ws.Clock.Tick + 24
			titleKey := co.TitleKey
			if titleKey == "" {
				titleKey = modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, co.Rung, co.OfficeRole, co.CabinetPortfolio)
			}
			retain := kernel.Clamp(0.32+co.ApprovalRating*0.012+(rep-45.0)*0.005, 0.12, 0.82)
			intr := modern.BuildVoterRecallInterrupt(ws.Clock.Tick, retain, titleKey)
			intr.EventSeq = ws.NextEventSeq()
			ws.EnqueueInterrupt(intr)
		}
	}

	if co.Rung >= 1 && ws.Clock.Tick >= ws.StoryletCooldowns[modern.StoryletPoliticalScandal] &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletPoliticalScandal) {
		scandalTrigger := co.ScandalHeat >= 55 || pc.ComplianceRisk >= 52
		if !scandalTrigger && (co.ScandalHeat >= 20 || co.IllicitFundsTaken > 0 || pc.OffshoreBalanceUSD > 0) {
			pYr := kernel.Clamp(0.06+co.ScandalHeat/300.0+0.08*float64(co.IllicitFundsTaken), 0.04, 0.45)
			scandalTrigger = kernel.SplitRNG(ws.Seed, "civic_scandal_roll", actor.ID, ws.Clock.Tick).Float64() < modern.AnnualToTickHazard(pYr, 12)
		}
		if scandalTrigger {
			ws.StoryletCooldowns[modern.StoryletPoliticalScandal] = ws.Clock.Tick + 24
			hasCivicBribe := hasSyn && modern.HasActiveBribeRole(syn, modern.BribeCivicPolitician)
			defOdds := modern.ComputeScandalDefenseOdds(modern.CivicScandalDefenseInput{
				LegalDefenseTier: pc.LegalDefenseTier,
				Charisma:         float64(pc.Innate.Charisma),
				Reputation:       rep,
				ScandalHeat:      co.ScandalHeat,
				ComplianceRisk:   pc.ComplianceRisk,
				IllicitFundsUsed: co.IllicitFundsTaken,
				RuleOfLaw:        modern.CivicEffectiveRuleOfLaw(cc, ws.Clock.Tick),
				HasCivicBribe:    hasCivicBribe,
			}).FinalOdds
			settleUSD := kernel.Amount(math.Round(float64(wageLocal*4) / fx))
			if settleUSD < 300_000 {
				settleUSD = 300_000
			}
			intr := modern.BuildPoliticalScandalInterrupt(ws.Clock.Tick, prof.CivicTrack, defOdds, modern.FormatUSDDisplay(settleUSD))
			intr.Amount = settleUSD
			intr.EventSeq = ws.NextEventSeq()
			ws.EnqueueInterrupt(intr)

			if hasSyn && syn.Rank > modern.SyndRankNone && syn.Investigation.WiretapEvidence >= 75 {
				syn.Investigation.PredicateCount++
				synDirty = true
				pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+10.0, 0, 100)
				changed = true
			}
		}
	}

	if synDirty {
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn); err != nil {
			return err
		}
	}
	if changed {
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
	}
	return nil
}

func unlockPostOfficeIfEligible(co *modern.CivicOfficeState, civicTrack string, wageLocal kernel.Amount) {
	if co == nil || !modern.IsSeniorStatespersonRole(co.OfficeRole, co.Rung, civicTrack) {
		return
	}
	po := co.PostOffice
	if po == nil {
		po = &modern.PostOfficeState{}
		co.PostOffice = po
	}
	po.Eligible = true
	role := co.OfficeRole
	if role == "" {
		role = modern.DefaultRoleForRung(civicTrack, co.Rung)
	}
	if po.PeakOfficeRole == "" || modern.RoleToRung(role, co.Rung) >= modern.RoleToRung(po.PeakOfficeRole, 0) {
		po.PeakOfficeRole = role
	}
	po.PensionActive = true
	salMult := modern.CivicRoleSalaryMult(role, co.Rung)
	penFrac := 0.25
	if modern.IsHeadOfGovernment(co, civicTrack) {
		penFrac = 0.35
		po.SecurityDetailActive = true
	} else if role == modern.OfficeRoleVP {
		penFrac = 0.30
		po.SecurityDetailActive = true
	}
	pen := kernel.Amount(math.Round(float64(wageLocal) * salMult * penFrac))
	if pen > po.MonthlyPensionLocal {
		po.MonthlyPensionLocal = pen
	}
}

func refundCampaignWarChest(ws *kernel.WorldState, cc modern.CountryComponent, co *modern.CivicOfficeState) error {
	return refundCampaignWarChestWithReason(ws, cc, co, "politics:campaign_refund_pool")
}

func refundCampaignWarChestWithReason(ws *kernel.WorldState, cc modern.CountryComponent, co *modern.CivicOfficeState, reason string) error {
	if ws == nil || ws.Ledger == nil || co == nil || co.CampaignWarChestLocal <= 0 || cc.TreasuryID == 0 || cc.HouseholdPoolID == 0 {
		return nil
	}
	amt := co.CampaignWarChestLocal
	ccy := co.Currency
	if ccy == "" {
		ccy = cc.Currency
	}
	co.CampaignWarChestLocal = 0
	return ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, cc.HouseholdPoolID, ccy, amt, reason, true)
}

func civicActorQualifications(ws *kernel.WorldState, reg *kernel.ComponentRegistry, actor *kernel.Entity, pc modern.PersonComponent) (hasPolicyOrLaw, hasAnyDeg bool, clout float64) {
	hasAnyDeg = len(pc.EarnedDegrees) > 0 || len(pc.Degrees) > 0
	for _, ed := range pc.EarnedDegrees {
		if ed.MajorID == "public_policy_diplomacy" || ed.MajorID == "law_jurisprudence" {
			hasPolicyOrLaw = true
			break
		}
	}
	if ws != nil && ws.Graph != nil && actor != nil {
		for _, k := range []string{kernel.RelMentor, kernel.RelFriend, kernel.RelColleague} {
			for _, e := range ws.Graph.Outgoing(actor.ID, k) {
				if e.Strength >= 60 {
					clout += 0.08
				}
			}
		}
		for _, oe := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			fEnt := ws.Entities.Get(oe.To)
			if fEnt != nil && fEnt.Alive {
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, reg, modern.CompFirm); okF && fc.PlayerOwned {
					clout += 0.10
				}
			}
		}
	}
	if clout > 0.65 {
		clout = 0.65
	}
	return hasPolicyOrLaw, hasAnyDeg, clout
}
