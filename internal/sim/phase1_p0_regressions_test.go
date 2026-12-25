package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestP03LifestyleDowngradeAllowedWhenBroke(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(224001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	// Drain all cash to $0 and put actor on Modest tier.
	if bal := ws.Ledger.Balance(actor.ID, "usd"); bal > 0 {
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry); ok && cc.ISO3 == "USA" {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, "usd", bal, "test:drain", false)
				break
			}
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LifestyleTier = modern.LifestyleComfortable
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	opts := eng.QueryLifestyleOptions("en")
	byTier := make(map[string]sim.LifestyleOptionRow, len(opts))
	for _, o := range opts {
		byTier[o.Tier] = o
	}
	if byTier[modern.LifestyleFrugal].Unaffordable {
		t.Fatalf("P0-3: Frugal tier MUST NOT be marked unaffordable at $0 cash: %+v", byTier[modern.LifestyleFrugal])
	}
	if byTier[modern.LifestyleModest].Unaffordable {
		t.Fatalf("P0-3: Cheaper tier Modest (from Comfortable) MUST NOT be marked unaffordable at $0 cash: %+v", byTier[modern.LifestyleModest])
	}
	if !byTier[modern.LifestyleLuxury].Unaffordable {
		t.Fatalf("expected more expensive tier Luxury to remain marked unaffordable at $0 cash: %+v", byTier[modern.LifestyleLuxury])
	}

	raw, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: modern.LifestyleFrugal})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetLifestyle, Payload: raw}); err != nil {
		t.Fatalf("P0-3: downgrading to Frugal at $0 cash failed: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfter.LifestyleTier != modern.LifestyleFrugal {
		t.Fatalf("expected LifestyleTier=frugal, got %q", pcAfter.LifestyleTier)
	}
}

func TestP04BusinessExitAndLiquidationResetsNotSeekingJob(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(224002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 50_000_000, // $500k
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	// Start 2 businesses -> NotSeekingJob becomes true.
	startPayload1, _ := sim.MarshalPayload(sim.StartBusinessPayload{CityID: pc0.ResidenceCityID, SectorID: "tech", SeedCapital: 5_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: startPayload1}); err != nil {
		t.Fatalf("StartBusiness 1: %v", err)
	}
	startPayload2, _ := sim.MarshalPayload(sim.StartBusinessPayload{CityID: pc0.ResidenceCityID, SectorID: "consumer", SeedCapital: 5_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: startPayload2}); err != nil {
		t.Fatalf("StartBusiness 2: %v", err)
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !pc.NotSeekingJob {
		t.Fatal("expected NotSeekingJob=true after launching businesses")
	}

	var bizIDs []kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if b := ws.Entities.Get(edge.To); b != nil && b.Alive && b.Kind == kernel.KindBusiness {
			bizIDs = append(bizIDs, b.ID)
		}
	}
	if len(bizIDs) != 2 {
		t.Fatalf("expected 2 owned businesses, got %d", len(bizIDs))
	}

	// Exit 1st business -> still owns 2nd, so NotSeekingJob remains true.
	exit1, _ := sim.MarshalPayload(sim.ExitBusinessPayload{BusinessID: bizIDs[0]})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdExitBusiness, Payload: exit1}); err != nil {
		t.Fatalf("ExitBusiness 1: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !pc.NotSeekingJob {
		t.Fatal("expected NotSeekingJob=true while 2nd business still owned")
	}

	// Exit 2nd (last) business -> NotSeekingJob MUST reset to false!
	exit2, _ := sim.MarshalPayload(sim.ExitBusinessPayload{BusinessID: bizIDs[1]})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdExitBusiness, Payload: exit2}); err != nil {
		t.Fatalf("ExitBusiness 2: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.NotSeekingJob {
		t.Fatal("P0-4: expected NotSeekingJob=false after exiting last owned business")
	}

	// Case 2: Business bankruptcy liquidation resets NotSeekingJob when last business fails.
	startPayload3, _ := sim.MarshalPayload(sim.StartBusinessPayload{CityID: pc0.ResidenceCityID, SectorID: "consumer", SeedCapital: 3_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: startPayload3}); err != nil {
		t.Fatalf("StartBusiness 3: %v", err)
	}
	var biz3 kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if b := ws.Entities.Get(edge.To); b != nil && b.Alive && b.Kind == kernel.KindBusiness {
			biz3 = b.ID
			break
		}
	}
	bEnt := ws.Entities.Get(biz3)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm)
	// Force imminent insolvency liquidation on next tick: deep negative EBITDA + zero firm cash.
	fc.DistressStreak = 5
	fc.Headcount = 40
	fc.HasGM = true
	fc.Productivity = 0.50
	fc.PricingLever = -0.35
	fc.MarketingLever = 0.45
	_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fc)
	if bal := ws.Ledger.Balance(biz3, fc.Currency); bal > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, biz3, eng.CapPoolID, fc.Currency, bal, "test:drain_firm", false)
	}
	ws.PendingInterrupts = nil
	for range 6 {
		ws.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick: %v", err)
		}
		if !ws.Entities.Get(biz3).Alive {
			break
		}
	}
	if ws.Entities.Get(biz3).Alive {
		t.Fatal("expected Doomed Co to liquidate during distress ticks")
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.NotSeekingJob {
		t.Fatal("P0-4: expected NotSeekingJob=false after last business liquidated")
	}
}

func TestUP32CitizenNeverShownPRProgressOrNaturalization(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(224003, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "RUS",
		CityDefID:   "world:city:rus_yekaterinburg",
		StartingAge: 24,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(RUS): %v", err)
	}

	mobHome := eng.QueryMobilityOverview("ru", "RUS")
	if !mobHome.IsCitizen {
		t.Fatalf("UP-32: expected IsCitizen=true for RUS citizen inspecting RUS")
	}
	if mobHome.PRReqMonths != 0 || mobHome.NatReqMonths != 0 {
		t.Fatalf("UP-32: expected PRReqMonths=0 and NatReqMonths=0 for citizen, got PR=%d Nat=%d", mobHome.PRReqMonths, mobHome.NatReqMonths)
	}
	for _, p := range mobHome.Pathways {
		if p.Kind == modern.VisaPermanentRes || p.CommandType == sim.CmdApplyNaturalization {
			t.Fatalf("UP-32: citizen must never see PR or naturalization pathway for own country: %+v", p)
		}
	}
	wireHome, err := eng.WireQueryGenericView("ru", "query.mobility", []byte(`{"target_iso3":"RUS"}`))
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.mobility): %v", err)
	}
	if isCit, _ := wireHome.Meta["is_citizen"].(bool); !isCit {
		t.Fatalf("UP-32: expected query.mobility meta.is_citizen=true, got %+v", wireHome.Meta["is_citizen"])
	}

	// Foreign target country (DEU) still exposes full pathways and PR/Nat requirements.
	mobForeign := eng.QueryMobilityOverview("ru", "DEU")
	if mobForeign.IsCitizen {
		t.Fatal("expected IsCitizen=false for RUS citizen inspecting DEU")
	}
	if mobForeign.PRReqMonths <= 0 || len(mobForeign.Pathways) != 8 {
		t.Fatalf("expected full pathways for foreign target DEU, got PR=%d len=%d", mobForeign.PRReqMonths, len(mobForeign.Pathways))
	}
}

func TestUP42ElderCareExcludesHealthy43yoParentsAndScalesQualityPct(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(224004, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     20,
		StartingCashUSD: 10_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Clear any default parents and add a healthy 43-year-old parent.
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
		if pEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); pEnt != nil {
			pEnt.Alive = false
		}
	}
	youngParent := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:parent", Alive: true, CreatedAt: ws.Clock.Tick,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Elena Miller"), "ru": kernel.StrParam("Елена Миллер")}),
	})
	_ = kernel.SetComponent(youngParent, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Elena Miller", FullNameRU: "Елена Миллер", AgeYears: 43,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: youngParent.ID, Kind: kernel.RelParent, Strength: 80})

	// 1. Healthy 43yo parent must NOT appear in QueryElderCareOverview or accept CmdSetParentCare.
	ovYoung := eng.QueryElderCareOverview("en")
	if len(ovYoung.Parents) != 0 {
		t.Fatalf("UP-42: expected 0 eligible parents for healthy 43yo parent, got %+v", ovYoung.Parents)
	}
	rawCareYoung, _ := sim.MarshalPayload(sim.SetParentCarePayload{ParentID: youngParent.ID, Mode: modern.ParentCareInHomeAide})
	prevYoung := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSetParentCare, Payload: rawCareYoung})
	if prevYoung.Valid {
		t.Fatal("UP-42: CmdSetParentCare must block healthy 43yo parent")
	}
	if prevYoung.ErrorText == "" || strings.Contains(prevYoung.ErrorText, "parent_not_elder_eligible") || strings.Contains(prevYoung.ErrorText, "[missing:") {
		t.Fatalf("UP-42: expected localized Russian error for 43yo parent, got %q", prevYoung.ErrorText)
	}
	// Social contact hints must NOT offer parent_care for 43yo parent.
	soc := eng.QuerySocial("en")
	for _, row := range soc.Contacts {
		if row.PersonID == youngParent.ID {
			for _, h := range row.AvailableActions {
				if h.Kind == "parent_care" {
					t.Fatalf("UP-42: unexpected parent_care hint on 43yo healthy parent: %+v", h)
				}
			}
		}
	}

	// 2. Add a 70-year-old parent -> eligible, and query.elder_care wire returns quality in 0..100 (NOT 0 or 1!).
	oldParent := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:parent", Alive: true, CreatedAt: ws.Clock.Tick,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("George Miller"), "ru": kernel.StrParam("Джордж Миллер")}),
	})
	_ = kernel.SetComponent(oldParent, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "George Miller", FullNameRU: "Джордж Миллер", AgeYears: 70,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: oldParent.ID, Kind: kernel.RelParent, Strength: 85})

	rawCareOld, _ := sim.MarshalPayload(sim.SetParentCarePayload{ParentID: oldParent.ID, Mode: modern.ParentCareInHomeAide})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetParentCare, Payload: rawCareOld}); err != nil {
		t.Fatalf("CmdSetParentCare(70yo): %v", err)
	}
	wireEC, err := eng.WireQueryGenericView("en", "query.elder_care", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.elder_care): %v", err)
	}
	if len(wireEC.Items) != 1 {
		t.Fatalf("UP-42: expected exactly 1 elder-care eligible parent (70yo only), got %d", len(wireEC.Items))
	}
	cq, _ := wireEC.Items[0]["care_quality"].(float64)
	if cq < 50 || cq > 100 {
		t.Fatalf("UP-42: expected care_quality scaled to 0..100 (in_home_aide=85), got %v", wireEC.Items[0]["care_quality"])
	}
	scq, _ := wireEC.Meta["self_care_quality"].(float64)
	if scq < 10 || scq > 100 {
		t.Fatalf("UP-42: expected self_care_quality scaled to 0..100, got %v", wireEC.Meta["self_care_quality"])
	}
}

func TestUP74CoastalValidationForLiveaboardAndYachts(t *testing.T) {
	t.Parallel()

	// 1. Landlocked Yekaterinburg: liveaboard_sailboat, motor_yacht, superyacht MUST be blocked with localized reason.
	engLand, err := sim.NewPlayableModernEngine(224005, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "RUS",
		CityDefID:       "world:city:rus_yekaterinburg",
		StartingAge:     30,
		StartingCashUSD: 500_000_000_00, // $500M
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(Yekaterinburg): %v", err)
	}

	rawSail, _ := sim.MarshalPayload(sim.SwitchAlternativeDwellingPayload{Mode: modern.HousingLiveaboardSailboat})
	for _, lang := range []string{"en", "ru"} {
		prev := engLand.Preview(lang, kernel.CommandEnvelope{Type: sim.CmdSwitchAlternativeDwelling, Payload: rawSail})
		if prev.Valid {
			t.Fatalf("UP-74 [%s]: liveaboard_sailboat must be blocked in landlocked Yekaterinburg", lang)
		}
		if prev.ErrorText == "" || strings.Contains(prev.ErrorText, "requires_coastal_city") || strings.Contains(prev.ErrorText, "[missing:") {
			t.Fatalf("UP-74 [%s]: expected clean localized coastal error, got %q", lang, prev.ErrorText)
		}
	}
	for _, itemID := range []string{"motor_yacht", "superyacht"} {
		rawYacht, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: itemID})
		prev := engLand.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawYacht})
		if prev.Valid {
			t.Fatalf("UP-74: %s must be blocked in landlocked Yekaterinburg", itemID)
		}
		if prev.ErrorText == "" || strings.Contains(prev.ErrorText, "requires_coastal_city") || strings.Contains(prev.ErrorText, "[missing:") {
			t.Fatalf("UP-74: expected localized error for %s, got %q", itemID, prev.ErrorText)
		}
	}

	// 2. Coastal Lisbon & Sydney: liveaboard_sailboat and motor_yacht MUST be allowed!
	for _, tc := range []struct {
		iso, city string
	}{
		{"PRT", "world:city:prt_lisbon"},
		{"AUS", "world:city:aus_sydney"},
	} {
		engCoast, err := sim.NewPlayableModernEngine(224006, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:            modern.LaunchModeCustomBirth,
			CountryISO3:     tc.iso,
			CityDefID:       tc.city,
			StartingAge:     30,
			StartingCashUSD: 500_000_000_00,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine(%s): %v", tc.city, err)
		}
		if _, err := engCoast.Apply(kernel.CommandEnvelope{Type: sim.CmdSwitchAlternativeDwelling, Payload: rawSail}); err != nil {
			t.Fatalf("UP-74: liveaboard_sailboat should succeed in coastal %s: %v", tc.city, err)
		}
		rawYacht, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "motor_yacht"})
		if _, err := engCoast.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawYacht}); err != nil {
			t.Fatalf("UP-74: motor_yacht should succeed in coastal %s: %v", tc.city, err)
		}
	}
}

func TestUP12StepUntilBoundaryExplicitStopReason(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(224007, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
		StartingAge: 25,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.SetStorytellerPreset("calm")
	eng.State.PendingInterrupts = nil

	res, err := eng.StepUntilBoundary(2)
	if err != nil {
		t.Fatalf("StepUntilBoundary(2): %v", err)
	}
	if res.TicksExecuted <= 0 {
		t.Fatalf("expected >=1 tick executed, got %+v", res)
	}
	if res.PausedReason == "" {
		t.Fatalf("UP-12: StepUntilBoundary must always populate explicit PausedReason (interrupt/milestone/death/cap_reached), got empty in %+v", res)
	}
	if res.PausedByInterrupt && len(eng.State.PendingInterrupts) == 0 {
		t.Fatalf("UP-12: PausedByInterrupt=true with 0 PendingInterrupts (phantom silent stop)")
	}
}
