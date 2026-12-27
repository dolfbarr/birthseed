package main

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// Scenario 17 (v1.4.0): Post-IPO Governance, Family Office 2/20, Sanctions Freeze & Diaspora Network (25y).
func runBusinessEndgameFOAndDiaspora() ScenarioReport {
	sc := newScenarioCtx("17. Post-IPO Governance, Family Office 2/20, Sanctions Freeze & Diaspora Network (25y)")
	eng := sc.newPlayable(14077, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 20_000_000_000,
	})
	if sc.failed {
		return sc.rep
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	capPool := eng.CapPoolID
	actorEnt := ws.Entities.Get(actorID)
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, eng.Components, modern.CompPerson)

	// 1. Found tech firm, scale, take debt tranche, take public (stays alive!), governance, R&D & buyback.
	actorEnt.BaseStats["core:stat:education"] = 95
	var bizID kernel.EntityID
	for attempt := 0; attempt < 8 && bizID == 0 && !sc.failed; attempt++ {
		sc.apply(eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
			CityID:      actorPC.ResidenceCityID,
			SectorID:    "tech",
			SeedCapital: 250_000_000,
			Archetype:   modern.BizArchetypeStandard,
		}, "start business")
		for _, e := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
			if b := ws.Entities.Get(e.To); b != nil && b.Alive && b.Kind == kernel.KindBusiness {
				bizID = b.ID
				break
			}
		}
		if bizID == 0 {
			_ = stepAndResolve(eng, &sc.rep)
		}
	}
	if !sc.require(bizID != 0, "business failed to launch") {
		return sc.rep
	}
	bizEnt := ws.Entities.Get(bizID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	fc.Headcount = 32
	fc.PositiveEBITDAStreak = 24
	fc.LastValuation = 6_000_000_000
	fc.TrailingEBITDA = make([]kernel.Amount, 12)
	for i := range fc.TrailingEBITDA {
		fc.TrailingEBITDA[i] = 180_000_000
	}
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc)
	_ = ws.Ledger.Transfer(ws.Clock.Tick, capPool, bizID, kernel.ReserveCurrency, 500_000_000, "playthrough:biz_seed", true)

	sc.apply(eng, sim.CmdTakeBusinessDebt, sim.TakeBusinessDebtPayload{BusinessID: bizID, Amount: 80_000_000}, "take debt")
	sc.apply(eng, sim.CmdTakeCompanyPublic, sim.TakeCompanyPublicPayload{BusinessID: bizID, SecondarySellPct: 10}, "take public")
	sc.require(bizEnt.Alive, "expected business alive post-IPO")
	sc.apply(eng, sim.CmdSetCorporateGovernance, sim.SetCorporateGovernancePayload{BusinessID: bizID, ExecutiveRole: modern.ExecRoleExecChair, DividendPayoutBps: 2500, RDAllocBps: 1000}, "governance")
	sc.apply(eng, sim.CmdLaunchRDProgram, sim.LaunchRDProgramPayload{BusinessID: bizID, Kind: modern.RDKindBreakthrough}, "launch rd")
	sc.apply(eng, sim.CmdCorporateBuyback, sim.CorporateBuybackPayload{BusinessID: bizID, Amount: 40_000_000}, "buyback")

	// 2. Establish SFO & raise 2/20 LP capital.
	sc.apply(eng, sim.CmdEstablishFamilyOffice, sim.EstablishFamilyOfficePayload{GPSeedAmount: 300_000_000, Strategy: modern.FOStrategyMultiAsset}, "establish FO")
	actorEnt.BaseStats["core:stat:reputation"] = 80
	for i := 0; i < 2; i++ {
		inv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: actorID, To: inv.ID, Kind: kernel.RelInvestor, Strength: 75})
	}
	foView := eng.QueryFamilyOffice("en")
	sc.apply(eng, sim.CmdRaiseFOLPCapital, sim.RaiseFOLPCapitalPayload{FOID: foView.FOID, TargetLPAmount: 400_000_000, Strategy: modern.FOStrategyGrowthVC}, "raise LP")

	// 3. Diaspora remittance & family reunification sponsorship.
	berlinID := findCityByDef(eng, "modern:city:ber")
	var deuID kernel.EntityID
	if ci, okC, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(berlinID), eng.Components, modern.CompCity); okC {
		deuID = ci.CountryID
	}
	parentEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, CreatedAt: ws.Clock.Tick})
	_ = kernel.SetComponent(parentEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Maria Novak", FullNameRU: "Мария Новак", AgeYears: 67,
		CitizenshipCountryID: deuID, ResidenceCountryID: deuID, ResidenceCityID: berlinID,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: parentEnt.ID, Kind: kernel.RelParent, Strength: 75})
	sc.apply(eng, sim.CmdSetRemittance, sim.SetRemittancePayload{RecipientID: parentEnt.ID, MonthlyAmount: 100_000}, "set remittance")
	sc.apply(eng, sim.CmdSponsorRelativeVisa, sim.SponsorRelativeVisaPayload{RelativeID: parentEnt.ID}, "sponsor relative")

	// 4. Advance 25 years (300 ticks) with automatic interrupt resolution.
	sc.stepN(eng, 300)
	return sc.finish(eng)
}
