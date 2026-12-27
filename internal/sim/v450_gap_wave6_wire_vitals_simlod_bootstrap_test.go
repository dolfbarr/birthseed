package sim

import (
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV450GapWave6WireVitalsSimLODAndBootstrap(t *testing.T) {
	t.Parallel()

	t.Run("wire_bridge_nil_guards_real2026_critical_vitals_rivals_fo_items_and_interrupts", func(t *testing.T) {
		t.Parallel()
		var nilEng *Engine
		if c := nilEng.actorLocalCurrency(); c != kernel.ReserveCurrency {
			t.Fatalf("expected reserve currency for nil engine, got %s", c)
		}
		if dto := nilEng.WireMoney(100, kernel.ReserveCurrency); dto.MinorUnits != "100" && dto.MinorUnits != "" {
			t.Fatalf("unexpected WireMoney for nil engine: %+v", dto)
		}
		if s := nilEng.lookupLocaleFirst("en", "k"); s != "" {
			t.Fatalf("expected empty locale string for nil engine, got %q", s)
		}
		if b := nilEng.WireWorkstationBundle("en", "", nil); len(b.Timelines) != 0 {
			t.Fatal("expected empty workstation bundle for nil engine")
		}
		if entries := nilEng.WireChronicleEntries("en", nil); entries != nil {
			t.Fatal("expected nil chronicle entries for nil engine")
		}
		if code := MapErrorToWireCode(&ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "blocked"}); code != wire.CodeInvalidParams {
			t.Fatalf("expected CodeInvalidParams, got %d", code)
		}

		eng := newV450AutopilotEngine(t, 46401, 45, 50_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Enable Real2026 display basis!
		eng.SetDisplayPriceBasis(DisplayPriceBasisReal2026)
		_ = eng.WireMoney(1_000_000, cc.Currency)

		// Set critical health (< 35), TraditionalLivelihoodID, unknown CareerDefID, FamilyOffice, Retirement account, Owned item!
		actor.BaseStats["core:stat:health"] = 25
		pc.TraditionalLivelihoodID = "artisanal_fishing"
		pc.RetirementAccounts = []modern.RetirementAccount{{CountryISO3: cc.ISO3, WrapperKey: "ira", Balance: 500_000, Currency: cc.Currency, UnlockAge: 65}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			CareerDefID: "custom_unlisted_role", EmployerID: cc.HouseholdPoolID, MonthlySalary: 500_000, Currency: cc.Currency,
		})

		fo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:fo:wire_fo", Alive: true})
		_ = kernel.SetComponent(fo, eng.Components, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
			OwnerID: actor.ID, CountryID: pc.ResidenceCountryID, Currency: cc.Currency,
			Tier: "standard", Strategy: "balanced", GPCapital: 10_000_000_00,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: fo.ID, Kind: kernel.RelOwns})

		for id := range eng.Bundle.Items {
			it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:item:" + id, Alive: true})
			_ = kernel.SetComponent(it, eng.Components, modern.CompItem, modern.ItemComponent{DefID: id, Surface: string(kernel.SurfaceStore)})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns})
			break
		}

		ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
			ID: "w_intr", StoryletID: modern.StoryletConscriptionCallup,
			Choices: []kernel.InterruptChoice{{ID: "buyout", Label: kernel.NewTextRef("modern.choice.buyout", nil)}},
		})
		wb := eng.WireWorkstationBundle("en", "tl_1", nil)
		if !wb.VitalStatus.Alive || wb.Overview.CareerTitle == "" {
			t.Fatalf("expected alive vital status and career title, got alive=%v title=%q", wb.VitalStatus.Alive, wb.Overview.CareerTitle)
		}

		// Generic query views covering family_office, civic, retirement, items, allowances, education, property_quote numeric city_id!
		for _, q := range []struct {
			name   string
			params string
		}{
			{"family_office", `{}`},
			{"civic", `{}`},
			{"retirement", `{}`},
			{"items", `{}`},
			{"allowances", `{}`},
			{"education", `{}`},
			{"property_quote", `{"city_id":"999999"}`},
		} {
			_, _ = eng.WireQueryGenericView("en", q.name, json.RawMessage(q.params))
		}
	})

	t.Run("queries_vitals_all_bw_stress_hp_child_retirement_gambling_and_hobby_drivers", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46402, 68, 5_000_000)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)

		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)

		hc.Chronics = append(hc.Chronics, modern.ChronicCondition{Kind: "copd", Stage: "uncontrolled", Severity: 60, OnsetTick: 1})
		hc.Gambling = &modern.GamblingState{CompulsionActive: true, InTherapy: false, SelfExcludedUntilTick: 0}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

		sp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:vit_sp", Alive: true})
		_ = kernel.SetComponent(sp, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 65})
		spRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: sp.ID, Kind: kernel.RelSpouse, Strength: 40})
		modern.SetRelationStage(spRel, modern.StageSeparated, ws.Clock.Tick)

		_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
			Hobbies: []modern.HobbyRecord{
				{Discipline: modern.HobbyBirdwatching, Active: true, Skill: 40},
				{Discipline: modern.HobbyChess, Active: false, Skill: 20},
			},
		})
		pc.Prototypes = append(pc.Prototypes, modern.PrototypeProject{ID: "pr1", SectorID: "tech"})

		for _, rp := range []string{modern.RetPursuitVolunteer, modern.RetPursuitMemoir, modern.RetPursuitWellness} {
			pc.Retired = true
			pc.RetirementPursuit = rp
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			v := eng.QueryVitalStatus("en")
			if v.BandwidthCap <= 0 {
				t.Fatalf("expected positive BandwidthCap for pursuit %s", rp)
			}
		}

		pc.Retired = false
		pc.AgeYears = 12
		pc.ChildDev = &modern.ChildDevState{}
		for _, ca := range []string{modern.ChildActOlympiad, modern.ChildActArts, modern.ChildActVolunteer} {
			pc.ChildDev.Extracurriculars = []string{ca}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			_ = eng.QueryVitalStatus("en")
		}
	})

	t.Run("simlod_relocate_errors_promoted_city_and_school_transfer_fee", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46403, 35, 20_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

		if err := eng.ensureCitySectorFirms(999999); err == nil {
			t.Fatal("expected error for missing city entity")
		}

		ch := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:sl_ch", Alive: true})
		_ = kernel.SetComponent(ch, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 10, BirthTick: ws.Clock.Tick - 120,
			SchoolStatus: modern.SchoolStatusEnrolled, ChildSchoolPlan: "private",
			ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: ch.ID, To: actor.ID, Kind: kernel.RelParent})

		if pool := eng.findSimLODPool(); pool != nil {
			if comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](pool, eng.Components, modern.CompSimLOD); ok {
				for _, ci := range comp.Cities {
					if ci.Promoted && ci.EntityID != 0 && ci.EntityID != pc.ResidenceCityID {
						pc.ActiveVisas = append(pc.ActiveVisas, modern.VisaRecord{
							CountryISO3: ci.CountryISO3, Kind: modern.VisaPermanentRes, ExpiresAtTick: ws.Clock.Tick + 120,
						})
						_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
						hRel := eng.handlers[CmdPromoteAndRelocate]
						if planR, err := hRel.Plan(ws, mustJSON(PromoteAndRelocatePayload{GlobalCityID: ci.ID, AccompanyFamily: true})); err == nil {
							if errE := hRel.Execute(v450NewTickCtx(eng, ws), planR); errE != nil {
								t.Fatalf("expected PromoteAndRelocate Execute to succeed, got: %v", errE)
							}
						}
						break
					}
				}
			}
		}
	})

	t.Run("bootstrap_helpers_and_spawn_character_at_nonzero_tick", func(t *testing.T) {
		t.Parallel()
		ap := defaultScenarioAutopilotState(true, modern.ScenarioDef{
			ID: "sc_generic", Objectives: []modern.ScenarioObjectiveDef{{Kind: "syndicate_boss"}},
		})
		if ap.Preset != modern.AutopilotPresetUnderworld {
			t.Fatalf("expected AutopilotPresetUnderworld, got %q", ap.Preset)
		}
		if _, ok := assignMNCFirmMetadata(nil, "", "", "", nil); ok {
			t.Fatal("expected false for nil bundle assignMNCFirmMetadata")
		}
		if err := ensureGlobalBenchmarkMarketsForBundle(nil, nil, nil); err != nil {
			t.Fatalf("expected nil err for nil worldstate, got %v", err)
		}

		eng := newV450AutopilotEngine(t, 46404, 25, 1_000_000)
		eng.State.Clock.Tick = 24
		opts := DefaultLaunchOptions()
		opts.Mode = modern.LaunchModeCustomBirth
		opts.StartingAge = 20
		opts.StartingCashUSD = 2_500_000
		if _, err := eng.SpawnCharacter(opts); err != nil {
			t.Fatalf("SpawnCharacter at Tick>0 failed: %v", err)
		}
	})
}
