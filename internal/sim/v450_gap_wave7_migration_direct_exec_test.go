package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave7MigrationDirectExecuteAndPlanCoverage(t *testing.T) {
	t.Parallel()

	t.Run("apply_visa_execute_all_paths_asylum_work_investor_golden_and_errors", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47401, 32, 100_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		resCCEnt := ws.Entities.Get(pc.ResidenceCountryID)
		resCC, _, _ := kernel.GetComponent[modern.CountryComponent](resCCEnt, eng.Components, modern.CompCountry)

		// Pick distinct active target country (prefer USA for GoldenVisaGrantsInstantPR!).
		var tgtISO string
		var tgtCtryID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			if cid == pc.ResidenceCountryID {
				continue
			}
			ent := ws.Entities.Get(cid)
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, eng.Components, modern.CompCountry); ok && cc.ISO3 != "" && cc.ISO3 != resCC.ISO3 {
				tgtISO = cc.ISO3
				tgtCtryID = cid
				if cc.ISO3 == "USA" {
					break
				}
			}
		}
		if tgtISO == "" {
			t.Fatal("expected second active country")
		}
		// Ensure USA is promoted if current residence is not USA so we hit GoldenVisaGrantsInstantPR!
		if resCC.ISO3 != "USA" {
			if usID, _, ok := eng.resolveAndPromoteCountryCity(ws, "USA"); ok && usID != 0 {
				tgtISO = "USA"
				tgtCtryID = usID
			}
		}

		// Attach onsite job + spouse + minor child with job so AccompanyFamily & job-clearing fire!
		firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:mig7", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			CareerDefID: "software_engineer", EmployerID: firm.ID, MonthlySalary: 700_000, Currency: resCC.Currency,
			RemoteTier: modern.RemoteOnsite,
		})
		sp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:sp7", Alive: true})
		_ = kernel.SetComponent(sp, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 30, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		spRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: sp.ID, Kind: kernel.RelSpouse, Strength: 85})
		modern.SetRelationStage(spRel, modern.StageMarried, ws.Clock.Tick)
		ws.Graph.Add(kernel.Relation{From: sp.ID, To: firm.ID, Kind: kernel.RelEmployedBy})

		hVisa := eng.handlers[CmdApplyVisa]

		// 1. Dead actor & unknown country promote error!
		if err := hVisa.Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: applyVisaPlan{ActorID: 999999}}); err == nil {
			t.Fatal("expected dead actor error")
		}
		if err := hVisa.Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: applyVisaPlan{
			ActorID: actor.ID, TargetISO3: "ZZZ", NeedsPromote: true,
		}}); err == nil {
			t.Fatal("expected promote error for ZZZ")
		}
		if err := hVisa.Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: applyVisaPlan{
			ActorID: actor.ID, TargetISO3: "ZZZ", NeedsPromote: false,
		}}); err == nil {
			t.Fatal("expected missing target country error for ZZZ")
		}

		// 2. FeeLocal PayWithAutoFX failure when drained!
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, resCC.HouseholdPoolID)
		if err := hVisa.Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: applyVisaPlan{
			ActorID: actor.ID, TargetISO3: tgtISO, FromCurrency: resCC.Currency, FeeLocal: 500_000, Kind: modern.VisaDigitalNomad,
		}}); err == nil {
			t.Fatal("expected visa fee failure when drained")
		}

		// 3. Asylum: travel cost fail when drained + success with onsite job cleared + family relocated!
		if err := hVisa.Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: applyVisaPlan{
			ActorID: actor.ID, TargetISO3: tgtISO, FromCurrency: resCC.Currency, AsylumTravelCost: 500_000, Kind: modern.VisaAsylum,
		}}); err == nil {
			t.Fatal("expected asylum travel failure when drained")
		}
		wsAsy := v450CloneWorldState(t, eng)
		if err := hVisa.Execute(v450NewTickCtx(eng, wsAsy), ActionPlan{InternalData: applyVisaPlan{
			ActorID: actor.ID, TargetISO3: tgtISO, FromCurrency: resCC.Currency, Kind: modern.VisaAsylum,
			FinalOdds: 1.0, AccompanyFamily: true,
		}}); err != nil {
			t.Fatalf("expected asylum Execute success, got: %v", err)
		}
		carAfter, _, _ := kernel.GetComponent[modern.CareerComponent](wsAsy.Entities.Get(actor.ID), eng.Components, modern.CompCareer)
		if carAfter.EmployerID != 0 {
			t.Fatal("expected onsite job cleared on asylum move")
		}

		// 4. Investor visa to tgtISO (USA -> GoldenVisaGrantsInstantPR == true!): lock fail + success!
		if err := hVisa.Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: applyVisaPlan{
			ActorID: actor.ID, TargetISO3: tgtISO, FromCurrency: resCC.Currency, Kind: modern.VisaInvestor,
			LockLocal: 500_000, FinalOdds: 1.0,
		}}); err == nil {
			t.Fatal("expected investor lock failure when drained")
		}
		wsInv := v450CloneWorldState(t, eng)
		if err := hVisa.Execute(v450NewTickCtx(eng, wsInv), ActionPlan{InternalData: applyVisaPlan{
			ActorID: actor.ID, TargetISO3: tgtISO, FromCurrency: resCC.Currency, Kind: modern.VisaInvestor,
			LockLocal: 500_000, FinalOdds: 1.0, AccompanyFamily: true,
		}}); err != nil {
			t.Fatalf("expected investor Execute success, got: %v", err)
		}

		// 5. Work/DNV/Ancestry with AccompanyFamily & durMo <= 0 fallback!
		for _, kind := range []string{modern.VisaDigitalNomad, modern.VisaSpouseFamily, modern.VisaWorkingHoliday, modern.VisaAncestryRepatriation} {
			wsK := v450CloneWorldState(t, eng)
			if err := hVisa.Execute(v450NewTickCtx(eng, wsK), ActionPlan{InternalData: applyVisaPlan{
				ActorID: actor.ID, TargetISO3: tgtISO, FromCurrency: resCC.Currency, Kind: kind,
				FinalOdds: 1.0, AccompanyFamily: true,
			}}); err != nil {
				t.Fatalf("expected %s Execute success, got: %v", kind, err)
			}
		}

		// 6. Bilateral fast-track naturalization (ESP + MEX = 2yr) + Execute fee fail, odds fail, auto-name generation!
		hNat := eng.handlers[CmdApplyNaturalization]
		if err := hNat.Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: naturalizationPlan{ActorID: 999999}}); err == nil {
			t.Fatal("expected dead actor error on naturalization")
		}
		if err := hNat.Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: naturalizationPlan{
			ActorID: actor.ID, TargetCountryID: tgtCtryID, TargetISO3: tgtISO, TargetCurrency: resCC.Currency,
			TargetTreasuryID: resCC.TreasuryID, FromCurrency: resCC.Currency, FeeLocal: 500_000,
		}}); err == nil {
			t.Fatal("expected naturalization fee error when drained")
		}
		wsNatFail := v450CloneWorldState(t, eng)
		if err := hNat.Execute(v450NewTickCtx(eng, wsNatFail), ActionPlan{InternalData: naturalizationPlan{
			ActorID: actor.ID, TargetCountryID: tgtCtryID, TargetISO3: tgtISO, TargetCurrency: resCC.Currency,
			TargetTreasuryID: resCC.TreasuryID, FromCurrency: resCC.Currency, FinalOdds: 0.0,
		}}); err != nil {
			t.Fatalf("expected naturalization odds-fail nil, got: %v", err)
		}
		wsNatOK := v450CloneWorldState(t, eng)
		if err := hNat.Execute(v450NewTickCtx(eng, wsNatOK), ActionPlan{InternalData: naturalizationPlan{
			ActorID: actor.ID, TargetCountryID: tgtCtryID, TargetISO3: tgtISO, TargetCurrency: resCC.Currency,
			TargetTreasuryID: resCC.TreasuryID, FromCurrency: resCC.Currency, FinalOdds: 1.0,
			AdoptLocalGivenName: true, RenouncePrior: true, PriorCitISO3: resCC.ISO3,
		}}); err != nil {
			t.Fatalf("expected naturalization auto-name Execute success, got: %v", err)
		}

		// 7. RequestICT Execute: dead actor, odds fail, GlobalCityID lookup, missing city, CapPoolID fallback, sister creation!
		hICT := eng.handlers[CmdRequestICT]
		if err := hICT.Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: requestICTPlan{ActorID: 999999}}); err == nil {
			t.Fatal("expected dead actor error on ICT")
		}
		wsICTFail := v450CloneWorldState(t, eng)
		if err := hICT.Execute(v450NewTickCtx(eng, wsICTFail), ActionPlan{InternalData: requestICTPlan{
			ActorID: actor.ID, TargetISO3: tgtISO, FinalOdds: 0.0,
		}}); err != nil {
			t.Fatalf("expected ICT odds-fail nil, got: %v", err)
		}
		if err := hICT.Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: requestICTPlan{
			ActorID: actor.ID, TargetISO3: "ZZZ", FinalOdds: 1.0,
		}}); err == nil {
			t.Fatal("expected missing city/country error on ICT")
		}
		// Valid ICT Execute spawning new sister firm + CapPoolID relocation payout (EmployerID == 0)!
		var tgtCityID kernel.EntityID
		var tgtCityDefID string
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			cEnt := ws.Entities.Get(cid)
			if ci, ok, _ := kernel.GetComponent[modern.CityComponent](cEnt, eng.Components, modern.CompCity); ok && ci.CountryID == tgtCtryID {
				tgtCityID = cid
				tgtCityDefID = cEnt.DefID
				break
			}
		}
		if tgtCityID != 0 {
			wsICTOK := v450CloneWorldState(t, eng)
			if err := hICT.Execute(v450NewTickCtx(eng, wsICTOK), ActionPlan{InternalData: requestICTPlan{
				ActorID: actor.ID, TargetISO3: tgtISO, GlobalCityID: tgtCityDefID,
				FinalOdds: 1.0, MoveCostLocal: 100_000, SectorID: "unique_ict_sec", MNCGroupID: "unique_ict_mnc",
				Rung: 5,
			}}); err != nil {
				t.Fatalf("expected ICT sister-creation Execute success, got: %v", err)
			}
		}

		// 8. OpenForeignSubsidiary Execute: promote err, missing biz, missing firm comp, setup fee fail, seed fail with refund, happy path!
		hSub := eng.handlers[CmdOpenForeignSubsidiary]
		_ = hSub.Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: openForeignSubPlan{TargetISO3: "ZZZ", NeedsPromote: true}})
		_ = hSub.Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: openForeignSubPlan{TargetISO3: "ZZZ"}})
		_ = hSub.Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: openForeignSubPlan{TargetISO3: tgtISO, BusinessID: 999999}})
		bareBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:bare_sub", Alive: true})
		_ = hSub.Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: openForeignSubPlan{TargetISO3: tgtISO, BusinessID: bareBiz.ID}})
		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:ok_sub", Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
			PlayerOwned: true, CityID: pc.ResidenceCityID, Currency: resCC.Currency, SectorID: "tech",
			MNCFootprintISO3s: []string{resCC.ISO3},
		})
		if err := hSub.Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: openForeignSubPlan{
			ActorID: actor.ID, BusinessID: biz.ID, TargetISO3: tgtISO, FromCurrency: resCC.Currency, CostLocal: 1_000_000,
		}}); err == nil {
			t.Fatal("expected subsidiary setup fee fail when drained")
		}
		// Give actor just enough for setupFee (30%), NOT seedCap (70%) -> hits refund path (3159-3163)!
		tgtSnap, _ := eng.resolveTargetCountrySnapshot(ws, tgtISO)
		wsHalf := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsHalf, wsHalf.ActiveActorID, resCC.HouseholdPoolID)
		_ = wsHalf.Ledger.Mint(wsHalf.Clock.Tick, actor.ID, tgtSnap.Currency, 400_000, "test:only_setup")
		if err := hSub.Execute(v450NewTickCtx(eng, wsHalf), ActionPlan{InternalData: openForeignSubPlan{
			ActorID: actor.ID, BusinessID: biz.ID, TargetISO3: tgtISO, FromCurrency: tgtSnap.Currency, CostLocal: 1_000_000,
		}}); err == nil {
			t.Fatal("expected subsidiary seedCap fail + refund")
		}
		// Full happy path!
		wsSubOK := v450CloneWorldState(t, eng)
		if err := hSub.Execute(v450NewTickCtx(eng, wsSubOK), ActionPlan{InternalData: openForeignSubPlan{
			ActorID: actor.ID, BusinessID: biz.ID, TargetISO3: tgtISO, FromCurrency: resCC.Currency, CostLocal: 1_000_000,
		}}); err != nil {
			t.Fatalf("expected OpenForeignSubsidiary happy path success, got: %v", err)
		}

		// 9. TakeLanguageCourse dead actor Execute!
		_ = eng.handlers[CmdTakeLanguageCourse].Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: takeLangCoursePlan{ActorID: 999999}})
	})
}
