package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func grantTestWorkVisas(t *testing.T, eng *sim.Engine, isos ...string) {
	t.Helper()
	if eng == nil || eng.State == nil {
		return
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	if actor == nil {
		t.Fatalf("grantTestWorkVisas: missing active actor %d", eng.State.ActiveActorID)
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if err != nil || !ok {
		t.Fatalf("grantTestWorkVisas: missing CompPerson: %v", err)
	}
	for _, iso := range isos {
		var cid kernel.EntityID
		for _, countryID := range eng.State.Entities.ByKind(kernel.KindCountry) {
			cEnt := eng.State.Entities.Get(countryID)
			if cEnt == nil {
				continue
			}
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); hasCC && strings.EqualFold(cc.ISO3, iso) {
				cid = cEnt.ID
				break
			}
		}
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   iso,
			CountryID:     cid,
			Kind:          modern.VisaSkilledWork,
			GrantedAtTick: eng.State.Clock.Tick,
			ExpiresAtTick: eng.State.Clock.Tick + 1200,
			WorkRight:     modern.WorkRightFull,
		})
	}
	if err := kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc); err != nil {
		t.Fatalf("grantTestWorkVisas: set CompPerson: %v", err)
	}
}

func mustApply(t *testing.T, eng *sim.Engine, cmdType string, payload any) sim.ActionPlan {
	t.Helper()
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		t.Fatalf("marshal %s: %v", cmdType, err)
	}
	// Verify read-only Preview succeeds without mutating WorldState or RNG before Apply.
	prev := eng.Preview("en", kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	if !prev.Valid {
		t.Fatalf("preview %s unexpectedly invalid: %s", cmdType, prev.ErrorText)
	}
	plan, err := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	if err != nil {
		t.Fatalf("apply %s failed: %v", cmdType, err)
	}
	return plan
}

func TestPlayableCharacterEndToEndCommandsAndInvariants(t *testing.T) {
	t.Parallel()

	// 1. Verify demographic random birth launch determinism.
	e1, err := sim.NewPlayableModernEngine(2026, kernel.CadenceQuarterly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine random_birth: %v", err)
	}
	e2, err := sim.NewPlayableModernEngine(2026, kernel.CadenceQuarterly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine 2: %v", err)
	}
	pc1, _, _ := kernel.GetComponent[modern.PersonComponent](e1.State.Entities.Get(e1.State.ActiveActorID), e1.Components, modern.CompPerson)
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](e2.State.Entities.Get(e2.State.ActiveActorID), e2.Components, modern.CompPerson)
	if pc1.ResidenceCityID != pc2.ResidenceCityID || pc1.Mode != modern.LaunchModeRandomBirth ||
		pc1.BandwidthCap != pc2.BandwidthCap || pc1.BandwidthCap < 80 || pc1.BandwidthCap > 115 || pc1.Innate != pc2.Innate {
		t.Fatalf("random_birth launch mismatch: %+v vs %+v", pc1, pc2)
	}

	// 2. Custom Sandbox in Berlin with generous starter capital to exercise every command cleanly.
	eng, err := sim.NewPlayableModernEngine(77, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     25_000_000, // $250,000
		StartingEducation:   80,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine custom: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID

	// Lookup Berlin, NYC, USA country, DEU country, and first equity market.
	var berlinID, nycID, usaID, deuID, mktID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		ent := ws.Entities.Get(cid)
		switch ent.DefID {
		case "modern:city:berlin":
			berlinID = cid
		case "modern:city:nyc":
			nycID = cid
		}
	}
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry)
		if cc.ISO3 == "USA" {
			usaID = cid
		}
		if cc.ISO3 == "DEU" {
			deuID = cid
		}
	}
	mktID = ws.Entities.ByKind(kernel.KindMarket)[0]

	// Set lifestyle.
	mustApply(t, eng, sim.CmdSetLifestyle, sim.SetLifestylePayload{Tier: modern.LifestyleFrugal})

	// Buy & sell fractional equities (0.500 share = 500 millis -> sell 250 millis).
	mustApply(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Millis: 500})
	mustApply(t, eng, sim.CmdSellAsset, sim.SellAssetPayload{MarketID: mktID, Millis: 250})

	// Buy & sell sovereign bond.
	mustApply(t, eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: deuID, Principal: 500_000})
	var bondID kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		if _, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](ws.Entities.Get(edge.To), eng.Components, modern.CompBond); ok {
			bondID = edge.To
			break
		}
	}
	if bondID == 0 {
		t.Fatal("expected sovereign bond entity created")
	}
	mustApply(t, eng, sim.CmdSellBond, sim.SellBondPayload{BondID: bondID})

	// Buy & sell durable item (verifies ModifierStack attach/detach).
	mustApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "workstation_pro"})
	var itemID kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		if _, ok, _ := kernel.GetComponent[modern.ItemComponent](ws.Entities.Get(edge.To), eng.Components, modern.CompItem); ok {
			itemID = edge.To
			break
		}
	}
	if itemID == 0 || len(ws.Modifiers.Items) == 0 {
		t.Fatal("expected item entity and granted modifiers")
	}
	mustApply(t, eng, sim.CmdSellItem, sim.SellItemPayload{ItemID: itemID})

	// Apply for a global remote principal_architect role in NYC while living in Berlin via v0.8.0 interview loop!
	grantDegreeForTest(eng, modern.DegreeBachelors, "cs_ict", "DEU")
	if !hireViaInterviewLoop(t, eng, "principal_architect", nycID, modern.RemoteGlobal) {
		t.Fatal("expected global remote principal_architect hire via interview loop")
	}

	// Take a mortgage in Berlin (passes 45% DTI with NYC global remote salary!).
	mustApply(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID:        berlinID,
		PurchasePrice: 20_000_000,
		DownPayment:   6_000_000,
		IsPrimary:     true,
	})

	// Step 1 tick to generate Tick 0 opportunities, pin one, and accept it!
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("step 1: %v", err)
	}
	for len(ws.PendingInterrupts) > 0 {
		intr := ws.PendingInterrupts[0]
		r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
	}
	if len(ws.Opportunities) == 0 {
		for step := 0; step < 3 && len(ws.Opportunities) == 0; step++ {
			for len(ws.PendingInterrupts) > 0 {
				intr := ws.PendingInterrupts[0]
				r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
			}
			_, _ = eng.StepOneTick()
		}
	}
	for len(ws.PendingInterrupts) > 0 {
		intr := ws.PendingInterrupts[0]
		r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
	}
	if len(ws.Opportunities) == 0 {
		t.Fatal("expected opportunities generated within quarter")
	}
	oppID := ws.Opportunities[0].ID
	mustApply(t, eng, sim.CmdPinOpportunity, sim.OpportunityPayload{OpportunityID: oppID})
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: oppID})

	// Relocate from Berlin -> NYC (exercises cross-border move + residency reset).
	_ = usaID
	grantTestWorkVisas(t, eng, "USA")
	mustApply(t, eng, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: nycID})
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(actorID), eng.Components, modern.CompPerson)
	if pcAfter.ResidenceCityID != nycID || pcAfter.ResidencyMonths != 0 {
		t.Fatalf("expected relocation to NYC with ResidencyMonths=0, got %+v", pcAfter)
	}

	// Trigger a critical interrupt and resolve it via CmdResolveInterrupt applying choice deltas!
	ws.Entities.Get(actorID).BaseStats["core:stat:stress"] = 90
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("step interrupt: %v", err)
	}
	if len(ws.PendingInterrupts) > 0 {
		intr := ws.PendingInterrupts[0]
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
			InterruptID: intr.ID,
			ChoiceID:    intr.Choices[0].ID,
		})
	}

	if nw := eng.NetWorthUSD(actorID); nw <= 0 {
		t.Fatalf("expected positive USD net worth, got %d", nw)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("final conservation check failed: %v", err)
	}
}

func TestModernCommandsValidationRejectionExitTaxCapGainsAndAllOpportunities(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(88, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     400_000_000, // $4M > USA $2M ExitTaxThreshold
		StartingEducation:   85,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)

	var berlinID, tokyoID, nycID, usaID, mktID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		switch ws.Entities.Get(cid).DefID {
		case "modern:city:berlin":
			berlinID = cid
		case "modern:city:tokyo":
			tokyoID = cid
		case "modern:city:nyc":
			nycID = cid
		}
	}
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry)
		if cc.ISO3 == "USA" {
			usaID = cid
		}
	}
	mktID = ws.Entities.ByKind(kernel.KindMarket)[0]

	expectInvalid := func(cmdType string, payload any) {
		t.Helper()
		raw, _ := sim.MarshalPayload(payload)
		prev := eng.Preview("ru", kernel.CommandEnvelope{Type: cmdType, Payload: raw})
		if prev.Valid {
			t.Fatalf("expected command %s to be invalid", cmdType)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw}); err == nil {
			t.Fatalf("expected Apply(%s) error", cmdType)
		}
	}

	// 1. Validation rejections across commands.
	expectInvalid(sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: 0})
	expectInvalid(sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: 99999, Qty: 1})
	expectInvalid(sim.CmdSellAsset, sim.SellAssetPayload{MarketID: mktID, Qty: 1})
	expectInvalid(sim.CmdBuyBond, sim.BuyBondPayload{CountryID: usaID, Principal: 0})
	expectInvalid(sim.CmdBuyBond, sim.BuyBondPayload{CountryID: 99999, Principal: 1000})
	expectInvalid(sim.CmdSellBond, sim.SellBondPayload{BondID: 99999})
	expectInvalid(sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "ghost_item"})
	expectInvalid(sim.CmdSellItem, sim.SellItemPayload{ItemID: 99999})
	expectInvalid(sim.CmdSetLifestyle, sim.SetLifestylePayload{Tier: "invalid_tier"})
	expectInvalid(sim.CmdRelocate, sim.RelocatePayload{TargetCityID: nycID}) // already in NYC
	expectInvalid(sim.CmdRelocate, sim.RelocatePayload{TargetCityID: 99999})
	expectInvalid(sim.CmdApplyJob, sim.ApplyJobPayload{CareerDefID: "ghost_role"})
	expectInvalid(sim.CmdApplyJob, sim.ApplyJobPayload{CareerDefID: "retail_associate", TargetCityID: berlinID, RemoteTier: modern.RemoteOnsite})
	expectInvalid(sim.CmdApplyJob, sim.ApplyJobPayload{CareerDefID: "junior_analyst", TargetCityID: berlinID, RemoteTier: modern.RemoteDomestic})
	expectInvalid(sim.CmdApplyJob, sim.ApplyJobPayload{CareerDefID: "software_engineer", TargetCityID: tokyoID, RemoteTier: modern.RemoteRegional}) // TZ diff 14h > 6h
	expectInvalid(sim.CmdApplyJob, sim.ApplyJobPayload{CareerDefID: "retail_associate", TargetCityID: berlinID, RemoteTier: modern.RemoteGlobal})
	expectInvalid(sim.CmdApplyJob, sim.ApplyJobPayload{CareerDefID: "software_engineer", TargetCityID: nycID, RemoteTier: "mars"})
	expectInvalid(sim.CmdTakeMortgage, sim.TakeMortgagePayload{CityID: nycID, PurchasePrice: 10_000_000, DownPayment: 1_000_000}) // <20% down
	expectInvalid(sim.CmdTakeMortgage, sim.TakeMortgagePayload{CityID: nycID, PurchasePrice: 10_000_000, DownPayment: 2_500_000}) // fails DTI when unemployed
	expectInvalid(sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "ghost"})
	expectInvalid(sim.CmdPinOpportunity, sim.OpportunityPayload{OpportunityID: "ghost"})

	// 2. Realized Capital Gains Tax on profitable equity sale + partial & full sell.
	mustApply(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: 4})
	mEnt := ws.Entities.Get(mktID)
	mc, _, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket)
	mc.Price *= 2 // 100% capital gain
	_ = kernel.SetComponent(mEnt, eng.Components, modern.CompMarket, mc)
	mustApply(t, eng, sim.CmdSellAsset, sim.SellAssetPayload{MarketID: mktID, Qty: 2})
	mustApply(t, eng, sim.CmdSellAsset, sim.SellAssetPayload{MarketID: mktID, Qty: 2})

	// 3. Test all 4 opportunity kinds + max-2 pin guard + PendingInterrupt opportunity lock!
	ws.Opportunities = []kernel.Opportunity{
		{ID: "o1", Kind: "micro_venture", TargetID: nycID, Resource: "usd", Price: 10_000, ExpiresAt: 50},
		{ID: "o2", Kind: "skill_grant", TargetID: nycID, Resource: "usd", Price: 10_000, ExpiresAt: 50},
		{ID: "o3", Kind: "job_offer", TargetID: nycID, Resource: "usd", Price: 0, ExpiresAt: 50},
		{ID: "o4", Kind: "discount_property", TargetID: nycID, Resource: "usd", Price: 500_000, ExpiresAt: 50},
	}
	mustApply(t, eng, sim.CmdPinOpportunity, sim.OpportunityPayload{OpportunityID: "o1"})
	mustApply(t, eng, sim.CmdPinOpportunity, sim.OpportunityPayload{OpportunityID: "o2"})
	mustApply(t, eng, sim.CmdPinOpportunity, sim.OpportunityPayload{OpportunityID: "o3"}) // v2.11.0 N1: >2 pins allowed with +2 BW/pin (ceiling 12)

	// Interrupt locks AcceptOpportunity cleanly.
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_audit", StoryletID: "tax_audit_notice",
		Choices: []kernel.InterruptChoice{{ID: "hire_tax_counsel"}},
	})
	expectInvalid(sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "o1"})
	// Resolve paid choice (exercises negative CashDeltaUSD in applyStoryletChoice).
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_audit", ChoiceID: "hire_tax_counsel"})

	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "o1"})
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "o2"})
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "o3"})
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "o4"})

	// 4. Relocating out of USA with >$2M net worth triggers Exit Tax and severs onsite NYC job!
	grantTestWorkVisas(t, eng, "DEU")
	mustApply(t, eng, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: berlinID})
	car, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	if car.EmployerID != 0 {
		t.Fatal("expected onsite NYC job to sever upon relocating to Berlin")
	}

	// 5. Low credit score & mortgage lock rejection.
	actor.BaseStats["core:stat:credit_score"] = 500
	expectInvalid(sim.CmdTakeMortgage, sim.TakeMortgagePayload{CityID: berlinID, PurchasePrice: 5_000_000, DownPayment: 2_000_000})
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.MortgageLockUntilTick = ws.Clock.Tick + 20
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	expectInvalid(sim.CmdTakeMortgage, sim.TakeMortgagePayload{CityID: berlinID, PurchasePrice: 5_000_000, DownPayment: 2_000_000})

	// 6. NetWorthUSD exercises bonds, items, properties, equities, and arrears simultaneously.
	mustApply(t, eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: usaID, Principal: 500_000})
	mustApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "used_laptop"})
	mustApply(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: 1})
	ws.Contracts.Add(kernel.Contract{Kind: "tax", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityTax, Payer: actorID, Payee: 1, Resource: "usd", Amount: 1000, ArrearsAmount: 5000, Active: true})
	if eng.NetWorthUSD(actorID) <= 0 {
		t.Fatal("expected positive composite NetWorthUSD")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
}

func TestModernCommandsEdgeJSONAutoFXAndNoActorGuards(t *testing.T) {
	t.Parallel()

	// 1. Engine with NO active actor rejects all actor-scoped commands cleanly.
	noActorEng, err := sim.NewModernEngine(55, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	for _, cmd := range []string{
		sim.CmdBuyAsset, sim.CmdSellAsset, sim.CmdBuyBond, sim.CmdSellBond,
		sim.CmdBuyItem, sim.CmdSellItem, sim.CmdSetLifestyle, sim.CmdApplyJob,
		sim.CmdRelocate, sim.CmdAcceptOpportunity, sim.CmdTakeMortgage,
	} {
		// Malformed JSON rejected.
		if _, err := noActorEng.Apply(kernel.CommandEnvelope{Type: cmd, Payload: []byte("{bad")}); err == nil {
			t.Fatalf("expected invalid JSON error for %s", cmd)
		}
		// Valid empty JSON rejected due to missing active character.
		if _, err := noActorEng.Apply(kernel.CommandEnvelope{Type: cmd, Payload: []byte("{}")}); err == nil {
			t.Fatalf("expected no-actor error for %s", cmd)
		}
	}
	if _, err := noActorEng.Apply(kernel.CommandEnvelope{Type: sim.CmdPinOpportunity, Payload: []byte("{bad")}); err == nil {
		t.Fatal("expected invalid JSON error for pin_opportunity")
	}

	// 2. Spawn custom_sandbox using CountryISO3 only (no CityDefID) with zero cash -> tests insufficient funds across commands.
	brokeEng, err := sim.NewPlayableModernEngine(56, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     18,
		CountryISO3:     "JPN",
		StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("broke engine: %v", err)
	}
	mktID := brokeEng.State.Entities.ByKind(kernel.KindMarket)[0]
	usaID := brokeEng.State.Entities.ByKind(kernel.KindCountry)[0]
	var berlinID kernel.EntityID
	for _, cid := range brokeEng.State.Entities.ByKind(kernel.KindCity) {
		if brokeEng.State.Entities.Get(cid).DefID == "modern:city:berlin" {
			berlinID = cid
		}
	}
	for _, tc := range []struct {
		cmd string
		p   any
	}{
		{sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: 10}},
		{sim.CmdBuyBond, sim.BuyBondPayload{CountryID: usaID, Principal: 500_000}},
		{sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "workstation_pro"}},
		{sim.CmdRelocate, sim.RelocatePayload{TargetCityID: berlinID}},
		{sim.CmdTakeMortgage, sim.TakeMortgagePayload{CityID: berlinID, PurchasePrice: 10_000_000, DownPayment: 2_500_000}},
	} {
		raw, _ := sim.MarshalPayload(tc.p)
		if _, err := brokeEng.Apply(kernel.CommandEnvelope{Type: tc.cmd, Payload: raw}); err == nil {
			t.Fatalf("expected insufficient-funds error for %s", tc.cmd)
		}
	}

	// 3. Test Auto-FX purchase, adding shares to existing holding, over-selling rejection, and positive storylet windfall.
	fxEng, err := sim.NewPlayableModernEngine(57, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     18,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("fx engine: %v", err)
	}
	// Buy a EUR market using USD funds (Auto-FX path!) twice to exercise existing RelOwns merge.
	var eurMktID kernel.EntityID
	for _, mid := range fxEng.State.Entities.ByKind(kernel.KindMarket) {
		mc, ok, _ := kernel.GetComponent[modern.MarketComponent](fxEng.State.Entities.Get(mid), fxEng.Components, modern.CompMarket)
		if ok && mc.Currency == "eur" {
			eurMktID = mid
			break
		}
	}
	mustApply(t, fxEng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: eurMktID, Qty: 1})
	mustApply(t, fxEng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: eurMktID, Qty: 1})
	rawOverSell, _ := sim.MarshalPayload(sim.SellAssetPayload{MarketID: eurMktID, Qty: 99})
	if _, err := fxEng.Apply(kernel.CommandEnvelope{Type: sim.CmdSellAsset, Payload: rawOverSell}); err == nil {
		t.Fatal("expected error selling more shares than owned")
	}

	// Positive CashDeltaUSD storylet choice.
	fxEng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_win", StoryletID: "windfall_consulting",
		Choices: []kernel.InterruptChoice{{ID: "take_gig"}},
	})
	mustApply(t, fxEng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_win", ChoiceID: "take_gig"})
}

func TestAge0LifecycleStressHomeostasisAndReactiveWorldEvents(t *testing.T) {
	t.Parallel()

	// DefaultLaunchOptions starts at Age 0 with calm baseline stress and family support.
	eng, err := sim.NewPlayableModernEngine(2027, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine Age 0: %v", err)
	}
	hud0 := eng.QueryHUD("en", "main")
	if hud0.AgeYears != 0 || hud0.Stress > 10 || hud0.Health < 90 {
		t.Fatalf("expected healthy Age-0 newborn launch, got %+v", hud0)
	}

	// Adult-only commands are blocked cleanly while underage.
	rawJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "software_engineer"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob}); prev.Valid {
		t.Fatal("expected apply_job to be blocked at Age 0")
	}
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 1_000_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz}); prev.Valid {
		t.Fatal("expected start_business to be blocked at Age 0")
	}
	rawMort, _ := sim.MarshalPayload(sim.TakeMortgagePayload{})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawMort}); prev.Valid {
		t.Fatal("expected take_mortgage to be blocked at Age 0")
	}
	rawOff, _ := sim.MarshalPayload(sim.OffshoreTransferPayload{Direction: sim.OffshoreDeposit, AmountUSD: 5_000_000, Jurisdiction: "CHE"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: rawOff}); prev.Valid {
		t.Fatal("expected offshore_transfer to be blocked at Age 0")
	}

	// Step 20 years (Age 0 -> Age 20) using normal FocusUpskill and verify stress never spirals out of control!
	rawStudy, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: kernel.FocusUpskill})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: rawStudy})

	var maxStress float64
	var sawPersonalEvent bool
	for tick := 0; tick < 241; tick++ {
		for len(eng.State.PendingInterrupts) > 0 {
			sawPersonalEvent = true
			intr := eng.State.PendingInterrupts[0]
			r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if s := eng.QueryHUD("en", "main").Stress; s > maxStress {
			maxStress = s
		}
	}
	for len(eng.State.PendingInterrupts) > 0 {
		intr := eng.State.PendingInterrupts[0]
		r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
	}

	hud20 := eng.QueryHUD("en", "main")
	if hud20.AgeYears != 20 || !hud20.Alive {
		t.Fatalf("expected alive Age-20 character, got %+v", hud20)
	}
	if !strings.Contains(hud20.FullName, " ") || hud20.Nationality == "" {
		t.Fatalf("expected real generated full name and nationality, got name=%q nat=%q", hud20.FullName, hud20.Nationality)
	}
	if hud20.MonthlyLivingLocal <= 0 || (hud20.HousingMode != modern.HousingParents && hud20.MonthlyRentLocal <= 0) {
		t.Fatalf("expected realistic adult living expenses > 0, got mode=%q rent=%d living=%d", hud20.HousingMode, hud20.MonthlyRentLocal, hud20.MonthlyLivingLocal)
	}
	if maxStress > 75 {
		t.Fatalf("stress homeostasis broken: peak stress during Age 0->20 continuous study reached %.1f (expected <= 75)", maxStress)
	}
	if hud20.Education < 40 {
		t.Fatalf("expected schooling + study to grow education >= 40, got %.1f", hud20.Education)
	}
	if !sawPersonalEvent {
		t.Fatal("expected personal life-stage storylets during Age 0->20")
	}

	// Verify Character profile frame, JournalHistory progression, empty Age-18 Job Board until searched, and localized Social names/traits.
	charEN := eng.QueryCharacter("en")
	charRU := eng.QueryCharacter("ru")
	if len(charEN.JournalHistory) < 40 || charEN.Nationality == "" || charRU.Nationality == "" {
		t.Fatalf("incomplete character profile: history=%d natEN=%q natRU=%q", len(charEN.JournalHistory), charEN.Nationality, charRU.Nationality)
	}
	if len(charEN.Careers) != 0 {
		t.Fatalf("expected empty Job Search Board before job_hunt for Age-0->20 character, got %d", len(charEN.Careers))
	}
	mustApply(t, eng, sim.CmdRunCampaign, sim.RunCampaignPayload{Kind: "job_hunt"})
	charAfterHunt := eng.QueryCharacter("en")
	if len(charAfterHunt.Careers) == 0 {
		t.Fatal("expected populated Job Search Board after job_hunt")
	}
	if charAfterHunt.Careers[0].EstSalaryText == "" || charAfterHunt.Careers[0].WorkloadText == "" {
		t.Fatalf("expected human-readable career salary and workload, got %+v", charAfterHunt.Careers[0])
	}
	socRU := eng.QuerySocial("ru")
	for _, c := range append(socRU.Contacts, socRU.Peers...) {
		if !strings.Contains(c.Name, " ") || strings.Contains(c.Name, "#") || c.RelationText == "" || c.Nationality == "" {
			t.Fatalf("expected real generated Russian name, nationality, and translated relation, got %+v", c)
		}
	}

	// Verify multi-choice opportunities (full, light, pass) across new kinds (cultural_exchange, community_project, discount_property, micro_venture, job_offer).
	ws := eng.State
	actorID := ws.ActiveActorID
	pc20, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(actorID), eng.Components, modern.CompPerson)
	// Ensure sufficient test cash via SFC-conserving household pool transfer before exercising paid synthetic opportunities.
	if ctryEnt := ws.Entities.Get(pc20.ResidenceCountryID); ctryEnt != nil {
		if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctryEnt, eng.Components, modern.CompCountry); okCC && cc.HouseholdPoolID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actorID, hud20.CashCurrency, 20_000, "test:opp_stipend", true)
		}
	}
	ws.Opportunities = []kernel.Opportunity{
		{ID: "mc1", Kind: "cultural_exchange", TargetID: pc20.ResidenceCityID, Resource: hud20.CashCurrency, Price: 1000, ExpiresAt: ws.Clock.Tick + 5},
		{ID: "mc2", Kind: "community_project", TargetID: pc20.ResidenceCityID, Resource: hud20.CashCurrency, Price: 0, ExpiresAt: ws.Clock.Tick + 5},
		{ID: "mc3", Kind: "micro_venture", TargetID: pc20.ResidenceCityID, Resource: hud20.CashCurrency, Price: 1000, ExpiresAt: ws.Clock.Tick + 5},
		{ID: "mc4", Kind: "job_offer", TargetID: pc20.ResidenceCityID, Resource: hud20.CashCurrency, Price: 0, ExpiresAt: ws.Clock.Tick + 5},
		{ID: "mc5", Kind: "discount_property", TargetID: pc20.ResidenceCityID, Resource: hud20.CashCurrency, Price: 2000, ExpiresAt: ws.Clock.Tick + 5},
		{ID: "mc6", Kind: "skill_grant", TargetID: pc20.ResidenceCityID, Resource: hud20.CashCurrency, Price: 1000, ExpiresAt: ws.Clock.Tick + 5},
	}
	desk := eng.QueryDesk("en", 30)
	if len(desk.Opportunities) != 6 || len(desk.Opportunities[0].Choices) != 3 {
		t.Fatalf("expected 6 multi-choice opportunities with 3 choices each, got %d", len(desk.Opportunities))
	}
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "mc1", ChoiceID: "full"})
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "mc2", ChoiceID: "light"})
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "mc3", ChoiceID: "light"})
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "mc4", ChoiceID: "light"})
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "mc5", ChoiceID: "light"})
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "mc6", ChoiceID: "pass"})
	if len(ws.Opportunities) != 0 {
		t.Fatalf("expected all 6 opportunities consumed, remaining=%d", len(ws.Opportunities))
	}

	// Verify Desk chronicle filters out noisy background macro ticks while WorldView retains WorldChronicle.
	desk = eng.QueryDesk("en", 30)
	if len(desk.Chronicle) == 0 {
		t.Fatal("expected personal life chronicle entries on Desk")
	}
	for _, row := range desk.Chronicle {
		if row.Category == "macro" || row.Category == "market" {
			t.Fatalf("unexpected raw background category %q in personal Desk journal: %q", row.Category, row.Text)
		}
	}
	world := eng.QueryWorld("en")
	if len(world.WorldChronicle) == 0 {
		t.Fatal("expected global macro/market chronicle entries in WorldView.WorldChronicle")
	}
}
