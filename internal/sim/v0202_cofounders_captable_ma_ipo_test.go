package sim_test

import (
	"fmt"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/sim/wire"
)

func v0202ClearInterrupts(eng *sim.Engine) {
	eng.State.PendingInterrupts = nil
}

func v0202AdvanceClean(t *testing.T, eng *sim.Engine, months int) {
	t.Helper()
	for i := 0; i < months; i++ {
		v0202ClearInterrupts(eng)
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("Advance month %d: %v", i, err)
		}
		v0202ClearInterrupts(eng)
	}
}

func TestV0202CofoundersPitchVestingReliefPruningAndDispute(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(202620, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       29,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000_000,
		StartingEducation: 95,
		BiologicalSex:     modern.BioSexMale,
		GenderIdentity:    modern.GenderMan,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:reputation"] = 85
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Add living adult contacts in NYC using valid core.bilingual NameRefs.
	addContact := func(name string, strength float64) kernel.EntityID {
		p := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPerson,
			DefID:     "modern:person:npc",
			NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam(name), "ru": kernel.StrParam(name)}),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		_ = kernel.SetComponent(p, eng.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: name, FullNameRU: name, AgeYears: 30,
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: p.ID, Kind: kernel.RelColleague, Strength: strength})
		return p.ID
	}
	c1 := addContact("Elena Vance", 78)

	// 1. cofounder_pitch "full" spawns a persistent 60/40 KindBusiness with 48m/12m vesting and "cofounder" relation tag.
	opp := kernel.Opportunity{
		ID:        "opp_v0202_pitch",
		Kind:      "cofounder_pitch",
		Category:  modern.OppCatBusiness,
		TargetID:  c1,
		Resource:  "usd",
		Price:     1_000_000,
		ExpiresAt: ws.Clock.Tick + 6,
		Title:     kernel.NewTextRef("modern.opp.cofounder_pitch", nil),
	}
	ws.Opportunities = append(ws.Opportunities, opp)
	mustApplyOK(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: opp.ID, ChoiceID: "full"})

	// Re-try if RNG roll on 56% base rate missed on attempt 1.
	for try := 0; try < 10 && len(eng.QueryBusinesses("en")) == 0; try++ {
		eng.Advance(1)
		v0202ClearInterrupts(eng)
		opp.ID = fmt.Sprintf("opp_v0202_pitch_%d", try)
		opp.ExpiresAt = ws.Clock.Tick + 6
		ws.Opportunities = append(ws.Opportunities, opp)
		_ = applyCmdErr(eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: opp.ID, ChoiceID: "full"})
	}
	bizRows := eng.QueryBusinesses("en")
	if len(bizRows) == 0 {
		t.Fatal("expected cofounder_pitch full to establish a persistent KindBusiness")
	}
	pitchBizID := bizRows[0].BusinessID
	pitchEnt := ws.Entities.Get(pitchBizID)
	fcPitch, _, _ := kernel.GetComponent[modern.FirmComponent](pitchEnt, eng.Components, modern.CompFirm)
	if modern.FounderEquityBps(fcPitch, actor.ID) >= 10_000 || len(fcPitch.CapTable) != 2 {
		t.Fatalf("expected 60/40 CapTable on pitched business, got FounderBps=%d cap=%+v", modern.FounderEquityBps(fcPitch, actor.ID), fcPitch.CapTable)
	}
	hasCofTag := false
	for _, rid := range ws.Graph.FindBetween(actor.ID, c1, kernel.RelColleague) {
		if r := ws.Graph.Get(rid); r != nil && modern.HasRelationTag(r, "cofounder") {
			hasCofTag = true
		}
	}
	if !hasCofTag {
		t.Fatal("expected cofounder_pitch full to tag contact relation with 'cofounder'")
	}

	// Verify 48m / 12m vesting math across cliff.
	var cofHolder modern.EquityHolder
	for _, h := range fcPitch.CapTable {
		if h.Role == modern.EquityRoleCofounder {
			cofHolder = h
		}
	}
	if cofHolder.VestCliffMonths != 12 || cofHolder.VestTotalMonths != 48 {
		t.Fatalf("expected 12m cliff / 48m total vest, got %+v", cofHolder)
	}
	if v6 := modern.VestedEquityBps(cofHolder, cofHolder.VestStartTick+6); v6 != 0 {
		t.Fatalf("expected 0 vested equity before 12m cliff, got %d", v6)
	}
	if v24 := modern.VestedEquityBps(cofHolder, cofHolder.VestStartTick+24); v24 != cofHolder.EquityBps/2 {
		t.Fatalf("expected 50%% vested at month 24 (%d), got %d", cofHolder.EquityBps/2, v24)
	}

	// Verify BW relief comparing solo self-managed vs co-founder backed firm + CapTable normalization.
	soloBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:business:tech", Alive: true})
	_ = ws.Ledger.Mint(0, soloBiz.ID, "usd", 50_000_000, "seed")
	_ = kernel.SetComponent(soloBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd", Headcount: 25,
		PlayerOwned: true, HasGM: false, Productivity: 1.4, MarketShare: 0.08, Archetype: modern.BizArchetypeSaaSDigital,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: soloBiz.ID, Kind: kernel.RelOwns})
	v0202AdvanceClean(t, eng, 1)
	pcSoloBW, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	bwSolo := pcSoloBW.BandwidthUsed

	c2 := addContact("Marcus Sterling", 78)
	eligible := eng.QueryEligibleCofounders("en", soloBiz.ID)
	if len(eligible) == 0 {
		t.Fatal("expected Marcus Sterling in QueryEligibleCofounders")
	}
	mustApplyOK(t, eng, sim.CmdRecruitCofounder, sim.RecruitCofounderPayload{
		BusinessID: soloBiz.ID, PersonID: c2, EquityBps: 2500,
	})
	v0202AdvanceClean(t, eng, 1)
	pcCofBW, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	bwWithCof := pcCofBW.BandwidthUsed
	if bwWithCof >= bwSolo {
		t.Fatalf("expected co-founder to relieve self-managed business BW drain (%d -> %d)", bwSolo, bwWithCof)
	}

	// Duplicate co-founder or breaching founder floor (>70% cumulative grant) must block cleanly.
	dupRaw, _ := sim.MarshalPayload(sim.RecruitCofounderPayload{BusinessID: soloBiz.ID, PersonID: c2, EquityBps: 1000})
	if prevDup := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRecruitCofounder, Payload: dupRaw}); prevDup.Valid {
		t.Fatal("expected duplicate cofounder recruitment to fail preview")
	}
	hugeRaw, _ := sim.MarshalPayload(sim.RecruitCofounderPayload{BusinessID: soloBiz.ID, PersonID: c1, EquityBps: 6000})
	if prevHuge := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRecruitCofounder, Payload: hugeRaw}); prevHuge.Valid {
		t.Fatal("expected >30%% floor breach to fail preview")
	}

	// 2. Social pruning immunity: weak co-founder (Strength=8) stays alive across social tick maintenance!
	for _, rid := range ws.Graph.FindBetween(actor.ID, c2, kernel.RelColleague) {
		if r := ws.Graph.Get(rid); r != nil {
			r.Strength = 8
		}
	}
	v0202AdvanceClean(t, eng, 14)
	if len(ws.Graph.FindBetween(actor.ID, c2, kernel.RelColleague)) == 0 {
		t.Fatal("expected active cofounder-tagged relation to survive pruning")
	}

	// 3. Dispute interrupt: exercise "compromise", "part_ways", and "buyout".
	for _, choice := range []string{"compromise", "part_ways", "buyout"} {
		v0202ClearInterrupts(eng)
		if choice == "part_ways" || choice == "buyout" {
			// Ensure Marcus has clean active CapTable entry.
			fcNow, _, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(soloBiz.ID), eng.Components, modern.CompFirm)
			hasMarcus := false
			for _, h := range fcNow.CapTable {
				if h.HolderID == c2 && h.Active {
					hasMarcus = true
				}
			}
			if !hasMarcus {
				_ = ws.Ledger.Mint(ws.Clock.Tick, soloBiz.ID, "usd", 10_000_000, "test")
				fcNow.CapTable = append(fcNow.CapTable, modern.EquityHolder{
					HolderID: c2, Role: modern.EquityRoleCofounder, EquityBps: 2000,
					VestStartTick: ws.Clock.Tick - 24, VestCliffMonths: 12, VestTotalMonths: 48, Active: true,
				})
				modern.NormalizeCapTable(&fcNow, actor.ID)
				_ = kernel.SetComponent(ws.Entities.Get(soloBiz.ID), eng.Components, modern.CompFirm, fcNow)
			}
		}
		intrID := fmt.Sprintf("biz_dispute_test_%s", choice)
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:                intrID,
			StoryletID:        "biz_cofounder_dispute",
			Tick:              ws.Clock.Tick,
			TargetID:          soloBiz.ID,
			SecondaryTargetID: c2,
			Resource:          "usd",
			Amount:            500_000,
			Choices: []kernel.InterruptChoice{
				{ID: "compromise"},
				{ID: "buyout"},
				{ID: "part_ways"},
			},
		})
		mustApplyOK(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
			InterruptID: intrID,
			ChoiceID:    choice,
		})
	}
	fcSoloEnd, _, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(soloBiz.ID), eng.Components, modern.CompFirm)
	if modern.FounderEquityBps(fcSoloEnd, actor.ID) != 10_000 {
		t.Fatalf("expected 100%% founder equity after buyout, got %d", modern.FounderEquityBps(fcSoloEnd, actor.ID))
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation failed: %v", err)
	}
}

func TestV0202FundingRoundsCapTableDilutionWaterfallAndBoardPressure(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(202621, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       31,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   1_000_000_000,
		StartingEducation: 92,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Advance 3 months so LastRoundTick > 0 matches realistic 3m revenue traction.
	v0202AdvanceClean(t, eng, 3)

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:business:tech", Alive: true})
	_ = ws.Ledger.Mint(0, biz.ID, "usd", 200_000_000, "seed")
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd",
		Headcount: 40, PlayerOwned: true, HasGM: true, Productivity: 1.75, MarketShare: 0.14,
		Archetype:      modern.BizArchetypeSaaSDigital,
		MonthlyRevenue: 30_000_000,
		TrailingEBITDA: []kernel.Amount{8_000_000, 9_000_000, 10_000_000},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	rows := eng.QueryBusinesses("en")
	if len(rows) != 1 || !rows[0].CanRaiseRound || rows[0].NextRoundStage != modern.FundingStageSeed {
		t.Fatalf("expected eligible Seed round, got %+v", rows)
	}

	// 1. Seed round: verify GuaranteedDeltas parity & dilution (10000 -> 8500).
	seedPayload := sim.RaiseFundingRoundPayload{BusinessID: biz.ID, SecondaryPct: 0}
	seedRaw, _ := sim.MarshalPayload(seedPayload)
	prevSeed := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRaiseFundingRound, Payload: seedRaw})
	if !prevSeed.Valid || len(prevSeed.GuaranteedDeltas) == 0 {
		t.Fatalf("expected valid Seed preview with GuaranteedDeltas, got %+v", prevSeed)
	}
	mustApplyOK(t, eng, sim.CmdRaiseFundingRound, seedPayload)
	actualFirmCash := sim.FormatHumanMoney(ws.Ledger.Balance(biz.ID, "usd"), "$")
	if prevSeed.GuaranteedDeltas[0].After != actualFirmCash {
		t.Fatalf("Seed firm cash parity mismatch: plan=%q actual=%q", prevSeed.GuaranteedDeltas[0].After, actualFirmCash)
	}
	fcSeed, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
	if fcSeed.FundingStage != modern.FundingStageSeed || modern.FounderEquityBps(fcSeed, actor.ID) != 8500 {
		t.Fatalf("expected Seed stage with 8500 founder bps, got stage=%s bps=%d", fcSeed.FundingStage, modern.FounderEquityBps(fcSeed, actor.ID))
	}

	// Cooldown block right after Seed round.
	serARaw, _ := sim.MarshalPayload(sim.RaiseFundingRoundPayload{BusinessID: biz.ID})
	if prevCool := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRaiseFundingRound, Payload: serARaw}); prevCool.Valid || prevCool.Status != wire.ActionStatusCooldown {
		t.Fatalf("expected 12m cooldown block after Seed, got %+v", prevCool)
	}

	// Advance 12 months, step valuation via growth, raise Series A w/ 10% Secondary (exercises CGT & Board Seat).
	v0202AdvanceClean(t, eng, 12)
	fcPreA, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
	fcPreA.TrailingEBITDA = []kernel.Amount{30_000_000, 32_000_000, 34_000_000, 36_000_000, 38_000_000, 42_000_000}
	fcPreA.MonthlyRevenue = 120_000_000
	fcPreA.PositiveEBITDAStreak = 6
	fcPreA.Headcount = 110
	fcPreA.MarketShare = 0.22
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, fcPreA)

	actorCashBeforeA := ws.Ledger.Balance(actor.ID, "usd")
	mustApplyOK(t, eng, sim.CmdRaiseFundingRound, sim.RaiseFundingRoundPayload{BusinessID: biz.ID, SecondaryPct: 10})
	actorCashAfterA := ws.Ledger.Balance(actor.ID, "usd")
	if actorCashAfterA <= actorCashBeforeA {
		t.Fatalf("expected net secondary liquidity payout after CGT on Series A (%d -> %d)", actorCashBeforeA, actorCashAfterA)
	}
	fcPostA, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
	if fcPostA.FundingStage != modern.FundingStageSeriesA || !modern.HasBoardSeat(fcPostA) {
		t.Fatalf("expected Series A with active board seat, got stage=%s board=%v", fcPostA.FundingStage, modern.HasBoardSeat(fcPostA))
	}

	// Verify Series B dilution & >= 20% founder floor.
	v0202AdvanceClean(t, eng, 12)
	fcPreB, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
	fcPreB.TrailingEBITDA = []kernel.Amount{80_000_000, 90_000_000, 100_000_000, 105_000_000, 110_000_000, 115_000_000}
	fcPreB.MonthlyRevenue = 250_000_000
	fcPreB.PositiveEBITDAStreak = 6
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, fcPreB)
	mustApplyOK(t, eng, sim.CmdRaiseFundingRound, sim.RaiseFundingRoundPayload{BusinessID: biz.ID, SecondaryPct: 5})
	fcPostB, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
	if modern.FounderEquityBps(fcPostB, actor.ID) < modern.MinFounderFloorBps {
		t.Fatalf("expected founder equity >= %d bps floor, got %d", modern.MinFounderFloorBps, modern.FounderEquityBps(fcPostB, actor.ID))
	}

	// 2. 1x non-participating liquidation preference waterfall check on low vs high exit.
	lowFounder, _ := modern.ComputeExitWaterfall(fcPostB, actor.ID, fcPostB.InvestorPrincipal/2, ws.Clock.Tick)
	if lowFounder >= 100 {
		t.Fatalf("expected 1x liq pref senior stack to absorb down-round exit before common, got founder=%d", lowFounder)
	}
	highFounder, _ := modern.ComputeExitWaterfall(fcPostB, actor.ID, fcPostB.InvestorPrincipal*20, ws.Clock.Tick)
	if highFounder <= 0 {
		t.Fatalf("expected pro-rata common conversion on high exit, got %d", highFounder)
	}

	// 3. Board Pressure interrupt resolution across all 3 choices.
	for _, ch := range []string{"growth_plan", "install_gm", "bridge_dilution"} {
		intrID := "biz_board_" + ch
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: intrID, StoryletID: "biz_board_pressure", Tick: ws.Clock.Tick, TargetID: biz.ID,
			Choices: []kernel.InterruptChoice{{ID: "growth_plan"}, {ID: "install_gm"}, {ID: "bridge_dilution"}},
		})
		mustApplyOK(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intrID, ChoiceID: ch})
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation failed: %v", err)
	}
}

func TestV0202MAAndStrategicBuyoutAndEmployeeRehoming(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(202622, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       34,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   8_000_000_000,
		StartingEducation: 92,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Player buyer firm (tech in NYC) with plenty of acquisition cash & EBITDA.
	buyer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:business:tech", Alive: true})
	_ = ws.Ledger.Mint(0, buyer.ID, "usd", 4_000_000_000, "seed")
	_ = kernel.SetComponent(buyer, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd",
		Headcount: 45, PlayerOwned: true, HasGM: true, Productivity: 1.8, MarketShare: 0.28,
		Archetype:      modern.BizArchetypeSaaSDigital,
		TrailingEBITDA: []kernel.Amount{45_000_000, 48_000_000, 50_000_000},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: buyer.ID, Kind: kernel.RelOwns})

	// Rival firm with large idle cash balance + NPC employee (Career + Visa + Vesting).
	rival := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindFirm,
		DefID:   "modern:firm:rival_saas",
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Rival Cloud Corp"), "ru": kernel.StrParam("Rival Cloud Corp")}),
		Alive:   true,
	})
	targetCash := kernel.Amount(150_000_000)
	_ = ws.Ledger.Mint(0, rival.ID, "usd", targetCash, "rival_cash")
	_ = kernel.SetComponent(rival, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd",
		Headcount: 18, PlayerOwned: false, Productivity: 1.2, MarketShare: 0.08,
		TrailingEBITDA: []kernel.Amount{2_000_000, 2_200_000, 2_400_000},
	})

	npcEmp := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		DefID:     "modern:person:npc",
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Sam Lee"), "ru": kernel.StrParam("Сэм Ли")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 15, "core:stat:education": 80},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(npcEmp, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Sam Lee", FullNameRU: "Сэм Ли",
		AgeYears: 31, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		ActiveVisas: []modern.VisaRecord{{CountryISO3: "USA", Kind: modern.VisaSkilledWork, SponsorFirmID: rival.ID, ExpiresAtTick: ws.Clock.Tick + 36}},
	})
	_ = kernel.SetComponent(npcEmp, eng.Components, modern.CompCareer, modern.CareerComponent{
		SectorID: "tech", CareerDefID: "software_engineer", EmployerID: rival.ID, MonthlySalary: 1_200_000,
	})
	ws.Graph.Add(kernel.Relation{From: npcEmp.ID, To: rival.ID, Kind: kernel.RelEmployedBy})
	ws.Contracts.NextID++
	ws.Contracts.Vesting = append(ws.Contracts.Vesting, kernel.VestingSchedule{
		ID: ws.Contracts.NextID, Grantor: rival.ID, Recipient: npcEmp.ID, TargetEntityID: eng.QueryMarkets("en", 0, 0).Equities[0].MarketID, TotalUnits: 100, CliffTick: 1, EndTick: 48,
	})
	ws.Contracts.RebuildIndexes()

	// Advance 3 ticks so rival satisfies >= 3m operating history in QueryAcquirableFirms.
	v0202AdvanceClean(t, eng, 3)

	// Test player-employer acquisition guard.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{EmployerID: rival.ID, SectorID: "tech"})
	empBlockRaw, _ := sim.MarshalPayload(sim.AcquireFirmPayload{BuyerBusinessID: buyer.ID, TargetFirmID: rival.ID, LeveragePct: 50})
	if prevSelf := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAcquireFirm, Payload: empBlockRaw}); prevSelf.Valid || prevSelf.Status != wire.ActionStatusBlocked {
		t.Fatalf("expected own employer acquisition to be blocked, got %+v", prevSelf)
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{})

	// QueryAcquirableFirms & anti-cash-strip price floor.
	targets := eng.QueryAcquirableFirms("en", buyer.ID)
	var rivalQuote *sim.AcquirableFirmRow
	for i := range targets {
		if targets[i].FirmID == rival.ID {
			rivalQuote = &targets[i]
		}
	}
	if rivalQuote == nil || rivalQuote.TotalPrice <= targetCash {
		t.Fatalf("expected rival quote with TotalPrice > targetCash (%d), got %+v", targetCash, rivalQuote)
	}

	// Execute 50% LBO M&A while watching EventBus for EventFirmBankrupt.
	sawBankrupt := false
	eng.Bus.Subscribe(modern.EventFirmBankrupt, func(_ *kernel.TickContext, _ kernel.Event) error {
		sawBankrupt = true
		return nil
	})
	mustApplyOK(t, eng, sim.CmdAcquireFirm, sim.AcquireFirmPayload{BuyerBusinessID: buyer.ID, TargetFirmID: rival.ID, LeveragePct: 50})

	if sawBankrupt {
		t.Fatal("M&A acquisition must re-home employees without emitting EventFirmBankrupt")
	}
	if ws.Entities.Get(rival.ID).Alive || ws.Ledger.Balance(rival.ID, "usd") != 0 {
		t.Fatalf("expected acquired rival deactivated and cash swept, alive=%v bal=%d", ws.Entities.Get(rival.ID).Alive, ws.Ledger.Balance(rival.ID, "usd"))
	}
	fcBuyerAfter, _, _ := kernel.GetComponent[modern.FirmComponent](buyer, eng.Components, modern.CompFirm)
	if fcBuyerAfter.Headcount <= 45 || fcBuyerAfter.MarketShare <= 0.28 || fcBuyerAfter.DebtPrincipal <= 0 {
		t.Fatalf("expected buyer headcount/marketShare/LBO debt increase, got %+v", fcBuyerAfter)
	}
	carNPC, _, _ := kernel.GetComponent[modern.CareerComponent](npcEmp, eng.Components, modern.CompCareer)
	pcNPC, _, _ := kernel.GetComponent[modern.PersonComponent](npcEmp, eng.Components, modern.CompPerson)
	if carNPC.EmployerID != buyer.ID || pcNPC.ActiveVisas[0].SponsorFirmID != buyer.ID || len(ws.Graph.FindBetween(npcEmp.ID, buyer.ID, kernel.RelEmployedBy)) == 0 {
		t.Fatalf("expected NPC Career, Visa & RelEmployedBy re-homed to buyer %d, got emp=%d visa=%d", buyer.ID, carNPC.EmployerID, pcNPC.ActiveVisas[0].SponsorFirmID)
	}
	if ws.Contracts.Vesting[len(ws.Contracts.Vesting)-1].Grantor != buyer.ID {
		t.Fatalf("expected Vesting grantor re-homed to buyer %d, got %d", buyer.ID, ws.Contracts.Vesting[len(ws.Contracts.Vesting)-1].Grantor)
	}

	// Strategic buyout offer: decline first, then re-trigger and accept!
	fcBuy, _, _ := kernel.GetComponent[modern.FirmComponent](buyer, eng.Components, modern.CompFirm)
	fcBuy.StrategicOfferCooldownUntil = 0
	fcBuy.LastRoundTick = 0
	fcBuy.LastValuation = 2_000_000_000
	fcBuy.MarketShare = 0.35
	_ = kernel.SetComponent(buyer, eng.Components, modern.CompFirm, fcBuy)

	var buyoutIntr *kernel.PendingInterrupt
	for tick := 0; tick < 6 && buyoutIntr == nil; tick++ {
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("Advance buyout %d: %v", tick, err)
		}
		for i := range ws.PendingInterrupts {
			if ws.PendingInterrupts[i].StoryletID == "biz_strategic_buyout_offer" {
				cp := ws.PendingInterrupts[i]
				buyoutIntr = &cp
				break
			}
		}
		if buyoutIntr == nil {
			v0202ClearInterrupts(eng)
		}
	}
	if buyoutIntr == nil || buyoutIntr.Choices[0].ID != "decline" {
		t.Fatalf("expected strategic buyout interrupt with free Choices[0]=decline, got %+v", buyoutIntr)
	}
	ws.PendingInterrupts = []kernel.PendingInterrupt{*buyoutIntr}
	mustApplyOK(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: buyoutIntr.ID, ChoiceID: "decline"})
	if !ws.Entities.Get(buyer.ID).Alive {
		t.Fatal("expected declined strategic buyout to keep business alive")
	}

	// Resolve accept directly -> clean exit proceeds + CGT + deactivated buyer.
	cashPreBuyout := ws.Ledger.Balance(actor.ID, "usd")
	v0202ClearInterrupts(eng)
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "biz_buyout_accept", StoryletID: "biz_strategic_buyout_offer", Tick: ws.Clock.Tick,
		TargetID: buyer.ID, Resource: "usd", Amount: 3_000_000_000,
		Choices: []kernel.InterruptChoice{{ID: "decline"}, {ID: "accept"}},
	})
	mustApplyOK(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "biz_buyout_accept", ChoiceID: "accept"})
	if ws.Entities.Get(buyer.ID).Alive || ws.Ledger.Balance(actor.ID, "usd") <= cashPreBuyout {
		t.Fatalf("expected accepted buyout exit cash payout and deactivation")
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation failed: %v", err)
	}
}

func TestV0202IPORequirementsListingLockupEarningsRSUAndRedenomination(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(202623, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       36,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   10_000_000_000,
		StartingEducation: 94,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// 1. Sub-$50M EV or <24m streak must fail IPO gate.
	// Advance 3 months so LastRoundTick > 0 matches realistic 3m revenue traction.
	v0202AdvanceClean(t, eng, 3)

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:business:tech", Alive: true})
	_ = ws.Ledger.Mint(0, biz.ID, "usd", 1_000_000_000, "seed")
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd",
		Headcount: 150, PlayerOwned: true, HasGM: true, Productivity: 2.0, MarketShare: 0.30,
		Archetype: modern.BizArchetypeSaaSDigital, SeedCapital: 100_000_000,
		MonthlyRevenue:       1_200_000_000,
		TrailingEBITDA:       []kernel.Amount{600_000_000, 620_000_000, 650_000_000},
		PositiveEBITDAStreak: 12,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	ipoRaw, _ := sim.MarshalPayload(sim.TakeCompanyPublicPayload{BusinessID: biz.ID, SecondarySellPct: 15})
	if prevGate := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeCompanyPublic, Payload: ipoRaw}); prevGate.Valid {
		t.Fatal("expected IPO blocked when PositiveEBITDAStreak < 24")
	}

	// Meet 24m profit streak & >=$50M EV and go public.
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
	fc.PositiveEBITDAStreak = 24
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, fc)

	nwBeforeIPO := eng.NetWorthUSD(actor.ID)
	mustApplyOK(t, eng, sim.CmdTakeCompanyPublic, sim.TakeCompanyPublicPayload{BusinessID: biz.ID, SecondarySellPct: 20})

	fcPostIPO, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
	if fcPostIPO.FundingStage != modern.FundingStagePublic || fcPostIPO.PublicMarketID == 0 || fcPostIPO.Ticker == "" {
		t.Fatalf("expected public IPO state on firm, got %+v", fcPostIPO)
	}
	// Firm valuation must not double-count once PublicMarketID != 0.
	if firmOnlyEV := modern.ComputeOwnerFirmEquityValue(fcPostIPO, ws.Ledger.Balance(biz.ID, "usd"), actor.ID, ws.Clock.Tick); firmOnlyEV != 0 {
		t.Fatalf("expected ComputeOwnerFirmEquityValue == 0 post-IPO, got %d", firmOnlyEV)
	}
	nwAfterIPO := eng.NetWorthUSD(actor.ID)
	if nwAfterIPO <= nwBeforeIPO/2 || nwAfterIPO > nwBeforeIPO*2 {
		t.Fatalf("expected coherent post-IPO net worth (no double count): before=%d after=%d", nwBeforeIPO, nwAfterIPO)
	}

	// QueryMarkets(0, 0) puts IsCompanyListing FIRST before all 48 sector indices.
	mkts := eng.QueryMarkets("en", 0, 0)
	if len(mkts.Equities) <= 48 || !mkts.Equities[0].IsCompanyListing || mkts.Equities[0].MarketID != fcPostIPO.PublicMarketID {
		t.Fatalf("expected IPO company listing at Equities[0] among %d markets, got %+v", len(mkts.Equities), mkts.Equities[0])
	}
	if mkts.Equities[0].FounderLockupLeft != 6 {
		t.Fatalf("expected 6m founder lockup, got %d", mkts.Equities[0].FounderLockupLeft)
	}

	// Lockup blocks CmdSellAsset on founder IPO shares for 6 months.
	sellRaw, _ := sim.MarshalPayload(sim.SellAssetPayload{MarketID: fcPostIPO.PublicMarketID, Qty: 100})
	if prevLock := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSellAsset, Payload: sellRaw}); prevLock.Valid || prevLock.Status != wire.ActionStatusCooldown {
		t.Fatalf("expected 6m IPO founder lockup block in CmdSellAsset, got %+v", prevLock)
	}

	// Advance 6 months: unlocks shares + triggers at least 2 quarterly earnings reports.
	v0202AdvanceClean(t, eng, 6)
	mEnt := ws.Entities.Get(fcPostIPO.PublicMarketID)
	mcPost, _, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket)
	if mcPost.LastEarningsTick == 0 {
		t.Fatal("expected quarterly IPO earnings tick after 6 months")
	}
	sawEarningsChron := false
	for _, c := range ws.Chronicle {
		if c.Text.Key == "modern.chron.ipo_quarterly_earnings" {
			sawEarningsChron = true
			break
		}
	}
	if !sawEarningsChron {
		t.Fatal("expected modern.chron.ipo_quarterly_earnings chronicle beat after quarterly IPO earnings")
	}

	// After 6m lockup expires, CmdSellAsset succeeds.
	mustApplyOK(t, eng, sim.CmdSellAsset, sim.SellAssetPayload{MarketID: fcPostIPO.PublicMarketID, Qty: 10})

	// Employer RSU grant must NEVER select an IsCompanyListing market even when it is first in sorted order.
	ws.Contracts.Vesting = nil
	ws.Contracts.RebuildIndexes()
	grantDegreeForTest(eng, modern.DegreeBachelors, "cs_ict", "USA")
	if !hireViaInterviewLoop(t, eng, "software_engineer", pc.ResidenceCityID, modern.RemoteOnsite) {
		t.Fatal("expected software_engineer hire for RSU check")
	}
	if len(ws.Contracts.Vesting) == 0 {
		t.Fatal("expected RSU VestingSchedule on software_engineer hire")
	}
	for _, v := range ws.Contracts.Vesting {
		if v.TargetEntityID == fcPostIPO.PublicMarketID {
			t.Fatalf("expected grantEmployerRSU to exclude IsCompanyListing market %d", fcPostIPO.PublicMarketID)
		}
	}

	// Redenomination rescales CapTable InvestedPrincipal & LastValuation on an alive firm & IPO Market Price once.
	redBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:business:tech", Alive: true})
	_ = ws.Ledger.Mint(ws.Clock.Tick, redBiz.ID, "usd", 25_000_000, "seed")
	_ = kernel.SetComponent(redBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd",
		Headcount: 15, PlayerOwned: true, HasGM: true, Productivity: 1.5,
		FundingStage: modern.FundingStageSeed, LastValuation: 50_000_000,
		CapTable: []modern.EquityHolder{
			{HolderID: actor.ID, Role: modern.EquityRoleFounder, EquityBps: 8500, Active: true},
			{HolderID: eng.CapPoolID, Role: modern.EquityRoleAngel, RoundStage: modern.FundingStageSeed, EquityBps: 1500, InvestedPrincipal: 10_000_000, LiqPrefMultBps: 10_000, Active: true},
		},
	})
	mcPreR, _, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket)
	pricePre := mcPreR.Price

	if err := ws.RedenominateAll("usd", 100); err != nil {
		t.Fatalf("RedenominateAll: %v", err)
	}
	eng.Bus.Emit(kernel.Event{
		Type:    modern.EventCurrencyRedenominated,
		Tick:    ws.Clock.Tick,
		Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 100},
	})
	if err := eng.Bus.Drain(&kernel.TickContext{State: ws, Bus: eng.Bus, Components: eng.Components}); err != nil {
		t.Fatalf("Bus.Drain redenom: %v", err)
	}
	fcPostR, _, _ := kernel.GetComponent[modern.FirmComponent](redBiz, eng.Components, modern.CompFirm)
	if fcPostR.LastValuation != 500_000 || fcPostR.CapTable[1].InvestedPrincipal != 100_000 {
		t.Fatalf("expected LastValuation=500000 and CapTable InvestedPrincipal=100000 after /100 redenom, got val=%d inv=%d",
			fcPostR.LastValuation, fcPostR.CapTable[1].InvestedPrincipal)
	}
	mcPostR, _, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket)
	if pricePre > 100 && mcPostR.Price == pricePre {
		t.Fatalf("expected IPO Market Price rescaled on redenom, still %d", mcPostR.Price)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation failed: %v", err)
	}
}

func applyCmdErr(eng *sim.Engine, cmdType string, payload any) error {
	raw, _ := sim.MarshalPayload(payload)
	_, err := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	return err
}
