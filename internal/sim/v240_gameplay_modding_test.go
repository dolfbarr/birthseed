package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV240ChildhoodRetirementCorporateAndStoryletVerbs(t *testing.T) {
	t.Parallel()

	// 1. Childhood Activity (age 10) + monthly stat progression.
	engChild, err := sim.NewPlayableModernEngine(240101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 10, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 500_000, StartingEducation: 30,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine child: %v", err)
	}
	engChild.State.PendingInterrupts = nil
	rawAct, _ := sim.MarshalPayload(sim.SetChildhoodActivityPayload{Activity: modern.ChildActOlympiad})
	if _, err := engChild.Apply(kernel.CommandEnvelope{Type: sim.CmdSetChildhoodActivity, Payload: rawAct}); err != nil {
		t.Fatalf("CmdSetChildhoodActivity: %v", err)
	}
	beforeEdu := engChild.State.Entities.Get(engChild.State.ActiveActorID).BaseStats["core:stat:education"]
	if _, err := engChild.Advance(1); err != nil {
		t.Fatalf("Advance child: %v", err)
	}
	afterEdu := engChild.State.Entities.Get(engChild.State.ActiveActorID).BaseStats["core:stat:education"]
	if afterEdu <= beforeEdu {
		t.Fatalf("expected olympiad childhood activity to raise education: before=%.2f after=%.2f", beforeEdu, afterEdu)
	}

	// 2. Active Retirement Pursuit (age 67) + board advisory stipend & conservation.
	engRet, err := sim.NewPlayableModernEngine(240102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 67, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 10_000_000, StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine senior: %v", err)
	}
	engRet.State.PendingInterrupts = nil
	engRet.State.Entities.Get(engRet.State.ActiveActorID).BaseStats["core:stat:reputation"] = 60
	rawRet, _ := sim.MarshalPayload(sim.SetRetirementPursuitPayload{Pursuit: modern.RetPursuitBoard})
	if _, err := engRet.Apply(kernel.CommandEnvelope{Type: sim.CmdSetRetirementPursuit, Payload: rawRet}); err != nil {
		t.Fatalf("CmdSetRetirementPursuit: %v", err)
	}
	if _, err := engRet.Advance(1); err != nil {
		t.Fatalf("Advance senior: %v", err)
	}
	if err := engRet.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation senior: %v", err)
	}

	// 3. Proxy Fight & Take-Private LBO + Declarative YAML Storylet Verbs + Bidirectional NPC Interrupts.
	eng, err := sim.NewPlayableModernEngine(240103, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 5_000_000_000, StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult: %v", err)
	}
	eng.State.PendingInterrupts = nil
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Create a synthetic public firm owned by actor with board pressure 70.
	mktEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true, CreatedAt: ws.Clock.Tick})
	_ = kernel.SetComponent(mktEnt, eng.Components, modern.CompMarket, modern.MarketComponent{
		Ticker: "TST", Price: 10_000, TotalSharesMillis: 10_000_000, Currency: kernel.ReserveCurrency,
	})
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	bizEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindBusiness, Alive: true, CreatedAt: ws.Clock.Tick,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Apex Corp"), "ru": kernel.StrParam("Апекс")}),
	})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		SectorID: "tech", CityID: pc.ResidenceCityID, Currency: kernel.ReserveCurrency,
		PlayerOwned: true, PublicMarketID: mktEnt.ID,
		FundingStage: modern.FundingStagePublic, ExecutiveRole: modern.ExecRoleOusted,
		BoardPressure: 70, LastValuation: 100_000_000, MonthlyRevenue: 10_000_000,
		CapTable: []modern.EquityHolder{
			{HolderID: actor.ID, Role: modern.EquityRoleFounder, EquityBps: 6000, Active: true, BoardSeat: true},
			{HolderID: 0, Role: modern.EquityRolePublicFloat, EquityBps: 4000, Active: true},
		},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	rawPF, _ := sim.MarshalPayload(sim.LaunchProxyFightPayload{BusinessID: bizEnt.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdLaunchProxyFight, Payload: rawPF}); err != nil {
		t.Fatalf("CmdLaunchProxyFight: %v", err)
	}
	rawLBO, _ := sim.MarshalPayload(sim.TakePrivateLBOPayload{BusinessID: bizEnt.ID, LeveragePct: 40})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakePrivateLBO, Payload: rawLBO}); err != nil {
		t.Fatalf("CmdTakePrivateLBO: %v", err)
	}
	fcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	if fcAfter.PublicMarketID != 0 || fcAfter.FundingStage != modern.FundingStageBootstrapped || fcAfter.DebtPrincipal <= 0 {
		t.Fatalf("expected delisted private firm with LBO debt, got %+v", fcAfter)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation after LBO: %v", err)
	}

	// 4. Declarative YAML storylet verbs: AddTags + ChainStoryletID + ChainDelayTicks.
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "test_fo_chain", StoryletID: "v24_fo_sovereign_coinvest", Tick: ws.Clock.Tick,
		Title: kernel.NewTextRef("modern.story.v24_fo_sovereign_coinvest.title", nil),
		Body:  kernel.NewTextRef("modern.story.v24_fo_sovereign_coinvest.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "commit_tranche", Label: kernel.NewTextRef("modern.story.v24_fo_sovereign_coinvest.c1", nil)},
			{ID: "decline_syndicate", Label: kernel.NewTextRef("modern.story.v24_fo_sovereign_coinvest.c2", nil)},
		},
	})
	rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "test_fo_chain", ChoiceID: "commit_tranche"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes}); err != nil {
		t.Fatalf("CmdResolveInterrupt v24_fo_sovereign_coinvest: %v", err)
	}
	pcAfterChain, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcAfterChain.PendingStoryletChains) == 0 || pcAfterChain.PendingStoryletChains[0].StoryletID != "v24_fo_sovereign_dividend" {
		t.Fatalf("expected scheduled chain v24_fo_sovereign_dividend, got %+v", pcAfterChain.PendingStoryletChains)
	}

	// 5. Bidirectional NPC interrupts resolve cleanly with ledger conservation.
	for _, tc := range []struct {
		sid, cid string
	}{
		{modern.StoryletNPCKinBailout, "offer_partial"},
		{modern.StoryletNPCVentureInvite, "advise_only"},
		{modern.StoryletNPCReconciliation, "meet_coffee"},
	} {
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: "intr_" + tc.sid, StoryletID: tc.sid, Tick: ws.Clock.Tick,
			Amount: 100_000, Resource: kernel.ReserveCurrency,
			Title: kernel.NewTextRef("modern.story.npc_reconciliation.title", map[string]kernel.ParamValue{"Contact": kernel.EntityParam(actor.ID)}),
			Body:  kernel.NewTextRef("modern.story.npc_reconciliation.body", map[string]kernel.ParamValue{"Contact": kernel.EntityParam(actor.ID)}),
			Choices: []kernel.InterruptChoice{
				{ID: tc.cid, Label: kernel.NewTextRef("modern.story.npc_reconciliation.choice_coffee", nil)},
			},
		})
		rawNPC, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_" + tc.sid, ChoiceID: tc.cid})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawNPC}); err != nil {
			t.Fatalf("resolve %s/%s: %v", tc.sid, tc.cid, err)
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation after NPC interrupts: %v", err)
	}

	// 6. LookupCommandTitle EN/RU parity for v2.4.0 commands.
	for _, cmd := range []string{sim.CmdLaunchProxyFight, sim.CmdTakePrivateLBO, sim.CmdSetChildhoodActivity, sim.CmdSetRetirementPursuit} {
		en := sim.LookupCommandTitle("en", cmd)
		ru := sim.LookupCommandTitle("ru", cmd)
		if en == "" || ru == "" || en == ru {
			t.Fatalf("LookupCommandTitle(%s) invalid: en=%q ru=%q", cmd, en, ru)
		}
	}
}

func TestV240CuratedScenariosLaunchAndEvaluate(t *testing.T) {
	t.Parallel()

	for _, sid := range []string{
		"singapore_family_office",
		"tokyo_polyglot_scholar",
		"lagos_fintech_builder",
		"medellin_underworld_kingpin",
		"zurich_property_baron",
		"global_nomad_bucket_master",
	} {
		eng, err := sim.NewPlayableModernEngine(240200, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:       modern.LaunchModeScenario,
			ScenarioID: sid,
		})
		if err != nil {
			t.Fatalf("launch scenario %s: %v", sid, err)
		}
		sc := eng.QueryActiveScenario("en")
		if !sc.Active || sc.ScenarioID != sid {
			t.Fatalf("scenario %s not active: %+v", sid, sc)
		}
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("advance scenario %s: %v", sid, err)
		}
	}
}
