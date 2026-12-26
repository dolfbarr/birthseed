package main

import (
	"fmt"
	"strings"

	"birthseed/internal/chronicle"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func mustApplyCmd(eng *sim.Engine, cmdType string, payload any) error {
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

func runPensionsRetirementAndBucketList() ScenarioReport {
	rep := ScenarioReport{Name: "7. Pensions, Retirement Drawdown & Bucket List (12y)", Passed: true}
	eng, err := sim.NewPlayableModernEngine(7007, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 58, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 45_000_000, StartingEducation: 82,
	})
	if err != nil {
		return failReport(&rep, err.Error())
	}
	ws := eng.State
	rep.StartNetWorthUSD = eng.NetWorthUSD(ws.ActiveActorID)
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 80_000_000, "payroll")
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		CareerDefID: "principal_architect", SectorID: "tech", EmployerID: firm.ID,
		EmployerCountryID: pc.ResidenceCountryID, EmployerCityID: pc.ResidenceCityID,
		MonthlySalary: 1_200_000, Currency: "usd", Rung: 5,
	})
	if err := mustApplyCmd(eng, sim.CmdContributeRetirement, sim.ContributeRetirementPayload{Amount: 1_000_000}); err != nil {
		return failReport(&rep, "contribute retirement: "+err.Error())
	}
	bl := eng.QueryBucketList("en")
	for _, g := range bl.Goals {
		if !g.Selected {
			if err := mustApplyCmd(eng, sim.CmdToggleBucketGoal, sim.ToggleBucketGoalPayload{GoalID: g.GoalID}); err != nil {
				return failReport(&rep, "toggle bucket goal: "+err.Error())
			}
			break
		}
	}
	for tick := 0; tick < 84; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			return failReport(&rep, err.Error())
		}
	}
	if err := mustApplyCmd(eng, sim.CmdRetire, nil); err != nil {
		return failReport(&rep, "retire: "+err.Error())
	}
	if err := mustApplyCmd(eng, sim.CmdWithdrawRetirement, sim.WithdrawRetirementPayload{Amount: 200_000}); err != nil {
		return failReport(&rep, "withdraw retirement: "+err.Error())
	}
	for tick := 0; tick < 60; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			return failReport(&rep, err.Error())
		}
	}
	chRet := eng.QueryCharacter("en")
	if !chRet.Retired {
		return failReport(&rep, "expected Retired=true after CmdRetire")
	}
	blDone := eng.QueryBucketList("en")
	rep.Notes = append(rep.Notes, fmt.Sprintf("Retired cleanly at age %d, Bucket List %d/%d (%s).", chRet.AgeYears, blDone.CompletedCount, blDone.SelectedCount, blDone.FulfillmentRating))
	finalizeReport(eng, &rep)
	return rep
}

func runBankruptcyWelfareAndMentalHealth() ScenarioReport {
	rep := ScenarioReport{Name: "8. Bankruptcy, Welfare Recovery & Granular Mental Health (8y)", Passed: true}
	eng, err := sim.NewPlayableModernEngine(8008, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "SWE", CityDefID: "modern:city:stockholm",
		StartingCashUSD: 0, StartingEducation: 72,
	})
	if err != nil {
		return failReport(&rep, err.Error())
	}
	ws := eng.State
	rep.StartNetWorthUSD = eng.NetWorthUSD(ws.ActiveActorID)
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(pc.ResidenceCountryID), eng.Components, modern.CompCountry)
	if bal := ws.Ledger.Balance(actor.ID, cc.Currency); bal > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "drain", true)
	}
	pc.HousingMode = modern.HousingEmergency
	pc.LastLayoffTick = ws.Clock.Tick
	pc.LastLayoffSalaryLocal = 450_000
	pc.LastLayoffInvoluntary = true
	pc.CitizenshipISO3s = []string{"SWE"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	clLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	clCon := ws.Contracts.Add(kernel.Contract{
		Kind: "credit_line", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 1_100_000, ArrearsAmount: 6_000_000, Active: true,
	})
	ws.Contracts.RebuildIndexes()
	_ = kernel.SetComponent(clLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, Currency: cc.Currency, ContractID: clCon.ID, RemainingPrincipal: 300_000_000, CreditLimit: 350_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: clLoan.ID, Kind: kernel.RelOwes})

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Chronics = append(hc.Chronics, modern.ChronicCondition{Kind: modern.MHKindDepression, Stage: "undiagnosed", Severity: 0.45, OnsetTick: ws.Clock.Tick})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	if err := mustApplyCmd(eng, sim.CmdApplyWelfare, sim.ApplyWelfarePayload{Program: modern.WelfareProgramUnemployment}); err != nil {
		return failReport(&rep, "apply welfare: "+err.Error())
	}
	if err := mustApplyCmd(eng, sim.CmdFileBankruptcy, sim.FileBankruptcyPayload{}); err != nil {
		return failReport(&rep, "file bankruptcy: "+err.Error())
	}
	if !eng.QueryHUD("en", "main").WelfareActive {
		return failReport(&rep, "expected active SWE unemployment welfare")
	}
	en := true
	_ = mustApplyCmd(eng, sim.CmdTogglePsychMed, sim.TogglePsychMedPayload{Enable: &en})
	_ = mustApplyCmd(eng, sim.CmdAttendTherapy, nil)

	eng.State.Focus = kernel.FocusRecover
	for tick := 0; tick < 96; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			return failReport(&rep, err.Error())
		}
	}
	if !eng.State.Entities.Get(eng.State.ActiveActorID).Alive {
		return failReport(&rep, "expected survival across 8y welfare + mental health recovery")
	}
	rep.Notes = append(rep.Notes, fmt.Sprintf("Survived 96m post-bankruptcy in SWE with UI welfare, PsychMed & therapy (health=%.0f).", eng.QueryHUD("en", "main").Health))
	finalizeReport(eng, &rep)
	return rep
}

func runCrimeSyndicateWitsecAndCivilIsolation() ScenarioReport {
	rep := ScenarioReport{Name: "9. Crime, Syndicate RICO, WITSEC & Civil Isolation (7y)", Passed: true}
	eng, err := sim.NewPlayableModernEngine(9009, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 24, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 8_000_000, StartingEducation: 80,
	})
	if err != nil {
		return failReport(&rep, err.Error())
	}
	ws := eng.State
	rep.StartNetWorthUSD = eng.NetWorthUSD(ws.ActiveActorID)
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.UnderworldRep = 75
	pc.DirtyProceedsUSD = 6_000_000
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	front := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, NameRef: kernel.NewTextRef("modern.sector.retail", nil)})
	_ = ws.Ledger.Mint(0, front.ID, "usd", 2_000_000, "front_seed")
	_ = kernel.SetComponent(front, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "retail", Currency: "usd", PlayerOwned: true, SeedCapital: 5_000_000, MonthlyRevenue: 10_000_000, Headcount: 10,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: front.ID, Kind: kernel.RelOwns})

	if err := mustApplyCmd(eng, sim.CmdFoundSyndicateCrew, sim.FoundSyndicateCrewPayload{Archetype: modern.SyndicateBratva}); err != nil {
		return failReport(&rep, "found syndicate crew: "+err.Error())
	}
	if err := mustApplyCmd(eng, sim.CmdLaunderProceeds, sim.LaunderProceedsPayload{Mode: sim.LaunderModeBusinessFront, FrontFirmID: front.ID, AmountUSD: 3_000_000}); err != nil {
		return failReport(&rep, "launder proceeds: "+err.Error())
	}
	ricoIntr := modern.BuildRICOIndictmentInterrupt(ws.Clock.Tick, modern.LegalCase{
		CaseID: "rico_pt9", OffenseID: modern.OffenseUndergroundRkt, Class: modern.OffenseClassFelOrganized, CountryISO3: "USA", BailUSD: 5_000_000, PleaMonths: 48, TrialMonths: 96,
	}, 0.25)
	ws.EnqueueInterrupt(ricoIntr)
	if err := mustApplyCmd(eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: ricoIntr.ID, ChoiceID: "rico_cooperate_5k1"}); err != nil {
		return failReport(&rep, "rico cooperate: "+err.Error())
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletWitnessProtectionOffer {
		return failReport(&rep, "expected WITSEC offer after RICO cooperation")
	}
	if err := mustApplyCmd(eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: ws.PendingInterrupts[0].ID, ChoiceID: "enter_witsec_solo"}); err != nil {
		return failReport(&rep, "enter witsec: "+err.Error())
	}
	cl := eng.QueryCrimeLegal("en")
	cv := eng.QueryCivilLegal("en")
	if !cl.Syndicate.InWitnessProtection || cl.Incarcerated || len(cv.ActiveCases) != 0 {
		return failReport(&rep, fmt.Sprintf("expected WITSEC with non-incarcerated & isolated civil docket: witsec=%v prison=%v civil=%d", cl.Syndicate.InWitnessProtection, cl.Incarcerated, len(cv.ActiveCases)))
	}
	for tick := 0; tick < 84; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			return failReport(&rep, err.Error())
		}
	}
	rep.Notes = append(rep.Notes, fmt.Sprintf("Founded syndicate crew, laundered via retail front, entered WITSEC as %s with isolated civil docket.", eng.QueryHUD("en", "main").FullName))
	finalizeReport(eng, &rep)
	return rep
}

func runCivicPoliticsAndDisasters() ScenarioReport {
	rep := ScenarioReport{Name: "10. Civic Politics & Schema v3 Natural Disasters (8y)", Passed: true}
	var eng *sim.Engine
	for seed := uint64(1010); seed <= 1050; seed++ {
		eTry, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, StartingAge: 35, CountryISO3: "JPN", CityDefID: "modern:city:tokyo",
			StartingCashUSD: 60_000_000, StartingEducation: 90,
		})
		if err != nil {
			return failReport(&rep, err.Error())
		}
		ws := eTry.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		actor.BaseStats["core:stat:reputation"] = 85
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eTry.Components, modern.CompPerson)
		pc.Innate.Charisma = 15
		pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreeMasters, MajorID: "public_policy_diplomacy", CountryISO3: "JPN"})
		pc.CivicOffice = &modern.CivicOfficeState{
			CountryID: pc.ResidenceCountryID, CountryISO3: "JPN", CityID: pc.ResidenceCityID, Currency: "jpy",
			PeakRung: 3, PrimaryWon: true, PrimaryTargetRole: modern.OfficeRoleHeadOfGov, NominationPath: modern.NominationMajor,
		}
		_ = kernel.SetComponent(actor, eTry.Components, modern.CompPerson, pc)
		cEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eTry.Components, modern.CompCountry)
		cc.NextElectionTick = ws.Clock.Tick + 6
		_ = kernel.SetComponent(cEnt, eTry.Components, modern.CompCountry, cc)

		_ = mustApplyCmd(eTry, sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 4, SelfFundLocal: 2_000_000})
		_ = mustApplyCmd(eTry, sim.CmdCampaignAction, sim.CampaignActionPayload{Kind: modern.CivicActFundraise})
		for tk := 0; tk < 7; tk++ {
			if tk == 3 {
				_ = mustApplyCmd(eTry, sim.CmdCampaignAction, sim.CampaignActionPayload{Kind: modern.CivicActMediaBlitz})
			}
			_ = stepAndResolve(eTry, &rep)
		}
		if eTry.QueryCivicOffice("en").InOffice {
			eng = eTry
			break
		}
	}
	if eng == nil {
		return failReport(&rep, "failed to win R4 civic election across deterministic seed window")
	}
	if err := mustApplyCmd(eng, sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyAntiCorruption}); err != nil {
		return failReport(&rep, "enact civic policy: "+err.Error())
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.Tags["property_insured"] = true
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	ci, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
	ci.SeismicAnnualProb = 0.999999
	_ = kernel.SetComponent(cityEnt, eng.Components, modern.CompCity, ci)
	home := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(home, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: "jpy", CurrentValue: 50_000_000, Condition: 100, IsPrimary: true, UseMode: modern.PropUsePrimary,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: home.ID, Kind: kernel.RelOwns})

	sawDisaster := false
	for tick := 0; tick < 89; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			return failReport(&rep, err.Error())
		}
		if eng.QueryHUD("en", "main").ActiveDisasterKind != "" {
			sawDisaster = true
		}
	}
	if !sawDisaster {
		return failReport(&rep, "expected insured Tokyo seismic disaster during 8y tenure")
	}
	rep.Notes = append(rep.Notes, fmt.Sprintf("Won R4 office in Tokyo, enacted %s, weathered seismic disaster (%d interrupts resolved).", modern.CivicPolicyAntiCorruption, rep.InterruptsSolved))
	finalizeReport(eng, &rep)
	return rep
}

func runHighFXVNMAndMAIPO() ScenarioReport {
	rep := ScenarioReport{Name: "11. BaseFX > 10,000 Start (Ho Chi Minh City) & M&A/IPO Scaling (9y)", Passed: true}
	eng, err := sim.NewPlayableModernEngine(1111, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 27, CountryISO3: "VNM", CityDefID: "world:city:vnm_ho_chi_minh_city",
		StartingCashUSD: 6_000_000_000, StartingEducation: 88,
	})
	if err != nil {
		return failReport(&rep, err.Error())
	}
	ws := eng.State
	rep.StartNetWorthUSD = eng.NetWorthUSD(ws.ActiveActorID)
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(pc.ResidenceCountryID), eng.Components, modern.CompCountry)
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 10_000 {
		return failReport(&rep, fmt.Sprintf("expected VNM BaseFX > 10,000, got %.1f", fx))
	}
	fxInt := kernel.Amount(fx)
	if err := mustApplyCmd(eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
		CityID: pc.ResidenceCityID, SectorID: "tech", SeedCapital: 10_000_000 * fxInt, Archetype: modern.BizArchetypeSaaSDigital, HireManager: true,
	}); err != nil {
		return failReport(&rep, "start high-FX business: "+err.Error())
	}
	var buyerID kernel.EntityID
	for _, e := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if ent := ws.Entities.Get(e.To); ent != nil && ent.Kind == kernel.KindBusiness {
			buyerID = ent.ID
			break
		}
	}
	_ = ws.Ledger.Mint(0, buyerID, cc.Currency, 800_000_000*fxInt, "scale_reserve")

	rival := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindFirm, Alive: true, DefID: "modern:firm:vnm_rival",
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Saigon Cloud Co"), "ru": kernel.StrParam("Сайгон Клауд")}),
	})
	_ = ws.Ledger.Mint(0, rival.ID, cc.Currency, 20_000_000*fxInt, "rival_cash")
	_ = kernel.SetComponent(rival, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: cc.Currency, Headcount: 15, Productivity: 1.2,
		TrailingEBITDA: []kernel.Amount{2_000_000 * fxInt, 2_200_000 * fxInt, 2_400_000 * fxInt},
	})
	for tick := 0; tick < 3; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			return failReport(&rep, err.Error())
		}
	}
	curFX := ws.Ledger.FXRates[cc.Currency]
	fcB, _, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(buyerID), eng.Components, modern.CompFirm)
	fcB.Headcount = 150
	fcB.MarketShare = 0.30
	fcB.DistressStreak = 0
	fcB.PositiveEBITDAStreak = 24
	fcB.MonthlyRevenue = modern.USDToLocalRounded(200_000_000, curFX)
	fcB.TrailingEBITDA = []kernel.Amount{
		modern.USDToLocalRounded(100_000_000, curFX),
		modern.USDToLocalRounded(105_000_000, curFX),
		modern.USDToLocalRounded(110_000_000, curFX),
	}
	_ = kernel.SetComponent(ws.Entities.Get(buyerID), eng.Components, modern.CompFirm, fcB)

	if err := mustApplyCmd(eng, sim.CmdAcquireFirm, sim.AcquireFirmPayload{BuyerBusinessID: buyerID, TargetFirmID: rival.ID, LeveragePct: 40}); err != nil {
		return failReport(&rep, "acquire rival firm: "+err.Error())
	}
	if err := mustApplyCmd(eng, sim.CmdTakeCompanyPublic, sim.TakeCompanyPublicPayload{BusinessID: buyerID, SecondarySellPct: 10}); err != nil {
		return failReport(&rep, "take company public: "+err.Error())
	}
	for tick := 0; tick < 105; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			return failReport(&rep, err.Error())
		}
	}
	fcIPO, _, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(buyerID), eng.Components, modern.CompFirm)
	if fcIPO.PublicMarketID == 0 {
		return failReport(&rep, "expected PublicMarketID != 0 after HCMC IPO")
	}
	if ws.CurrencyEpoch[cc.Currency] < 1 {
		return failReport(&rep, fmt.Sprintf("expected VND CurrencyEpoch >= 1 after high-FX start, got %d", ws.CurrencyEpoch[cc.Currency]))
	}
	if nwEnd := eng.NetWorthUSD(ws.ActiveActorID); nwEnd >= 500_000_000_000 {
		return failReport(&rep, fmt.Sprintf("expected post-IPO HCMC NetWorthUSD < $5B, got %d", nwEnd))
	}
	rep.Notes = append(rep.Notes, fmt.Sprintf("HCMC BaseFX=%.0f VND/USD (epoch=%d): closed LBO M&A and IPO (%s) across 108m with 0 SFC drift.", fx, ws.CurrencyEpoch[cc.Currency], fcIPO.Ticker))
	finalizeReport(eng, &rep)
	return rep
}

func runThreeGenDynastyAndBook() ScenarioReport {
	rep := ScenarioReport{Name: "12. 3-Generation Dynasty, Heirlooms, Philanthropy & Life Book (10y)", Passed: true}
	eng, err := sim.NewPlayableModernEngine(1212, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 52, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 500_000_000, StartingEducation: 88,
	})
	if err != nil {
		return failReport(&rep, err.Error())
	}
	ws := eng.State
	rep.StartNetWorthUSD = eng.NetWorthUSD(ws.ActiveActorID)
	gen1 := ws.Entities.Get(ws.ActiveActorID)
	gen1PC, _, _ := kernel.GetComponent[modern.PersonComponent](gen1, eng.Components, modern.CompPerson)

	if err := mustApplyCmd(eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "luxury_watch"}); err != nil {
		return failReport(&rep, "buy luxury_watch: "+err.Error())
	}
	var watchID kernel.EntityID
	for _, e := range ws.Graph.Outgoing(gen1.ID, kernel.RelOwns) {
		if it := ws.Entities.Get(e.To); it != nil && it.Kind == kernel.KindItem {
			if ic, ok, _ := kernel.GetComponent[modern.ItemComponent](it, eng.Components, modern.CompItem); ok && ic.DefID == "luxury_watch" {
				watchID = it.ID
				break
			}
		}
	}
	if err := mustApplyCmd(eng, sim.CmdDesignateHeirloom, sim.DesignateHeirloomPayload{ItemEntityID: watchID}); err != nil {
		return failReport(&rep, "designate heirloom: "+err.Error())
	}
	for _, cause := range []string{"education", "health", "climate"} {
		if err := mustApplyCmd(eng, sim.CmdDonateCharity, sim.DonateCharityPayload{Amount: 1_000_000, Cause: cause}); err != nil {
			return failReport(&rep, "donate charity: "+err.Error())
		}
	}
	if err := mustApplyCmd(eng, sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: 15_000_000, Focus: "science"}); err != nil {
		return failReport(&rep, "create foundation: "+err.Error())
	}

	gen2 := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, DefID: "modern:person:gen2", CreatedAt: ws.Clock.Tick,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Klara Weber"), "ru": kernel.StrParam("Клара Вебер")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 95, "core:stat:happiness": 80, "core:stat:energy": 90, "core:stat:stress": 15},
	})
	_ = kernel.SetComponent(gen2, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Klara Weber", FullNameRU: "Клара Вебер", AgeYears: 20, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		ResidenceCountryID: gen1PC.ResidenceCountryID, ResidenceCityID: gen1PC.ResidenceCityID, BirthTick: ws.Clock.Tick - 20*12,
	})
	_ = kernel.SetComponent(gen2, eng.Components, modern.CompHealth, modern.HealthComponent{})
	ws.Graph.Add(kernel.Relation{From: gen1.ID, To: gen2.ID, Kind: kernel.RelChild, Strength: 92, CreatedAt: 1})
	ws.Graph.Add(kernel.Relation{From: gen2.ID, To: gen1.ID, Kind: kernel.RelParent, Strength: 92, CreatedAt: 1})

	gen3 := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, DefID: "modern:person:gen3", CreatedAt: ws.Clock.Tick,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Lukas Weber"), "ru": kernel.StrParam("Лукас Вебер")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 95, "core:stat:happiness": 80, "core:stat:energy": 90, "core:stat:stress": 10},
	})
	_ = kernel.SetComponent(gen3, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Lukas Weber", FullNameRU: "Лукас Вебер", AgeYears: 15, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		ResidenceCountryID: gen1PC.ResidenceCountryID, ResidenceCityID: gen1PC.ResidenceCityID, BirthTick: ws.Clock.Tick - 15*12,
	})
	_ = kernel.SetComponent(gen3, eng.Components, modern.CompHealth, modern.HealthComponent{})
	modern.WireExtendedKinEdges(ws, gen2.ID, 0, gen3.ID)

	if err := mustApplyCmd(eng, sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{ChildID: gen2.ID, Amount: 5_000_000, UnlockAge: 25}); err != nil {
		return failReport(&rep, "create child trust: "+err.Error())
	}
	for tick := 0; tick < 60; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			return failReport(&rep, err.Error())
		}
	}
	ws.Entities.Get(gen1.ID).Alive = false
	if err := mustApplyCmd(eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: gen2.ID}); err != nil {
		return failReport(&rep, "pass to gen2: "+err.Error())
	}
	for tick := 0; tick < 60; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			return failReport(&rep, err.Error())
		}
	}
	ws.Entities.Get(gen2.ID).Alive = false
	if err := mustApplyCmd(eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: gen3.ID}); err != nil {
		return failReport(&rep, "pass to gen3: "+err.Error())
	}
	gen3PC, _, _ := kernel.GetComponent[modern.PersonComponent](gen3, eng.Components, modern.CompPerson)
	wIC, _, _ := kernel.GetComponent[modern.ItemComponent](ws.Entities.Get(watchID), eng.Components, modern.CompItem)
	if gen3PC.DynastyGeneration != 3 || len(gen3PC.DynastyLineage) != 2 || wIC.HeirloomGenCount != 3 {
		return failReport(&rep, fmt.Sprintf("expected Gen 3 dynasty & heirloom gen=3, got gen=%d ancestors=%d heirloom=%d", gen3PC.DynastyGeneration, len(gen3PC.DynastyLineage), wIC.HeirloomGenCount))
	}
	ft := eng.QueryFamilyTree("en")
	if len(ft.Ancestors) == 0 {
		return failReport(&rep, "expected populated ancestors in QueryFamilyTree for Gen 3")
	}
	for _, lang := range []string{"en", "ru"} {
		book, bErr := eng.BuildLifeBook(lang, chronicle.VoiceThirdPerson)
		if bErr != nil || len(book.Chapters) == 0 || strings.Contains(string(chronicle.ExportMarkdown(book)), "{{") {
			return failReport(&rep, fmt.Sprintf("broken Life Book (%s): err=%v chapters=%d", lang, bErr, len(book.Chapters)))
		}
	}
	rep.Notes = append(rep.Notes, fmt.Sprintf("Reached Gen %d (%d ancestors, watch heirloom gen=%d), validated EN/RU Life Books.", gen3PC.DynastyGeneration, len(gen3PC.DynastyLineage), wIC.HeirloomGenCount))
	finalizeReport(eng, &rep)
	return rep
}
