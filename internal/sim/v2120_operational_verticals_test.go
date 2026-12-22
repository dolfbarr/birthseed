package sim_test

import (
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV2120HospitalityRetailOpsVenueExpansionAndRetireDisposition(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(212011, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       56,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   80_000_000,
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = nil

	// 1. Launch a Hospitality Venue (retry up to 10 attempts if launch RNG rolls failure).
	var bizID kernel.EntityID
	for attempt := 0; attempt < 10 && bizID == 0; attempt++ {
		raw, _ := json.Marshal(sim.StartBusinessPayload{
			SectorID:    "consumer",
			SeedCapital: 5_000_000,
			HireManager: false,
			Archetype:   sim.BizArchetypeHospitalityVenue,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: raw}); err != nil {
			t.Fatalf("CmdStartBusiness hospitality: %v", err)
		}
		for _, bz := range eng.QueryBusinesses("en") {
			if bz.Archetype == sim.BizArchetypeHospitalityVenue {
				bizID = bz.BusinessID
				break
			}
		}
	}
	if bizID == 0 {
		t.Fatal("failed to launch hospitality venue")
	}

	// 2. Plan==Execute parity on set_restaurant_ops (zero RNG mutation in Plan).
	opsPayload, _ := json.Marshal(sim.SetRestaurantOpsPayload{
		BusinessID:        bizID,
		MenuTier:          sim.MenuTierFineDining,
		OriginCuisineISO3: "KOR",
		KitchenFOHRatio:   0.60,
		HygieneBudgetTier: sim.HygieneBudgetStrict,
	})
	rngBefore, _ := eng.State.RNG.MarshalJSON()
	prevOps := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetRestaurantOps, Payload: opsPayload})
	if !prevOps.Valid {
		t.Fatalf("expected valid set_restaurant_ops preview, got %+v", prevOps)
	}
	rngAfter, _ := eng.State.RNG.MarshalJSON()
	if string(rngBefore) != string(rngAfter) {
		t.Fatal("set_restaurant_ops Plan mutated RNG state")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetRestaurantOps, Payload: opsPayload}); err != nil {
		t.Fatalf("Apply set_restaurant_ops: %v", err)
	}

	bizRows := eng.QueryBusinesses("en")
	if len(bizRows) == 0 || !bizRows[0].IsHospitality || bizRows[0].MenuTier != sim.MenuTierFineDining || bizRows[0].OriginCuisineISO3 != "KOR" {
		t.Fatalf("unexpected QueryBusinesses hospitality fields: %+v", bizRows)
	}
	wireBiz, err := eng.WireQueryGenericView("en", "query.businesses", nil)
	if err != nil || len(wireBiz.Items) == 0 || wireBiz.Items[0]["origin_cuisine_iso3"] != "KOR" {
		t.Fatalf("unexpected query.businesses wire DTO: err=%v items=%+v", err, wireBiz.Items)
	}

	// 3. Expand venue location (multi-unit SMB expansion for <30 staff).
	expRaw, _ := json.Marshal(sim.ExpandVenueLocationPayload{BusinessID: bizID})
	prevExp := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdExpandVenueLocation, Payload: expRaw})
	if !prevExp.Valid {
		t.Fatalf("expected valid expand_venue_location preview, got %+v", prevExp)
	}
	expanded := false
	for i := 0; i < 6 && !expanded; i++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdExpandVenueLocation, Payload: expRaw}); err != nil {
			t.Fatalf("Apply expand_venue_location: %v", err)
		}
		_, _ = eng.Advance(1)
		eng.State.PendingInterrupts = nil
		for _, bz := range eng.QueryBusinesses("en") {
			if bz.BusinessID == bizID && bz.VenueCount >= 2 {
				expanded = true
			}
		}
	}
	if !expanded {
		t.Fatal("expected expand_venue_location to increase VenueCount >= 2")
	}

	// 4. Exercise hospitality inspection & food-critic interrupt resolvers with SFC conservation.
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "test_insp",
		StoryletID: modern.StoryletHospitalityInspection,
		Tick:       eng.State.Clock.Tick,
		TargetID:   bizID,
		Resource:   kernel.ReserveCurrency,
		Amount:     150_000,
		Choices:    []kernel.InterruptChoice{{ID: "standard_audit"}, {ID: "deep_sanitize"}},
	})
	rawRes, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: "test_insp", ChoiceID: "deep_sanitize"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes}); err != nil {
		t.Fatalf("resolve hospitality inspection: %v", err)
	}
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "test_critic",
		StoryletID: modern.StoryletHospitalityFoodCritic,
		Tick:       eng.State.Clock.Tick,
		TargetID:   bizID,
		Resource:   kernel.ReserveCurrency,
		Amount:     120_000,
		Choices:    []kernel.InterruptChoice{{ID: "serve_house_menu"}, {ID: "chef_tasting"}},
	})
	rawCrit, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: "test_critic", ChoiceID: "chef_tasting"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawCrit}); err != nil {
		t.Fatalf("resolve food critic: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation after hospitality interrupts: %v", err)
	}

	// 5. Launch new small_retail_shop & specialty_cafe_chain archetypes.
	for _, arch := range []string{sim.BizArchetypeSmallRetailShop, sim.BizArchetypeConvenienceMiniMart, sim.BizArchetypeSpecialtyCafeChain} {
		raw, _ := json.Marshal(sim.StartBusinessPayload{
			SectorID:    "consumer",
			SeedCapital: 3_000_000,
			HireManager: true,
			Archetype:   arch,
		})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: raw}); !prev.Valid {
			t.Fatalf("expected valid preview for archetype %q, got %+v", arch, prev)
		}
	}

	// 6. Structured Retirement Business Disposition Prompt on CmdRetire (test Sell, Handover, Keep Passive GM).
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRetire}); err != nil {
		t.Fatalf("CmdRetire: %v", err)
	}
	if len(eng.State.PendingInterrupts) == 0 || eng.State.PendingInterrupts[0].StoryletID != modern.StoryletRetireBizDisposition {
		t.Fatalf("expected StoryletRetireBizDisposition interrupt on CmdRetire, got %+v", eng.State.PendingInterrupts)
	}
	intrID := eng.State.PendingInterrupts[0].ID
	rawSell, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: intrID, ChoiceID: "sell_equity"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawSell}); err != nil {
		t.Fatalf("resolve retire biz disposition (sell_equity): %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation after retire biz disposition: %v", err)
	}
}

func TestV2120InventorLabAndProCombatSportsFullLoop(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(212022, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       24,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   30_000_000,
		StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = nil

	// 1. Inventor's Lab: start software prototype -> advance to ready -> commercialize -> verify royalties + BW + wire RPC.
	rawStart, _ := json.Marshal(sim.StartPrototypePayload{Domain: sim.ProtoDomainSoftware, BudgetUSD: 400_000})
	rngSnap, _ := eng.State.RNG.MarshalJSON()
	prevStart := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartPrototype, Payload: rawStart})
	if !prevStart.Valid {
		t.Fatalf("expected valid start_prototype preview, got %+v", prevStart)
	}
	rngSnapAfter, _ := eng.State.RNG.MarshalJSON()
	if string(rngSnap) != string(rngSnapAfter) {
		t.Fatal("start_prototype Plan mutated RNG")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartPrototype, Payload: rawStart}); err != nil {
		t.Fatalf("Apply start_prototype: %v", err)
	}

	invBefore := eng.QueryInventorLab("en")
	if invBefore.ActiveCount != 1 || invBefore.ActiveBandwidth != modern.PrototypeBWPerUnit {
		t.Fatalf("unexpected QueryInventorLab after start: %+v", invBefore)
	}
	if _, err := eng.WireQueryGenericView("ru", "query.inventor_lab", nil); err != nil {
		t.Fatalf("WireQuery query.inventor_lab: %v", err)
	}

	// Advance 6 months so software_tool reaches Stage == ready.
	for i := 0; i < 6; i++ {
		_, _ = eng.Advance(1)
		eng.State.PendingInterrupts = nil
	}
	invReady := eng.QueryInventorLab("en")
	if len(invReady.Prototypes) != 1 || !invReady.Prototypes[0].CanCommercialize {
		t.Fatalf("expected prototype ready after 6 months, got %+v", invReady.Prototypes)
	}
	rawComm, _ := json.Marshal(sim.CommercializePrototypePayload{
		PrototypeID: invReady.Prototypes[0].ID,
		Mode:        sim.ProtoCommercialProductLaunch,
	})
	if prevC := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCommercializePrototype, Payload: rawComm}); !prevC.Valid {
		t.Fatalf("expected valid commercialize_prototype preview, got %+v", prevC)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCommercializePrototype, Payload: rawComm}); err != nil {
		t.Fatalf("Apply commercialize_prototype: %v", err)
	}
	invDone := eng.QueryInventorLab("ru")
	if invDone.Prototypes[0].Stage != modern.ProtoStageCommercialized || invDone.TotalRevenueUSD <= 0 {
		t.Fatalf("expected commercialized prototype revenue, got %+v", invDone)
	}

	// 2. Pro & Combat Sports loop: schedule bouts, sign endorsement, verify vitals BW & RPC, retire to Coach.
	rawBout, _ := json.Marshal(sim.ScheduleBoutOrSeasonPayload{DisciplineID: sim.SportDisciplineCombatMMA})
	rngSp, _ := eng.State.RNG.MarshalJSON()
	prevBout := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: rawBout})
	if !prevBout.Valid {
		t.Fatalf("expected valid schedule_bout_or_season preview, got %+v", prevBout)
	}
	rngSpAfter, _ := eng.State.RNG.MarshalJSON()
	if string(rngSp) != string(rngSpAfter) {
		t.Fatal("schedule_bout_or_season Plan mutated RNG")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: rawBout}); err != nil {
		t.Fatalf("Apply schedule_bout_or_season: %v", err)
	}
	spAfter1 := eng.QuerySportsCareer("en")
	if !spAfter1.Active || spAfter1.Wins+spAfter1.Losses != 1 || spAfter1.LifetimePurseUSD <= 0 {
		t.Fatalf("unexpected QuerySportsCareer after debut bout: %+v", spAfter1)
	}
	if _, err := eng.WireQueryGenericView("ru", "query.sports_career", nil); err != nil {
		t.Fatalf("WireQuery query.sports_career: %v", err)
	}

	// Ensure cooldown blocks immediate back-to-back bout.
	if prevCD := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: rawBout}); prevCD.Valid {
		t.Fatal("expected cooldown to block immediate back-to-back bout")
	}

	// Advance past cooldown/suspension and boost rank so endorsement offer unlocks.
	for i := 0; i < 14; i++ {
		_, _ = eng.Advance(1)
		eng.State.PendingInterrupts = nil
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	actor.BaseStats["core:stat:reputation"] = 50
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.SportsProfile.DivisionRank = 5
	pc.SportsProfile.Wins = 6
	pc.SportsProfile.SuspendedUntilTick = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	if prevEnd := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSignSportsEndorsement}); !prevEnd.Valid {
		t.Fatalf("expected valid endorsement preview for top-5 contender, got %+v", prevEnd)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSignSportsEndorsement}); err != nil {
		t.Fatalf("Apply sign_sports_endorsement: %v", err)
	}
	if spEnd := eng.QuerySportsCareer("en"); spEnd.EndorsementMonthlyUSD <= 0 {
		t.Fatalf("expected active endorsement monthly payout, got %+v", spEnd)
	}

	// Retire from sport into Coaching role.
	rawRet, _ := json.Marshal(sim.RetireFromSportPayload{TransitionRole: sim.SportPostRoleCoach})
	if prevRet := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRetireFromSport, Payload: rawRet}); !prevRet.Valid {
		t.Fatalf("expected valid retire_from_sport preview, got %+v", prevRet)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRetireFromSport, Payload: rawRet}); err != nil {
		t.Fatalf("Apply retire_from_sport: %v", err)
	}
	if spRet := eng.QuerySportsCareer("en"); !spRet.Retired || spRet.PostCareerRole != sim.SportPostRoleCoach {
		t.Fatalf("expected retired coach transition, got %+v", spRet)
	}

	// Verify Action Hub & Vitals & Snapshot round-trip & Conservation.
	_ = eng.QueryActionsHub("en", sim.ActionHubContext{})
	_ = eng.QueryActionsHub("ru", sim.ActionHubContext{})
	_ = eng.QueryVitalStatus("en")
	snap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	if _, err := eng.LoadSnapshot(snap); err != nil {
		t.Fatalf("LoadSnapshot round-trip: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV2120ValidationErrorsAndAlternateDispositionBranches(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(212033, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       58,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   50_000_000,
		StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = nil

	// Validation branches for set_restaurant_ops, expand_venue_location, start_prototype, commercialize_prototype, sports.
	badCmds := []kernel.CommandEnvelope{
		{Type: sim.CmdSetRestaurantOps, Payload: json.RawMessage(`{invalid`)},
		{Type: sim.CmdSetRestaurantOps, Payload: json.RawMessage(`{"business_id":0}`)},
		{Type: sim.CmdExpandVenueLocation, Payload: json.RawMessage(`{invalid`)},
		{Type: sim.CmdExpandVenueLocation, Payload: json.RawMessage(`{"business_id":999999}`)},
		{Type: sim.CmdStartPrototype, Payload: json.RawMessage(`{"domain":"bogus"}`)},
		{Type: sim.CmdStartPrototype, Payload: json.RawMessage(`{"domain":"software_tool","budget_usd":10}`)},
		{Type: sim.CmdCommercializePrototype, Payload: json.RawMessage(`{"prototype_id":"none","mode":"bad"}`)},
		{Type: sim.CmdCommercializePrototype, Payload: json.RawMessage(`{"prototype_id":"none"}`)},
		{Type: sim.CmdScheduleBoutOrSeason, Payload: json.RawMessage(`{"discipline_id":"pro_combat_mma"}`)}, // age 58 > 42
		{Type: sim.CmdSignSportsEndorsement},
		{Type: sim.CmdRetireFromSport},
	}
	for _, cmd := range badCmds {
		if prev := eng.Preview("en", cmd); prev.Valid {
			t.Fatalf("expected invalid preview for %s (%s)", cmd.Type, string(cmd.Payload))
		}
	}

	// Launch hospitality firm and exercise standard_audit low-hygiene fine + house_menu critic + handover_heir & keep_passive_gm retirement.
	var bizID kernel.EntityID
	for i := 0; i < 10 && bizID == 0; i++ {
		raw, _ := json.Marshal(sim.StartBusinessPayload{
			SectorID:    "consumer",
			SeedCapital: 5_000_000,
			Archetype:   sim.BizArchetypeHospitalityVenue,
		})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: raw})
		if rows := eng.QueryBusinesses("en"); len(rows) > 0 {
			bizID = rows[0].BusinessID
		}
	}
	if bizID == 0 {
		t.Fatal("failed to launch hospitality venue")
	}

	// Set low hygiene directly to test standard_audit fine transfer to Treasury.
	bizEnt := eng.State.Entities.Get(bizID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	ops := modern.NormalizeHospitalityOps(fc.HospitalityOps)
	ops.HygieneScore = 60
	fc.HospitalityOps = &ops
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc)

	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "insp_std",
		StoryletID: modern.StoryletHospitalityInspection,
		Tick:       eng.State.Clock.Tick,
		TargetID:   bizID,
		Resource:   kernel.ReserveCurrency,
		Amount:     100_000,
		Choices:    []kernel.InterruptChoice{{ID: "standard_audit"}, {ID: "deep_sanitize"}},
	})
	res1, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: "insp_std", ChoiceID: "standard_audit"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: res1}); err != nil {
		t.Fatalf("resolve standard_audit: %v", err)
	}

	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "crit_house",
		StoryletID: modern.StoryletHospitalityFoodCritic,
		Tick:       eng.State.Clock.Tick,
		TargetID:   bizID,
		Resource:   kernel.ReserveCurrency,
		Amount:     100_000,
		Choices:    []kernel.InterruptChoice{{ID: "serve_house_menu"}, {ID: "chef_tasting"}},
	})
	res2, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: "crit_house", ChoiceID: "serve_house_menu"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: res2}); err != nil {
		t.Fatalf("resolve serve_house_menu: %v", err)
	}

	// Test handover_heir and keep_passive_gm choices on retirement disposition.
	for _, choice := range []string{"handover_heir", "keep_passive_gm"} {
		eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         "ret_" + choice,
			StoryletID: modern.StoryletRetireBizDisposition,
			Tick:       eng.State.Clock.Tick,
			TargetID:   bizID,
			Resource:   kernel.ReserveCurrency,
			Amount:     500_000,
			Choices:    []kernel.InterruptChoice{{ID: "keep_passive_gm"}, {ID: "sell_equity"}, {ID: "handover_heir"}},
		})
		rawC, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: "ret_" + choice, ChoiceID: choice})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawC}); err != nil {
			t.Fatalf("resolve %s: %v", choice, err)
		}
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}

	// Cover additional Plan validation & Execute branches across all 7 v2.12.0 commands.
	moreBad := []kernel.CommandEnvelope{
		{Type: sim.CmdSetRestaurantOps, Payload: json.RawMessage(`{"business_id":` + jsonNumber(bizID) + `,"menu_tier":"invalid"}`)},
		{Type: sim.CmdSetRestaurantOps, Payload: json.RawMessage(`{"business_id":` + jsonNumber(bizID) + `,"hygiene_budget_tier":"invalid"}`)},
		{Type: sim.CmdSetRestaurantOps, Payload: json.RawMessage(`{"business_id":` + jsonNumber(bizID) + `,"origin_cuisine_iso3":"BADISO"}`)},
		{Type: sim.CmdSetRestaurantOps, Payload: json.RawMessage(`{"business_id":` + jsonNumber(bizID) + `,"kitchen_foh_ratio":0.95}`)},
		{Type: sim.CmdStartPrototype, Payload: json.RawMessage(`{invalid`)},
		{Type: sim.CmdCommercializePrototype, Payload: json.RawMessage(`{invalid`)},
		{Type: sim.CmdScheduleBoutOrSeason, Payload: json.RawMessage(`{invalid`)},
		{Type: sim.CmdRetireFromSport, Payload: json.RawMessage(`{invalid`)},
	}
	for _, cmd := range moreBad {
		if prev := eng.Preview("en", cmd); prev.Valid {
			t.Fatalf("expected invalid preview for %s (%s)", cmd.Type, string(cmd.Payload))
		}
	}

	// Test staff >= 30 & max venues cap on expand_venue_location.
	fc2, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	fc2.Headcount = 30
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc2)
	expRaw, _ := json.Marshal(sim.ExpandVenueLocationPayload{BusinessID: bizID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdExpandVenueLocation, Payload: expRaw}); prev.Valid {
		t.Fatal("expected expand_venue_location blocked at headcount >= 30")
	}
	fc2.Headcount = 6
	opsMax := modern.NormalizeHospitalityOps(fc2.HospitalityOps)
	opsMax.VenueCount = modern.MaxSMBVenueCount
	fc2.HospitalityOps = &opsMax
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc2)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdExpandVenueLocation, Payload: expRaw}); prev.Valid {
		t.Fatal("expected expand_venue_location blocked at MaxSMBVenueCount")
	}
	fc2.Archetype = modern.BizArchetypeSaaSDigital
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc2)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdExpandVenueLocation, Payload: expRaw}); prev.Valid {
		t.Fatal("expected expand_venue_location blocked for saas_digital")
	}
	setHospRaw, _ := json.Marshal(sim.SetRestaurantOpsPayload{BusinessID: bizID, MenuTier: sim.MenuTierBistro})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetRestaurantOps, Payload: setHospRaw}); prev.Valid {
		t.Fatal("expected set_restaurant_ops blocked for saas_digital")
	}

	// Young athlete title bout + multiple bouts (wins/losses/injury/suspension) + commentator retirement + license commercialization.
	engY, err := sim.NewPlayableModernEngine(212044, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       25,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   30_000_000,
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine young: %v", err)
	}
	engY.State.PendingInterrupts = nil

	// Exercise unknown sports discipline, title bout, and commentator retirement.
	if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: json.RawMessage(`{"discipline_id":"unknown_sport"}`)}); prev.Valid {
		t.Fatal("expected unknown sports discipline blocked")
	}
	actorY := engY.State.Entities.Get(engY.State.ActiveActorID)
	actorY.BaseStats["core:stat:health"] = 98
	actorY.BaseStats["core:stat:reputation"] = 60
	pcY, _, _ := kernel.GetComponent[modern.PersonComponent](actorY, engY.Components, modern.CompPerson)
	pcY.Innate.Physique = 19
	pcY.SportsProfile = &modern.SportsCareerState{
		Active:       true,
		DisciplineID: sim.SportDisciplineBoxing,
		LeagueID:     modern.SportLeagueWorld,
		DivisionRank: 2,
		Wins:         12,
	}
	_ = kernel.SetComponent(actorY, engY.Components, modern.CompPerson, pcY)

	// Run up to 8 title bouts across ticks to cover title win, memory anchor, wear/injury, and loss branches.
	titleRaw, _ := json.Marshal(sim.ScheduleBoutOrSeasonPayload{DisciplineID: sim.SportDisciplineBoxing, TitleBout: true})
	for i := 0; i < 6; i++ {
		if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: titleRaw}); prev.Valid {
			_, _ = engY.Apply(kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: titleRaw})
		}
		for m := 0; m < 7; m++ {
			_, _ = engY.Advance(1)
			engY.State.PendingInterrupts = nil
		}
	}
	if prevBadRole := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRetireFromSport, Payload: json.RawMessage(`{"transition_role":"invalid"}`)}); prevBadRole.Valid {
		t.Fatal("expected invalid transition_role blocked")
	}
	commRetRaw, _ := json.Marshal(sim.RetireFromSportPayload{TransitionRole: sim.SportPostRoleCommentator})
	if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdRetireFromSport, Payload: commRetRaw}); err != nil {
		t.Fatalf("retire_from_sport commentator: %v", err)
	}
	// Already retired from sport -> schedule_bout_or_season blocked.
	if prevAfterRet := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: titleRaw}); prevAfterRet.Valid {
		t.Fatal("expected schedule_bout_or_season blocked after sport retirement")
	}

	// Start 2 prototypes (max active cap) and test 3rd blocked + license commercialization.
	for _, dom := range []string{sim.ProtoDomainSoftware, sim.ProtoDomainHardware} {
		rawP, _ := json.Marshal(sim.StartPrototypePayload{Domain: dom})
		if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdStartPrototype, Payload: rawP}); err != nil {
			t.Fatalf("start_prototype %s: %v", dom, err)
		}
	}
	rawThird, _ := json.Marshal(sim.StartPrototypePayload{Domain: sim.ProtoDomainCleanEnergy})
	if prev3 := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartPrototype, Payload: rawThird}); prev3.Valid {
		t.Fatal("expected 3rd concurrent active prototype blocked")
	}
	// Advance 6 months and commercialize the ready software prototype via license mode.
	for m := 0; m < 6; m++ {
		_, _ = engY.Advance(1)
		engY.State.PendingInterrupts = nil
	}
	rawLic, _ := json.Marshal(sim.CommercializePrototypePayload{Mode: sim.ProtoCommercialLicense})
	if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdCommercializePrototype, Payload: rawLic}); err != nil {
		t.Fatalf("commercialize_prototype license: %v", err)
	}
	if err := engY.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation young: %v", err)
	}

	// Cover incarcerated, low-education, insufficient-cash, and suspended guards cleanly.
	actorY2 := engY.State.Entities.Get(engY.State.ActiveActorID)
	actorY2.BaseStats["core:stat:education"] = 20
	pcY2, _, _ := kernel.GetComponent[modern.PersonComponent](actorY2, engY.Components, modern.CompPerson)
	pcY2.SportsProfile = &modern.SportsCareerState{
		Active:             true,
		DisciplineID:       sim.SportDisciplineCombatMMA,
		DivisionRank:       10,
		SuspendedUntilTick: engY.State.Clock.Tick + 10,
		SuspensionReason:   modern.SportSuspendMedical,
	}
	_ = kernel.SetComponent(actorY2, engY.Components, modern.CompPerson, pcY2)
	rawEdu, _ := json.Marshal(sim.StartPrototypePayload{Domain: sim.ProtoDomainBiotech})
	if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartPrototype, Payload: rawEdu}); prev.Valid {
		t.Fatal("expected low-education biotech prototype blocked")
	}
	if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: titleRaw}); prev.Valid {
		t.Fatal("expected suspended athlete blocked from scheduling bout")
	}
	if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSignSportsEndorsement}); prev.Valid {
		t.Fatal("expected suspended athlete blocked from endorsement")
	}
	_ = engY.QuerySportsCareer("ru")
	pcY2.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actorY2, engY.Components, modern.CompPerson, pcY2)
	if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartPrototype, Payload: rawEdu}); prev.Valid {
		t.Fatal("expected incarcerated blocked from start_prototype")
	}
	if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCommercializePrototype, Payload: rawLic}); prev.Valid {
		t.Fatal("expected incarcerated blocked from commercialize_prototype")
	}
	if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: titleRaw}); prev.Valid {
		t.Fatal("expected incarcerated blocked from schedule_bout_or_season")
	}
}

func jsonNumber(id kernel.EntityID) string {
	b, _ := json.Marshal(id)
	return string(b)
}
