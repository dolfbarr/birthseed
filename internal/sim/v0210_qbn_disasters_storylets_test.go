package sim_test

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func mustApplyV0210(t *testing.T, eng *sim.Engine, cmdType string, payload any) sim.ActionPlan {
	t.Helper()
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		t.Fatalf("marshal %s: %v", cmdType, err)
	}
	plan, err := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	if err != nil {
		t.Fatalf("apply %s: %v", cmdType, err)
	}
	return plan
}

func TestV0210SchemaV3DisastersClimateTPSAsylumAndArticle1F(t *testing.T) {
	t.Parallel()

	// Find a deterministic seed where launching in Manila triggers Major/Catastrophic seismic+tsunami on first advance.
	var winSeed uint64
	for seed := uint64(1); seed <= 200; seed++ {
		engProbe, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:              modern.LaunchModeCustomBirth,
			CountryISO3:       "PHL",
			CityDefID:         "modern:city:manila",
			StartingAge:       28,
			StartingCashUSD:   8_000_000,
			StartingEducation: 70,
			FamilyWealthClass: modern.FamilyClassAffluent,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine(probe %d): %v", seed, err)
		}
		actorProbe := engProbe.State.Entities.Get(engProbe.State.ActiveActorID)
		pcProbe, _, _ := kernel.GetComponent[modern.PersonComponent](actorProbe, engProbe.Components, modern.CompPerson)
		rng := kernel.SplitRNG(engProbe.State.Seed, "hazard_v0210_"+modern.HazardSeismic, pcProbe.ResidenceCityID, 0)
		month := engProbe.State.Clock.SubUnit(0)
		if rng.Float64() < modern.SeasonalDisasterTickProb(0.999999, modern.HazardSeismic, month, 14.6) &&
			modern.RollHazardSeverity(rng.Float64()) == modern.HazardSeverityMajor {
			winSeed = seed
			break
		}
	}
	if winSeed == 0 {
		t.Fatal("could not find deterministic Manila seismic strike seed")
	}

	eng, err := sim.NewPlayableModernEngine(winSeed, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "PHL",
		CityDefID:         "modern:city:manila",
		StartingAge:       28,
		StartingCashUSD:   8_000_000,
		StartingEducation: 70,
		FamilyWealthClass: modern.FamilyClassAffluent,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor.Tags == nil {
		actor.Tags = make(map[string]bool)
	}
	actor.Tags["property_insured"] = true

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	ci, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
	if ci.Latitude == 0 {
		t.Fatalf("expected hydrated CityComponent.Latitude for Manila, got 0")
	}
	ci.SeismicAnnualProb = 0.999999
	ci.CoastalTsunamiRisk = true
	_ = kernel.SetComponent(cityEnt, eng.Components, modern.CompCity, ci)

	home := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(home, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: "php", CurrentValue: 50_000_000, Condition: 100, IsPrimary: true, UseMode: modern.PropUsePrimary,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: home.ID, Kind: kernel.RelOwns})

	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance(1): %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation after disaster+payout failed: %v", err)
	}

	// HUD, World, and Mobility views expose active disaster & 12m Climate TPS window.
	hud := eng.QueryHUD("en", "main")
	if hud.ActiveDisasterKind != modern.HazardSeismic || hud.ActiveDisasterMonthsLeft <= 0 {
		t.Fatalf("expected active seismic disaster on HUDView, got %+v", hud)
	}
	if hud.ClimateTPSMonthsLeft != int(modern.ClimateTPSWindowTicks)-1 || hud.ClimateTPSOriginISO3 != "PHL" {
		t.Fatalf("expected 11m Climate TPS remaining after tick 0 advance, got %+v", hud)
	}
	mob := eng.QueryMobilityOverview("en", "SGP")
	if !mob.ClimateTPSActive || mob.ClimateTPSMonthsLeft != int(modern.ClimateTPSWindowTicks)-1 || mob.ClimateTPSOriginISO3 != "PHL" {
		t.Fatalf("expected Climate TPS active on MobilityOverviewDTO, got %+v", mob)
	}
	world := eng.QueryWorld("en")
	var resRow *sim.CityRow
	for i := range world.Cities {
		if world.Cities[i].CityID == pc.ResidenceCityID {
			resRow = &world.Cities[i]
			break
		}
	}
	if resRow == nil || resRow.SeismicAnnualProb <= 0 || resRow.BuildingCodeResilience <= 0 || !resRow.CoastalTsunamiRisk || resRow.ActiveDisasterKind != modern.HazardSeismic {
		t.Fatalf("expected CityRow Schema v3 hazard fields on QueryWorld, got %+v", resRow)
	}

	// Verify pending tsunami interrupt formatting, affordability, and resolve via CmdResolveInterrupt.
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletDisasterTsunamiEvac {
		t.Fatalf("expected tsunami evacuation pending interrupt, got %+v", ws.PendingInterrupts)
	}
	intrID := ws.PendingInterrupts[0].ID
	for _, cid := range []string{"shelter_rebuild", "evacuate", "mutual_aid"} {
		if !eng.CanAffordInterruptChoice(modern.StoryletDisasterTsunamiEvac, cid) {
			t.Fatalf("expected affordable tsunami choice %q", cid)
		}
		if effEN := eng.FormatInterruptChoiceEffects("en", modern.StoryletDisasterTsunamiEvac, cid); effEN == "" {
			t.Fatalf("expected non-empty EN effect formatting for %q", cid)
		}
		if effRU := eng.FormatInterruptChoiceEffects("ru", modern.StoryletDisasterTsunamiEvac, cid); effRU == "" {
			t.Fatalf("expected non-empty RU effect formatting for %q", cid)
		}
		if effEN2 := eng.FormatInterruptChoiceEffects("en", modern.StoryletDisasterStrike, cid); effEN2 == "" {
			t.Fatalf("expected non-empty EN effect formatting for disaster_strike %q", cid)
		}
	}
	mustApplyV0210(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: intrID, ChoiceID: "evacuate",
	})

	// Also verify alternate disaster choice resolvers (shelter_rebuild & mutual_aid) cleanly.
	ws.PendingInterrupts = append(ws.PendingInterrupts,
		kernel.PendingInterrupt{ID: "dis_sh", StoryletID: modern.StoryletDisasterStrike, Choices: []kernel.InterruptChoice{{ID: "shelter_rebuild"}}},
		kernel.PendingInterrupt{ID: "dis_aid", StoryletID: modern.StoryletDisasterStrike, Choices: []kernel.InterruptChoice{{ID: "mutual_aid"}}},
	)
	mustApplyV0210(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "dis_sh", ChoiceID: "shelter_rebuild"})
	mustApplyV0210(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "dis_aid", ChoiceID: "mutual_aid"})

	// Check UNHCR Article 1F felony bar vs misdemeanor allowance before filing asylum to SGP (which has NO same-sex union law, proving Climate TPS is decoupled from SOGIESC union gate).
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.CriminalRecord = []modern.ConvictionRecord{{ID: "c1", Class: modern.OffenseClassFelViolent, CountryISO3: "PHL"}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	rawFailAsylum, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "SGP", Kind: modern.VisaAsylum})
	if prevFail := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawFailAsylum}); prevFail.Valid || !strings.Contains(prevFail.ErrorText, "Article 1F") {
		t.Fatalf("expected UNHCR Article 1F block for felony_violent, got %+v", prevFail)
	}
	if prevRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawFailAsylum}); prevRU.Valid || !strings.Contains(prevRU.ErrorText, "1F") {
		t.Fatalf("expected RU localized Article 1F error, got %+v", prevRU)
	}

	// Replace felony with non-bar misdemeanor: Climate TPS Asylum to SGP must SUCCEED with IsClimateTPS=true & persist across 4m adjudication!
	pcNow.CriminalRecord = []modern.ConvictionRecord{{ID: "c2", Class: "misdemeanor", CountryISO3: "PHL"}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	mustApplyV0210(t, eng, sim.CmdApplyVisa, sim.ApplyVisaPayload{TargetISO3: "SGP", Kind: modern.VisaAsylum})

	pcPostAsylum, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	av := modern.FindActiveVisa(pcPostAsylum.ActiveVisas, "SGP", ws.Clock.Tick)
	if av == nil || av.Kind != modern.VisaAsylum || !av.IsClimateTPS || !av.PendingAdjudication {
		t.Fatalf("expected pending SGP asylum VisaRecord with IsClimateTPS=true, got %+v", av)
	}

	// Snapshot round-trip preserves Latitude, ActiveDisaster*, ClimateTPS*, and VisaRecord.IsClimateTPS.
	snap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	if _, err := eng.LoadSnapshot(snap); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	actorReload := eng.State.Entities.Get(eng.State.ActiveActorID)
	pcReload, _, _ := kernel.GetComponent[modern.PersonComponent](actorReload, eng.Components, modern.CompPerson)
	if pcReload.ClimateTPSOriginISO3 != "PHL" || pcReload.ClimateTPSUntilTick == 0 {
		t.Fatalf("ClimateTPS fields lost across snapshot round-trip: %+v", pcReload)
	}
	ciReload, _, _ := kernel.GetComponent[modern.CityComponent](eng.State.Entities.Get(pcNow.ResidenceCityID), eng.Components, modern.CompCity)
	if ciReload.Latitude == 0 || ciReload.ActiveDisasterKind != modern.HazardSeismic {
		t.Fatalf("CityComponent Latitude/ActiveDisaster lost across snapshot: %+v", ciReload)
	}
	avReload := modern.FindActiveVisa(pcReload.ActiveVisas, "SGP", eng.State.Clock.Tick)
	if avReload == nil || !avReload.IsClimateTPS {
		t.Fatalf("VisaRecord.IsClimateTPS lost across snapshot: %+v", avReload)
	}
}

func TestV0210QBNStoryletsHooksMobilityBlockingAndBundleCoverage(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21099, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       32,
		StartingCashUSD:   12_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Verify updated legacy storylets & total 68 new storylets in loaded bundle.
	if st, ok := eng.Bundle.Storylets["personal_relationship_spark"]; !ok || st.ManualTrigger {
		t.Fatalf("expected personal_relationship_spark reconciled with ManualTrigger=false, got ok=%v st=%+v", ok, st)
	}
	if st, ok := eng.Bundle.Storylets["desire_fitness_kick"]; !ok || !slices.Contains(st.BlocksCongenitalTraits, modern.CongLame) {
		t.Fatalf("expected desire_fitness_kick to block CongLame (lame), got ok=%v st=%+v", ok, st)
	}
	sampleIDs := []string{
		"senior_pension_budget_tune", "macro_energy_tariff_spike", "landlord_seasonal_inspection",
		"biz_supplier_reliability_push", "acad_peer_review_symposium", "civic_townhall_budget_hearing",
		"syndicate_safe_house_logistics", "hobby_chess_cafe_simultaneous",
		"reg_na_harvest_gathering", "reg_eu_winter_market_stroll", "reg_ea_lunar_lantern_reunion",
		"reg_sea_monsoon_festival_lamps", "reg_mena_night_bazaar_iftar",
		"reg_ssa_harvest_percussion_fair", "reg_lao_southern_carnival_parade",
	}
	for _, id := range sampleIDs {
		if _, ok := eng.Bundle.Storylets[id]; !ok {
			t.Fatalf("expected v0.21.0 storylet %q in embedded bundle", id)
		}
	}

	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Wire friend, rental property, and active business so extended choice hooks mutate real entities.
	friend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 50})
	rental := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(rental, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: "usd", CurrentValue: 8_000_000, Condition: 80, UseMode: modern.PropUseRental,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: rental.ID, Kind: kernel.RelOwns})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(firm, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd", Productivity: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelOwns})

	// Test FormatInterruptChoiceEffects for new extended hooks in EN & RU.
	for _, pair := range [][2]string{
		{"landlord_seasonal_inspection", "full_overhaul"},
		{"biz_supplier_reliability_push", "dual_source"},
		{"reg_ea_lunar_lantern_reunion", "dumpling_table"},
	} {
		if en := eng.FormatInterruptChoiceEffects("en", pair[0], pair[1]); en == "" {
			t.Fatalf("empty EN effects for %v", pair)
		}
		if ru := eng.FormatInterruptChoiceEffects("ru", pair[0], pair[1]); ru == "" {
			t.Fatalf("empty RU effects for %v", pair)
		}
	}

	// Execute interrupts triggering PropertyConditionDelta, BusinessProdDelta, RelStrengthDelta & EmitReliefShock.
	ws.PendingInterrupts = []kernel.PendingInterrupt{
		{ID: "i_re", StoryletID: "landlord_seasonal_inspection", Choices: []kernel.InterruptChoice{{ID: "full_overhaul"}}},
		{ID: "i_bz", StoryletID: "biz_supplier_reliability_push", Choices: []kernel.InterruptChoice{{ID: "dual_source"}}},
		{ID: "i_ea", StoryletID: "reg_ea_lunar_lantern_reunion", Choices: []kernel.InterruptChoice{{ID: "dumpling_table"}}},
	}
	mustApplyV0210(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "i_re", ChoiceID: "full_overhaul"})
	mustApplyV0210(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "i_bz", ChoiceID: "dual_source"})
	mustApplyV0210(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "i_ea", ChoiceID: "dumpling_table"})

	propAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](rental, eng.Components, modern.CompProperty)
	if propAfter.Condition <= 80 {
		t.Fatalf("expected landlord_seasonal_inspection to increase rental condition > 80, got %.1f", propAfter.Condition)
	}
	firmAfter, _, _ := kernel.GetComponent[modern.FirmComponent](firm, eng.Components, modern.CompFirm)
	if firmAfter.Productivity <= 1.0 {
		t.Fatalf("expected biz_supplier_reliability_push to raise firm productivity > 1.0, got %.2f", firmAfter.Productivity)
	}
	for _, rel := range ws.Graph.Outgoing(actor.ID, kernel.RelFriend) {
		if rel.Strength <= 50 {
			t.Fatalf("expected RelStrengthDelta to boost friend strength > 50, got %.1f", rel.Strength)
		}
	}

	// AcquiredMobilityImpaired choice block check in IsInterruptChoiceBlocked.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, modern.HealthComponent{AcquiredMobilityImpaired: true})
	eng.Bundle.Storylets["mob_choice_test"] = modern.StoryletDef{
		ID: "mob_choice_test", TitleKey: "modern.story.connection.title", BodyKey: "modern.story.connection.body", Category: "health", Critical: true,
		Choices: []modern.StoryletChoiceDef{
			{ID: "sprint_race", LabelKey: "modern.story.connection.choice_invest", BlocksCongenitalTraits: []string{modern.CongLame}},
			{ID: "watch", LabelKey: "modern.story.connection.choice_solo"},
		},
	}
	if !eng.IsInterruptChoiceBlocked("mob_choice_test", "sprint_race") {
		t.Fatal("expected IsInterruptChoiceBlocked=true for CongLame choice when AcquiredMobilityImpaired=true")
	}
	if eng.IsInterruptChoiceBlocked("mob_choice_test", "watch") {
		t.Fatal("expected IsInterruptChoiceBlocked=false for unblocked choice")
	}
	if effEmpty := eng.FormatInterruptChoiceEffects("en", modern.StoryletDisasterStrike, "unknown_choice"); effEmpty != "" {
		t.Fatalf("expected empty effect string for unknown disaster choice, got %q", effEmpty)
	}
	if !eng.CanAffordInterruptChoice("senior_pension_budget_tune", "trim_leisure") {
		t.Fatal("expected free choice[0] on senior_pension_budget_tune to be affordable")
	}
	if !eng.CanAffordInterruptChoice(modern.StoryletDisasterStrike, "shelter_rebuild") {
		t.Fatal("expected free choice[0] on disaster_strike to be affordable")
	}
}
