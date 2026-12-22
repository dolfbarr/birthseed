package main

import (
	"cmp"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// ArchetypeID identifies one of the 7 canonical Monte Carlo calibration player archetypes.
type ArchetypeID string

const (
	ArchGrinder         ArchetypeID = "grinder"
	ArchBalanced        ArchetypeID = "balanced"
	ArchHedonist        ArchetypeID = "hedonist"
	ArchRiskFounder     ArchetypeID = "risk_founder"
	ArchFrugalInvestor  ArchetypeID = "frugal_investor"
	ArchDisadvantaged   ArchetypeID = "disadvantaged_birth"
	ArchAdversarialExpl ArchetypeID = "adversarial_exploit_bot"
	ArchOptimizerBot    ArchetypeID = "optimizer_bot"
)

// AllArchetypes lists the 8 canonical Monte Carlo archetypes in display order.
var AllArchetypes = []ArchetypeID{
	ArchGrinder,
	ArchBalanced,
	ArchHedonist,
	ArchRiskFounder,
	ArchFrugalInvestor,
	ArchDisadvantaged,
	ArchAdversarialExpl,
	ArchOptimizerBot,
}

type lifeStageCapture struct {
	Recorded bool
	Stress   float64
	NWUSD    float64
}

// ArchetypeRunResult captures single-seed lifecycle telemetry for one archetype simulation.
type ArchetypeRunResult struct {
	Archetype          ArchetypeID
	Seed               uint64
	LifespanYears      float64
	PeakNWUSD          float64
	DeathNWUSD         float64
	Age18              lifeStageCapture
	Age30              lifeStageCapture
	Age45              lifeStageCapture
	Age65              lifeStageCapture
	EverBurnout        bool
	EverBankrupt       bool
	MaxRung            int
	ConservationFailed bool
	NaNDetected        bool
}

func runSingleArchetypeLife(arch ArchetypeID, seed uint64) ArchetypeRunResult {
	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeRandomBirth
	opts.StartingAge = 0
	if arch == ArchDisadvantaged {
		opts.Mode = modern.LaunchModeCustomBirth
		opts.CountryISO3 = "NGA"
		opts.CityDefID = "modern:city:lagos"
		opts.FamilyWealthClass = modern.FamilyClassExtremePoverty
	}
	return runSingleArchetypeLifeWithOpts(arch, seed, opts)
}

func runSingleArchetypeLifeWithOpts(arch ArchetypeID, seed uint64, opts sim.LaunchOptions) ArchetypeRunResult {
	res := ArchetypeRunResult{Archetype: arch, Seed: seed}

	eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, opts)
	if err != nil {
		res.NaNDetected = true
		return res
	}
	ws := eng.State

	sortedCareers := make([]modern.CareerDef, 0, len(eng.Bundle.Careers))
	for _, cdef := range eng.Bundle.Careers {
		sortedCareers = append(sortedCareers, cdef)
	}
	slices.SortFunc(sortedCareers, func(a, b modern.CareerDef) int {
		if n := cmp.Compare(b.Rung, a.Rung); n != 0 {
			return n
		}
		return cmp.Compare(a.ID, b.ID)
	})

	lastDecisionTick := kernel.Tick(-12)
	const maxTicks = 1260 // up to Age 105

	for tick := 0; tick < maxTicks; tick++ {
		if err := mcResolveInterrupts(eng, arch); err != nil {
			res.NaNDetected = true
			break
		}
		actor := ws.Entities.Get(ws.ActiveActorID)
		if actor == nil || !actor.Alive {
			break
		}
		pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if !hasPC {
			break
		}

		// Policy decisions (executed monthly/periodically without slow UI queries).
		mcRunArchetypePolicy(eng, actor, pc, arch, sortedCareers, &lastDecisionTick)
		if err := mcResolveInterrupts(eng, arch); err != nil {
			res.NaNDetected = true
			break
		}

		if _, err := eng.StepOneTick(); err != nil {
			res.NaNDetected = true
			break
		}

		actorAfter := ws.Entities.Get(ws.ActiveActorID)
		if actorAfter == nil {
			break
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actorAfter, eng.Components, modern.CompPerson)
		carAfter, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actorAfter, eng.Components, modern.CompCareer)
		if hasCar && carAfter.Rung > res.MaxRung {
			res.MaxRung = carAfter.Rung
		}
		if pcAfter.ChronicBurnout {
			res.EverBurnout = true
		}
		if pcAfter.BankruptUntilTick > 0 {
			res.EverBankrupt = true
		}

		stress := actorAfter.BaseStats["core:stat:stress"]
		health := actorAfter.BaseStats["core:stat:health"]
		edu := actorAfter.BaseStats["core:stat:education"]
		if mcIsNaNOrInf(stress) || mcIsNaNOrInf(health) || mcIsNaNOrInf(edu) {
			res.NaNDetected = true
			break
		}

		nwUSD := float64(eng.NetWorthUSD(actorAfter.ID)) / 100.0
		if nwUSD > res.PeakNWUSD {
			res.PeakNWUSD = nwUSD
		}
		res.DeathNWUSD = nwUSD
		res.LifespanYears = float64(ws.Clock.Tick-pcAfter.BirthTick) / 12.0

		switch {
		case pcAfter.AgeYears >= 18 && !res.Age18.Recorded:
			res.Age18 = lifeStageCapture{Recorded: true, Stress: stress, NWUSD: nwUSD}
		case pcAfter.AgeYears >= 30 && !res.Age30.Recorded:
			res.Age30 = lifeStageCapture{Recorded: true, Stress: stress, NWUSD: nwUSD}
		case pcAfter.AgeYears >= 45 && !res.Age45.Recorded:
			res.Age45 = lifeStageCapture{Recorded: true, Stress: stress, NWUSD: nwUSD}
		case pcAfter.AgeYears >= 65 && !res.Age65.Recorded:
			res.Age65 = lifeStageCapture{Recorded: true, Stress: stress, NWUSD: nwUSD}
		}

		if !actorAfter.Alive {
			break
		}
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		res.ConservationFailed = true
	}
	return res
}

func mcRunArchetypePolicy(
	eng *sim.Engine,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	arch ArchetypeID,
	sortedCareers []modern.CareerDef,
	lastDecisionTick *kernel.Tick,
) {
	ws := eng.State
	stress := actor.BaseStats["core:stat:stress"]
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	employed := hasCar && car.EmployerID != 0

	// Always respond immediately to pending focus/lifestyle shifts.
	switch arch {
	case ArchGrinder:
		mcSetFocus(eng, kernel.FocusGrindCareer)
		if pc.AgeYears >= 18 && pc.LifestyleTier != modern.LifestyleModest {
			mcSetLifestyle(eng, modern.LifestyleModest)
		}
	case ArchBalanced:
		focusBW := 0
		switch ws.Focus {
		case kernel.FocusGrindCareer:
			focusBW = 25
		case kernel.FocusUpskill:
			focusBW = 20
		case kernel.FocusRecover:
			focusBW = 5
		default:
			focusBW = 0
		}
		baseBW := pc.BandwidthUsed - focusBW
		if baseBW < 0 {
			baseBW = 0
		}
		capBW := pc.BandwidthCap
		if capBW <= 0 {
			capBW = 100
		}
		switch {
		case pc.AgeYears < 18:
			if stress >= 55 {
				mcSetFocus(eng, kernel.FocusRecover)
			} else {
				mcSetFocus(eng, kernel.FocusUpskill)
			}
		case stress >= 60 || pc.ChronicBurnout || pc.BandwidthUsed > capBW:
			mcSetFocus(eng, kernel.FocusRecover)
		case pc.EnrolledDegree != "":
			if baseBW+20 <= capBW {
				mcSetFocus(eng, kernel.FocusUpskill)
			} else {
				mcSetFocus(eng, kernel.FocusRecover)
			}
		case baseBW+25 <= capBW && stress < 48:
			mcSetFocus(eng, kernel.FocusGrindCareer)
		default:
			mcSetFocus(eng, kernel.FocusRecover)
		}
	case ArchHedonist:
		mcSetFocus(eng, kernel.FocusRecover)
		if pc.AgeYears >= 18 && pc.LifestyleTier != modern.LifestyleLuxury {
			mcSetLifestyle(eng, modern.LifestyleLuxury)
		}
	case ArchRiskFounder:
		if stress >= 82 {
			mcSetFocus(eng, kernel.FocusRecover)
		} else {
			mcSetFocus(eng, kernel.FocusScoutDeals)
		}
	case ArchFrugalInvestor:
		if pc.AgeYears >= 18 && pc.LifestyleTier != modern.LifestyleFrugal {
			mcSetLifestyle(eng, modern.LifestyleFrugal)
		}
		if stress >= 58 {
			mcSetFocus(eng, kernel.FocusRecover)
		} else if pc.AgeYears < 22 {
			mcSetFocus(eng, kernel.FocusUpskill)
		} else {
			mcSetFocus(eng, kernel.FocusGrindCareer)
		}
	case ArchDisadvantaged:
		if stress >= 62 {
			mcSetFocus(eng, kernel.FocusRecover)
		} else if pc.AgeYears < 18 {
			mcSetFocus(eng, kernel.FocusUpskill)
		} else {
			mcSetFocus(eng, kernel.FocusGrindCareer)
		}
	case ArchAdversarialExpl:
		// Repeatedly attempt closed exploits: resign cycling, Recover spam at peak stress, etc.
		if ws.Clock.Tick%3 == 0 {
			mcSetFocus(eng, kernel.FocusRecover)
		} else {
			mcSetFocus(eng, kernel.FocusGrindCareer)
		}
		if employed && ws.Clock.Tick%4 == 0 {
			_ = mcApply(eng, sim.CmdResignJob, nil)
		}
		for _, opp := range ws.Opportunities {
			_ = mcApply(eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: opp.ID, ChoiceID: "pass"})
			break
		}
	case ArchOptimizerBot:
		// Aggressive meta-optimizer probing B1-B7 strategies: Frugal + ETF investing + delegated SaaS + R&D + IPO + LP funds.
		if pc.AgeYears >= 18 && pc.LifestyleTier != modern.LifestyleFrugal {
			mcSetLifestyle(eng, modern.LifestyleFrugal)
		}
		if stress >= 68 {
			mcSetFocus(eng, kernel.FocusRecover)
		} else if pc.AgeYears < 22 {
			mcSetFocus(eng, kernel.FocusUpskill)
		} else {
			mcSetFocus(eng, kernel.FocusScoutDeals)
		}
	}

	if ws.Clock.Tick-*lastDecisionTick < 3 {
		return
	}
	*lastDecisionTick = ws.Clock.Tick

	if pc.AgeYears < 18 {
		if (arch == ArchDisadvantaged || arch == ArchGrinder) && pc.AgeYears >= 14 && pc.ActiveSideHustle == "" {
			_ = mcApply(eng, sim.CmdToggleSideHustle, sim.ToggleSideHustlePayload{HustleID: modern.SideHustleTeenPartTime})
		}
		return
	}

	// Adult decisions.
	countryISO3 := "USA"
	var resCcy kernel.ResourceID = "usd"
	resCPI := 1.0
	var medianWage kernel.Amount = 400_000
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); ok {
			countryISO3 = cc.ISO3
			resCcy = cc.Currency
			if cc.CPIIndex > 0 {
				resCPI = cc.CPIIndex
			}
		}
	}
	if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
		if city, ok, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity); ok && city.MedianFormalWage > 0 {
			medianWage = city.MedianFormalWage
		}
	}
	localBal := ws.Ledger.Balance(actor.ID, resCcy)

	// Enroll Bachelor's degree if young & planning ahead.
	if (arch == ArchBalanced || arch == ArchFrugalInvestor || arch == ArchGrinder) &&
		pc.AgeYears >= 18 && pc.AgeYears <= 22 && pc.EnrolledDegree == "" && !modern.HasDegree(pc.Degrees, modern.DegreeBachelors) && len(pc.EarnedDegrees) == 0 {
		_ = mcApply(eng, sim.CmdEnrollEducation, sim.EnrollEducationPayload{
			Kind:       "degree",
			DegreeTier: modern.DegreeBachelors,
			MajorID:    "cs_ict",
			SeatTrack:  modern.SeatPublicStandard,
			UseLoan:    true,
		})
	}

	// Employment search & upgrade (Balanced waits until Bachelor's completes before taking a full-time career).
	preferHigh := arch != ArchHedonist
	waitingForDegree := arch == ArchBalanced && pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0
	if !employed && pc.ActiveInterview == nil && !pc.Retired && !waitingForDegree {
		if arch != ArchHedonist || localBal < medianWage {
			effEdu := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
			if cid := mcPickCareerID(sortedCareers, pc, effEdu, countryISO3, preferHigh); cid != "" {
				_ = mcApply(eng, sim.CmdApplyJob, sim.ApplyJobPayload{CareerDefID: cid, TargetCityID: pc.ResidenceCityID})
			}
		}
	} else if employed && car.TenureMonths >= 12 && !pc.Retired && !waitingForDegree && arch != ArchHedonist && pc.ActiveInterview == nil {
		effEdu := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
		if cid := mcPickCareerID(sortedCareers, pc, effEdu, countryISO3, true); cid != "" {
			if cdef, ok := eng.Bundle.Careers[cid]; ok && cdef.Rung > car.Rung {
				_ = mcApply(eng, sim.CmdApplyJob, sim.ApplyJobPayload{CareerDefID: cid, TargetCityID: pc.ResidenceCityID})
			}
		}
	}

	// Archetype-specific life actions.
	switch arch {
	case ArchGrinder:
		if pc.ActiveSideHustle == "" && stress < 75 {
			_ = mcApply(eng, sim.CmdToggleSideHustle, sim.ToggleSideHustlePayload{HustleID: modern.SideHustleGigDelivery})
		}
	case ArchBalanced:
		if pc.LifestyleTier != modern.LifestyleComfortable && localBal > medianWage*14 {
			mcSetLifestyle(eng, modern.LifestyleComfortable)
		}
		if pc.AgeYears >= 20 && pc.AgeYears <= 36 && len(ws.Graph.Outgoing(actor.ID, kernel.RelSpouse)) == 0 {
			socBal := eng.QuerySocial("en")
			didRomance := false
			for _, c := range socBal.Contacts {
				if !c.Alive || c.Relation != kernel.RelPartner {
					continue
				}
				if c.CanMarryDirect {
					if mcApply(eng, sim.CmdMarry, sim.MarryPayload{TargetID: c.PersonID}) == nil {
						didRomance = true
						break
					}
				}
				for _, k := range []string{"propose", "cohabit", "become_exclusive", "date_night"} {
					if mcApply(eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: c.PersonID, Kind: k}) == nil {
						didRomance = true
						break
					}
				}
				if didRomance {
					break
				}
			}
			if !didRomance {
				for _, c := range socBal.Contacts {
					if c.Alive && c.IsRomanticEligible && (c.Relation == kernel.RelAppMatch || c.Relation == kernel.RelFriend || c.Relation == kernel.RelAcquaintance) {
						if mcApply(eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: c.PersonID, Kind: "ask_out"}) == nil {
							didRomance = true
							break
						}
					}
				}
			}
			if !didRomance && !socBal.DatingProfile.Active {
				_ = mcApply(eng, sim.CmdManageDatingProfile, sim.ManageDatingProfilePayload{Action: "toggle"})
			}
		} else if pc.AgeYears >= 27 && pc.AgeYears <= 38 && len(ws.Graph.Outgoing(actor.ID, kernel.RelSpouse)) > 0 && len(ws.Graph.Outgoing(actor.ID, kernel.RelChild)) == 0 && !pc.TryingToConceive && pc.PregnancyMonthsLeft == 0 && localBal > medianWage*6 {
			_ = mcApply(eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "toggle_ttc"})
		}
	case ArchRiskFounder:
		// Start business if 0 owned and sufficient seed capital; scale levers carefully.
		ownedBiz := 0
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			bEnt := ws.Entities.Get(edge.To)
			if bEnt != nil && bEnt.Alive && (bEnt.Kind == kernel.KindBusiness || bEnt.Kind == kernel.KindFirm) {
				ownedBiz++
				if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm); ok && fc.PlayerOwned {
					if fc.DistressStreak == 0 && fc.Headcount < 12 && localBal > medianWage*6 {
						_ = mcApply(eng, sim.CmdSetBusinessLevers, sim.SetBusinessLeversPayload{
							BusinessID: bEnt.ID, Headcount: fc.Headcount + 2, PricingLever: 0.05, ReinvestLever: 0.25, HasGM: localBal > medianWage*12,
						})
					}
				}
			}
		}
		seedCap := modern.ScaleLocalReal2026(medianWage*2, resCPI, ws.RedenomFactor[resCcy])
		minCash := modern.ScaleLocalReal2026(medianWage*3, resCPI, ws.RedenomFactor[resCcy])
		if ownedBiz == 0 && localBal >= minCash {
			_ = mcApply(eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
				CityID: pc.ResidenceCityID, SectorID: "tech", SeedCapital: seedCap, HireManager: false,
			})
		}
	case ArchFrugalInvestor:
		if pc.AgeYears >= 60 && !pc.Retired {
			_ = mcApply(eng, sim.CmdRetire, nil)
		}
		if localBal > medianWage*8 {
			investAmt := (localBal - medianWage*6) / 2
			if investAmt >= 50_000 {
				var mktID kernel.EntityID
				for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
					if mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(mid), eng.Components, modern.CompMarket); ok && !mc.IsCompanyListing && mc.AssetClass != modern.AssetClassCrypto && mc.CountryID == pc.ResidenceCountryID && mc.Price > 0 {
						mktID = mid
						break
					}
				}
				if mktID != 0 {
					_ = mcApply(eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: 1})
				} else if pc.ResidenceCountryID != 0 {
					_ = mcApply(eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: pc.ResidenceCountryID, Principal: investAmt})
				}
			}
		}
	case ArchAdversarialExpl:
		// Attempt duplicate gear purchase + self-managed firm exploit + repeated spend time.
		_ = mcApply(eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "smartphone_mid"})
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelFriend) {
			_ = mcApply(eng, sim.CmdSocialAction, sim.SocialActionPayload{TargetID: edge.OtherEnd(actor.ID), Kind: "deepen_bond"})
			break
		}
		if pc.ActiveSideHustle == "" {
			_ = mcApply(eng, sim.CmdToggleSideHustle, sim.ToggleSideHustlePayload{HustleID: modern.SideHustleGigDelivery})
		}
	case ArchOptimizerBot:
		// Probe delegated SaaS cloning cap, R&D moat cap, IPO dilution, global ETF investing, and LP commitments.
		if localBal > medianWage*14 {
			_ = mcApply(eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
				SectorID:    "tech",
				Archetype:   modern.BizArchetypeSaaSDigital,
				SeedCapital: medianWage * 6,
				HireManager: true,
			})
		}
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			bEnt := ws.Entities.Get(edge.To)
			if bEnt == nil || !bEnt.Alive || bEnt.Kind != kernel.KindBusiness {
				continue
			}
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm); okF && fc.PlayerOwned {
				_ = mcApply(eng, sim.CmdLaunchRDProgram, sim.LaunchRDProgramPayload{BusinessID: bEnt.ID, Kind: modern.RDKindAdjacentSKU})
				_ = mcApply(eng, sim.CmdTakeCompanyPublic, sim.TakeCompanyPublicPayload{BusinessID: bEnt.ID, SecondarySellPct: 20})
				break
			}
		}
		if localBal > medianWage*10 {
			for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
				if mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(mid), eng.Components, modern.CompMarket); ok && mc.AssetClass == modern.AssetClassIndexETF && mc.Price > 0 {
					_ = mcApply(eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mid, Qty: 2})
					break
				}
			}
		}
	case ArchHedonist, ArchDisadvantaged:
	}
}

func mcPickCareerID(sortedHigh []modern.CareerDef, pc modern.PersonComponent, effEdu float64, iso3 string, preferHigh bool) string {
	start, end, step := 0, len(sortedHigh), 1
	if !preferHigh {
		start, end, step = len(sortedHigh)-1, -1, -1
	}
	for i := start; i != end; i += step {
		cdef := sortedHigh[i]
		if cdef.RequiredCredTag != "" || effEdu < cdef.MinEducation || modern.IsSpecialHobbyCareer(cdef.ID) {
			continue
		}
		if cdef.RequiredDegree != "" && !modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, cdef.RequiredDegree, "", iso3, false) {
			continue
		}
		if modern.EvaluateCareerMajorMatch(cdef, pc.EarnedDegrees, pc.Degrees, iso3, false).HardBlocked {
			continue
		}
		return cdef.ID
	}
	return ""
}

func mcResolveInterrupts(eng *sim.Engine, arch ArchetypeID) error {
	for len(eng.State.PendingInterrupts) > 0 {
		intr := eng.State.PendingInterrupts[0]
		choiceID := ""
		if len(intr.Choices) > 0 {
			choiceID = intr.Choices[0].ID
			for _, c := range intr.Choices {
				if !eng.IsInterruptChoiceBlocked(intr.StoryletID, c.ID) && eng.CanAffordInterruptChoice(intr.StoryletID, c.ID) {
					choiceID = c.ID
					break
				}
			}
		}
		switch intr.StoryletID {
		case modern.StoryletFamilyPovertyWorkPressure:
			if arch == ArchDisadvantaged || arch == ArchGrinder {
				for _, c := range intr.Choices {
					if c.ID == "take_teen_work" || c.ID == "seek_aid_stipend" {
						choiceID = c.ID
						break
					}
				}
			}
		case modern.StoryletCareerPromoFork:
			if arch == ArchGrinder {
				for _, c := range intr.Choices {
					if c.ID == "choose_mgmt" || c.ID == "choose_ic" {
						choiceID = c.ID
						break
					}
				}
			}
		}
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
			return err
		}
	}
	return nil
}

func mcApply(eng *sim.Engine, cmdType string, payload any) error {
	var raw []byte
	if payload != nil {
		b, err := sim.MarshalPayload(payload)
		if err != nil {
			return err
		}
		raw = b
	}
	_, err := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	return err
}

func mcSetFocus(eng *sim.Engine, mode kernel.FocusMode) {
	if eng.State.Focus == mode {
		return
	}
	_ = mcApply(eng, sim.CmdSetFocus, sim.SetFocusPayload{Focus: mode})
}

func mcSetLifestyle(eng *sim.Engine, tier string) {
	_ = mcApply(eng, sim.CmdSetLifestyle, sim.SetLifestylePayload{Tier: tier})
}

func mcIsNaNOrInf(v float64) bool {
	return v != v || v > 1e300 || v < -1e300
}
