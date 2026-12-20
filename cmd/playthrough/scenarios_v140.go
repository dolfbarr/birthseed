package main

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// Scenario 17 (v1.4.0): Post-IPO Governance, Family Office 2/20, Sanctions Freeze & Diaspora Network (25y).
func runBusinessEndgameFOAndDiaspora() ScenarioReport {
	rep := ScenarioReport{Name: "17. Post-IPO Governance, Family Office 2/20, Sanctions Freeze & Diaspora Network (25y)", Passed: true}
	eng, err := sim.NewPlayableModernEngine(14077, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 20_000_000_000,
	})
	if err != nil {
		rep.FailureReason = fmt.Sprintf("init engine: %v", err)
		return rep
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	capPool := eng.CapPoolID
	actorEnt := ws.Entities.Get(actorID)
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, eng.Components, modern.CompPerson)

	// 1. Found tech firm, scale, take debt tranche, take public (stays alive!), governance, R&D & buyback.
	actorEnt.BaseStats["core:stat:education"] = 95
	rawStart, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		CityID:      actorPC.ResidenceCityID,
		SectorID:    "tech",
		SeedCapital: 250_000_000,
		Archetype:   modern.BizArchetypeStandard,
	})
	var bizID kernel.EntityID
	for attempt := 0; attempt < 8 && bizID == 0; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawStart}); err != nil {
			rep.FailureReason = fmt.Sprintf("start business: %v", err)
			return rep
		}
		for _, e := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
			if b := ws.Entities.Get(e.To); b != nil && b.Alive && b.Kind == kernel.KindBusiness {
				bizID = b.ID
				break
			}
		}
		if bizID == 0 {
			_ = stepAndResolve(eng, &rep)
		}
	}
	if bizID == 0 {
		rep.FailureReason = "business failed to launch"
		return rep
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

	rawDebt, _ := sim.MarshalPayload(sim.TakeBusinessDebtPayload{BusinessID: bizID, Amount: 80_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeBusinessDebt, Payload: rawDebt}); err != nil {
		rep.FailureReason = fmt.Sprintf("take debt: %v", err)
		return rep
	}
	rawIPO, _ := sim.MarshalPayload(sim.TakeCompanyPublicPayload{BusinessID: bizID, SecondarySellPct: 10})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeCompanyPublic, Payload: rawIPO}); err != nil {
		rep.FailureReason = fmt.Sprintf("take public: %v", err)
		return rep
	}
	if !bizEnt.Alive {
		rep.FailureReason = "expected business alive post-IPO"
		return rep
	}
	rawGov, _ := sim.MarshalPayload(sim.SetCorporateGovernancePayload{BusinessID: bizID, ExecutiveRole: modern.ExecRoleExecChair, DividendPayoutBps: 2500, RDAllocBps: 1000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCorporateGovernance, Payload: rawGov}); err != nil {
		rep.FailureReason = fmt.Sprintf("governance: %v", err)
		return rep
	}
	rawRD, _ := sim.MarshalPayload(sim.LaunchRDProgramPayload{BusinessID: bizID, Kind: modern.RDKindBreakthrough})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdLaunchRDProgram, Payload: rawRD}); err != nil {
		rep.FailureReason = fmt.Sprintf("launch rd: %v", err)
		return rep
	}
	rawBB, _ := sim.MarshalPayload(sim.CorporateBuybackPayload{BusinessID: bizID, Amount: 40_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCorporateBuyback, Payload: rawBB}); err != nil {
		rep.FailureReason = fmt.Sprintf("buyback: %v", err)
		return rep
	}

	// 2. Establish SFO & raise 2/20 LP capital.
	rawFO, _ := sim.MarshalPayload(sim.EstablishFamilyOfficePayload{GPSeedAmount: 300_000_000, Strategy: modern.FOStrategyMultiAsset})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEstablishFamilyOffice, Payload: rawFO}); err != nil {
		rep.FailureReason = fmt.Sprintf("establish FO: %v", err)
		return rep
	}
	actorEnt.BaseStats["core:stat:reputation"] = 80
	for i := 0; i < 2; i++ {
		inv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: actorID, To: inv.ID, Kind: kernel.RelInvestor, Strength: 75})
	}
	foView := eng.QueryFamilyOffice("en")
	rawLP, _ := sim.MarshalPayload(sim.RaiseFOLPCapitalPayload{FOID: foView.FOID, TargetLPAmount: 400_000_000, Strategy: modern.FOStrategyGrowthVC})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRaiseFOLPCapital, Payload: rawLP}); err != nil {
		rep.FailureReason = fmt.Sprintf("raise LP: %v", err)
		return rep
	}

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
	rawRem, _ := sim.MarshalPayload(sim.SetRemittancePayload{RecipientID: parentEnt.ID, MonthlyAmount: 100_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetRemittance, Payload: rawRem}); err != nil {
		rep.FailureReason = fmt.Sprintf("set remittance: %v", err)
		return rep
	}
	rawSp, _ := sim.MarshalPayload(sim.SponsorRelativeVisaPayload{RelativeID: parentEnt.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSponsorRelativeVisa, Payload: rawSp}); err != nil {
		rep.FailureReason = fmt.Sprintf("sponsor relative: %v", err)
		return rep
	}

	// 4. Advance 25 years (300 ticks) with automatic interrupt resolution.
	for i := 0; i < 300; i++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			rep.FailureReason = fmt.Sprintf("step tick %d: %v", i, err)
			return rep
		}
	}
	finalizeReport(eng, &rep)
	return rep
}
