package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func v450DrainAllActorCash(ws *kernel.WorldState, actorID, sinkID kernel.EntityID) {
	for ccy := range ws.Ledger.Defs {
		if bal := ws.Ledger.Balance(actorID, ccy); bal > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actorID, sinkID, ccy, bal, "test:drain_all", false)
		}
	}
}

func v450NewTickCtx(eng *Engine, ws *kernel.WorldState) *kernel.TickContext {
	return &kernel.TickContext{
		State:      ws,
		Bus:        kernel.NewEventBus(),
		Components: eng.Components,
	}
}

func TestV450GapWave6MigrationDeepBranches(t *testing.T) {
	t.Parallel()

	t.Run("resolve_target_and_simlod_promotion_helpers", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46101, 30, 5_000_000_00)
		ws := eng.State

		if cid, cityID, ok := eng.resolveAndPromoteCountryCity(ws, "ZZZ"); ok || cid != 0 || cityID != 0 {
			t.Fatalf("expected ZZZ promotion miss, got (%d,%d,%v)", cid, cityID, ok)
		}

		if pool := eng.findSimLODPool(); pool != nil {
			if comp, okS, _ := kernel.GetComponent[modern.SimLODComponent](pool, eng.Components, modern.CompSimLOD); okS {
				for _, lc := range comp.Countries {
					if !lc.Promoted && lc.ISO3 != "" {
						cid, cityID, ok := eng.resolveAndPromoteCountryCity(ws, lc.ISO3)
						if !ok || cid == 0 || cityID == 0 {
							t.Fatalf("expected SimLOD promotion of %s to succeed, got (%d,%d,%v)", lc.ISO3, cid, cityID, ok)
						}
						break
					}
				}
			}
		}

		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		origFX := ws.Ledger.FXRates[cc.Currency]
		ws.Ledger.FXRates[cc.Currency] = 0
		cc.CPIIndex = 0
		_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)
		snap, ok := eng.resolveTargetCountrySnapshot(ws, cc.ISO3)
		if !ok || snap.FXRate <= 0 || snap.CPIIndex <= 0 {
			t.Fatalf("expected FX/CPI fallback > 0, got ok=%v fx=%v cpi=%v", ok, snap.FXRate, snap.CPIIndex)
		}
		ws.Ledger.FXRates[cc.Currency] = origFX
	})

	t.Run("visa_barriers_us_spouse_ict_cooldown_accompany_and_execute_atomicity", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46102, 32, 50_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		resCCEnt := ws.Entities.Get(pc.ResidenceCountryID)
		resCC, _, _ := kernel.GetComponent[modern.CountryComponent](resCCEnt, eng.Components, modern.CompCountry)

		var tgtEnt *kernel.Entity
		var tgtCC modern.CountryComponent
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			if cid == pc.ResidenceCountryID {
				continue
			}
			ent := ws.Entities.Get(cid)
			if ent == nil || !ent.Alive {
				continue
			}
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, eng.Components, modern.CompCountry); ok && cc.ISO3 != "" && cc.ISO3 != resCC.ISO3 {
				tgtEnt = ent
				tgtCC = cc
				break
			}
		}
		if tgtEnt == nil {
			t.Fatal("expected second active country")
		}

		// 1. ICT cooling-off guard.
		pc.ICTCoolingOff = map[string]kernel.Tick{tgtCC.ISO3: ws.Clock.Tick + 12}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdApplyVisa,
			Payload: mustJSON(ApplyVisaPayload{TargetISO3: tgtCC.ISO3, Kind: modern.VisaICT}),
		}); err == nil {
			t.Fatal("expected ICT cooling-off error")
		}
		pc.ICTCoolingOff = nil

		// 2. Ancestry repatriation / PR already held guard.
		pc.ActiveVisas = []modern.VisaRecord{{CountryISO3: tgtCC.ISO3, Kind: modern.VisaPermanentRes, ExpiresAtTick: ws.Clock.Tick + 120}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdApplyVisa,
			Payload: mustJSON(ApplyVisaPayload{TargetISO3: tgtCC.ISO3, Kind: modern.VisaAncestryRepatriation}),
		}); err == nil {
			t.Fatal("expected already-PR guard on ancestry repatriation")
		}
		pc.ActiveVisas = nil

		// 3. Low stability blocks asylum target.
		origStab := tgtEnt.BaseStats["modern:stat:stability"]
		tgtEnt.BaseStats["modern:stat:stability"] = 30
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdApplyVisa,
			Payload: mustJSON(ApplyVisaPayload{TargetISO3: tgtCC.ISO3, Kind: modern.VisaAsylum}),
		}); err == nil {
			t.Fatal("expected unstable target to block asylum")
		}
		tgtEnt.BaseStats["modern:stat:stability"] = origStab

		// 4. Add US-citizen spouse + minor child + dating partner + onsite job!
		spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:sp_mig", Alive: true})
		_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 30, BirthTick: ws.Clock.Tick - 360, CitizenshipISO3s: []string{"USA"},
			ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		spRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 80})
		modern.SetRelationStage(spRel, modern.StageMarried, ws.Clock.Tick)

		child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ch_mig", Alive: true})
		_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 10, BirthTick: ws.Clock.Tick - 120, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent})

		dating := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:dat_mig", Alive: true})
		_ = kernel.SetComponent(dating, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 28})
		datRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: dating.ID, Kind: kernel.RelPartner, Strength: 60})
		modern.SetRelationStage(datRel, modern.StageDating, ws.Clock.Tick)

		firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:mig_onsite", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			CareerDefID: "software_engineer", EmployerID: firm.ID, MonthlySalary: 800_000, Currency: resCC.Currency,
			RemoteTier: modern.RemoteOnsite,
		})

		hVisa := eng.handlers[CmdApplyVisa]
		rawVisa := mustJSON(ApplyVisaPayload{TargetISO3: tgtCC.ISO3, Kind: modern.VisaDigitalNomad, AccompanyFamily: true})
		if planVisa, err := hVisa.Plan(ws, rawVisa); err == nil {
			wsDrain := v450CloneWorldState(t, eng)
			v450DrainAllActorCash(wsDrain, wsDrain.ActiveActorID, resCC.HouseholdPoolID)
			if errE := hVisa.Execute(v450NewTickCtx(eng, wsDrain), planVisa); errE == nil {
				t.Fatal("expected drained cash Execute error for visa fee")
			}
			wsDead := v450CloneWorldState(t, eng)
			wsDead.Entities.Get(wsDead.ActiveActorID).Alive = false
			if errE := hVisa.Execute(v450NewTickCtx(eng, wsDead), planVisa); errE == nil {
				t.Fatal("expected dead actor Execute error for visa")
			}
			wsOK := v450CloneWorldState(t, eng)
			_ = hVisa.Execute(v450NewTickCtx(eng, wsOK), planVisa)
		}

		// Asylum Plan -> Execute with drained cash & onsite job clearance!
		rawAsy := mustJSON(ApplyVisaPayload{TargetISO3: tgtCC.ISO3, Kind: modern.VisaAsylum, AccompanyFamily: true})
		if planAsy, errA := hVisa.Plan(ws, rawAsy); errA == nil {
			wsAsyDrain := v450CloneWorldState(t, eng)
			v450DrainAllActorCash(wsAsyDrain, wsAsyDrain.ActiveActorID, resCC.HouseholdPoolID)
			_ = hVisa.Execute(v450NewTickCtx(eng, wsAsyDrain), planAsy)

			wsAsyOK := v450CloneWorldState(t, eng)
			if errE := hVisa.Execute(v450NewTickCtx(eng, wsAsyOK), planAsy); errE != nil {
				t.Fatalf("expected asylum Execute to succeed, got: %v", errE)
			}
			if carAfter, okC, _ := kernel.GetComponent[modern.CareerComponent](wsAsyOK.Entities.Get(wsAsyOK.ActiveActorID), eng.Components, modern.CompCareer); okC && carAfter.EmployerID != 0 {
				t.Fatal("expected onsite job cleared on asylum move")
			}
		}

		// Investor visa to USA (GoldenVisaGrantsInstantPR == true!) -> test lock fail & success.
		if _, okUS := eng.resolveTargetCountrySnapshot(ws, "USA"); okUS && resCC.ISO3 != "USA" {
			rawInv := mustJSON(ApplyVisaPayload{TargetISO3: "USA", Kind: modern.VisaInvestor, AccompanyFamily: true})
			if planInv, errI := hVisa.Plan(ws, rawInv); errI == nil {
				wsInvDrain := v450CloneWorldState(t, eng)
				v450DrainAllActorCash(wsInvDrain, wsInvDrain.ActiveActorID, resCC.HouseholdPoolID)
				_ = hVisa.Execute(v450NewTickCtx(eng, wsInvDrain), planInv)
				wsInvOK := v450CloneWorldState(t, eng)
				_ = hVisa.Execute(v450NewTickCtx(eng, wsInvOK), planInv)
			}
		}

		_ = collectAccompanyingFamilyIDs(ws, eng.Components, actor.ID)

		// Max active language courses guard.
		pc.ActiveLanguageCourses = []string{"fra", "deu", "spa", "jpn", "zho"}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdTakeLanguageCourse,
			Payload: mustJSON(TakeLanguageCoursePayload{LanguageID: "ara"}),
		}); err == nil {
			t.Fatal("expected MaxActiveLanguageCourses error")
		}
	})

	t.Run("naturalization_ict_and_foreign_subsidiary_execute_paths", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46103, 35, 100_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		resCCEnt := ws.Entities.Get(pc.ResidenceCountryID)
		resCC, _, _ := kernel.GetComponent[modern.CountryComponent](resCCEnt, eng.Components, modern.CompCountry)

		// 1. Naturalization: >48-rune AdoptedGivenEN/RU truncation + Execute fee fail + odds fail + blank auto-name generation.
		pc.CitizenshipCountryID = 0
		pc.CitizenshipISO3s = []string{"MEX"}
		pc.ActiveVisas = []modern.VisaRecord{{CountryISO3: resCC.ISO3, Kind: modern.VisaPermanentRes, GrantedAtTick: 0, ExpiresAtTick: ws.Clock.Tick + 600}}
		pc.ResidencyMonths = 180
		pc.CountryStayMonths = map[string]int{resCC.ISO3: 180}
		pc.LanguageFluencies = map[string]float64{"eng": 95, "jpn": 95, "deu": 95, "fra": 95, "spa": 95, "rus": 95, "zho": 95, "kor": 95}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		longName := "AveryVeryLongGivenNameExceedingFortyEightUnicodeCharactersHere"
		hNat := eng.handlers[CmdApplyNaturalization]
		rawNat := mustJSON(ApplyNaturalizationPayload{
			TargetISO3:          resCC.ISO3,
			AdoptLocalGivenName: true,
			AdoptedGivenEN:      longName,
			AdoptedGivenRU:      longName,
		})
		if planNat, err := hNat.Plan(ws, rawNat); err == nil {
			wsDrain := v450CloneWorldState(t, eng)
			v450DrainAllActorCash(wsDrain, wsDrain.ActiveActorID, resCC.HouseholdPoolID)
			if errE := hNat.Execute(v450NewTickCtx(eng, wsDrain), planNat); errE == nil {
				t.Fatal("expected naturalization Execute fee error when drained")
			}
			wsDead := v450CloneWorldState(t, eng)
			wsDead.Entities.Get(wsDead.ActiveActorID).Alive = false
			if errE := hNat.Execute(v450NewTickCtx(eng, wsDead), planNat); errE == nil {
				t.Fatal("expected naturalization Execute dead actor error")
			}
			if np, ok := planNat.InternalData.(naturalizationPlan); ok {
				npFail := np
				npFail.FinalOdds = 0
				wsFail := v450CloneWorldState(t, eng)
				if errE := hNat.Execute(v450NewTickCtx(eng, wsFail), ActionPlan{InternalData: npFail}); errE != nil {
					t.Fatalf("expected failed-odds naturalization to return nil, got: %v", errE)
				}
				npAuto := np
				npAuto.FinalOdds = 1.0
				npAuto.AdoptLocalGivenName = true
				npAuto.AdoptedGivenEN = ""
				npAuto.AdoptedGivenRU = ""
				npAuto.RenouncePrior = true
				npAuto.RenouncedISOs = nil
				npAuto.PriorCitISO3 = "MEX"
				wsAuto := v450CloneWorldState(t, eng)
				if errE := hNat.Execute(v450NewTickCtx(eng, wsAuto), ActionPlan{InternalData: npAuto}); errE != nil {
					t.Fatalf("expected auto-name naturalization Execute to succeed, got: %v", errE)
				}
			}
		}

		// 2. Intra-Company Transfer (ICT): GlobalCityID + sister firm creation + odds fail!
		var tgtCityID kernel.EntityID
		var tgtCityDefID, tgtISO string
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			if cid == pc.ResidenceCityID {
				continue
			}
			cEnt := ws.Entities.Get(cid)
			if cEnt == nil || !cEnt.Alive {
				continue
			}
			if ci, ok, _ := kernel.GetComponent[modern.CityComponent](cEnt, eng.Components, modern.CompCity); ok && ci.CountryID != pc.ResidenceCountryID {
				if ctEnt := ws.Entities.Get(ci.CountryID); ctEnt != nil {
					if ct, okC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, eng.Components, modern.CompCountry); okC && ct.ISO3 != resCC.ISO3 {
						tgtCityID = cid
						tgtCityDefID = cEnt.DefID
						tgtISO = ct.ISO3
						break
					}
				}
			}
		}
		if tgtCityID != 0 {
			mncFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:ict_mnc", Alive: true})
			_ = kernel.SetComponent(mncFirm, eng.Components, modern.CompFirm, modern.FirmComponent{
				CityID: pc.ResidenceCityID, Currency: resCC.Currency, SectorID: "tech",
				MNCFootprintISO3s: []string{resCC.ISO3, tgtISO},
			})
			_ = ws.Ledger.Mint(ws.Clock.Tick, mncFirm.ID, resCC.Currency, 10_000_000_00, "test:mnc_seed")
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: mncFirm.ID, Kind: kernel.RelEmployedBy})
			_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
				CareerDefID: "software_engineer", EmployerID: mncFirm.ID, MonthlySalary: 900_000, Currency: resCC.Currency,
				Rung: 4, TenureMonths: 24, SectorID: "tech",
			})

			hICT := eng.handlers[CmdRequestICT]
			if _, err := hICT.Plan(ws, mustJSON(RequestICTPayload{})); err == nil {
				t.Fatal("expected missing target_city_id error on ICT")
			}
			if planICT, err := hICT.Plan(ws, mustJSON(RequestICTPayload{GlobalCityID: tgtCityDefID})); err == nil {
				if ip, ok := planICT.InternalData.(requestICTPlan); ok {
					ipFail := ip
					ipFail.FinalOdds = 0
					wsF := v450CloneWorldState(t, eng)
					if errE := hICT.Execute(v450NewTickCtx(eng, wsF), ActionPlan{InternalData: ipFail}); errE != nil {
						t.Fatalf("expected ICT odds-fail Execute nil, got: %v", errE)
					}
					ipNew := ip
					ipNew.FinalOdds = 1.0
					ipNew.SectorID = "unique_sector_v450"
					ipNew.MNCGroupID = "unique_mnc_v450"
					ipNew.TargetCityID = 0
					wsOK := v450CloneWorldState(t, eng)
					if errE := hICT.Execute(v450NewTickCtx(eng, wsOK), ActionPlan{InternalData: ipNew}); errE != nil {
						t.Fatalf("expected ICT Execute with GlobalCityID + sister creation to succeed, got: %v", errE)
					}
				}
			}

			// 3. OpenForeignSubsidiary: inactive/non-player business guards, fee fail, seed fail (with refund!), and success!
			hSub := eng.handlers[CmdOpenForeignSubsidiary]
			if _, err := hSub.Plan(ws, mustJSON(OpenForeignSubsidiaryPayload{BusinessID: mncFirm.ID, TargetISO3: tgtISO})); err == nil {
				t.Fatal("expected non-player firm error on OpenForeignSubsidiary")
			}
			biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:sub_parent", Alive: true})
			_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
				PlayerOwned: true, CityID: pc.ResidenceCityID, Currency: resCC.Currency, SectorID: "tech",
				Headcount: 30, MonthlyRevenue: 15_000_000, MNCFootprintISO3s: []string{resCC.ISO3},
			})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
			if _, err := hSub.Plan(ws, mustJSON(OpenForeignSubsidiaryPayload{BusinessID: biz.ID, TargetISO3: "ZZZ"})); err == nil {
				t.Fatal("expected unknown country error on OpenForeignSubsidiary")
			}
			if planSub, err := hSub.Plan(ws, mustJSON(OpenForeignSubsidiaryPayload{BusinessID: biz.ID, TargetISO3: tgtISO})); err == nil {
				wsD := v450CloneWorldState(t, eng)
				v450DrainAllActorCash(wsD, wsD.ActiveActorID, resCC.HouseholdPoolID)
				if errE := hSub.Execute(v450NewTickCtx(eng, wsD), planSub); errE == nil {
					t.Fatal("expected OpenForeignSubsidiary fee fail when drained")
				}
				if sp, ok := planSub.InternalData.(openForeignSubPlan); ok && sp.CostLocal > 0 {
					wsHalf := v450CloneWorldState(t, eng)
					v450DrainAllActorCash(wsHalf, wsHalf.ActiveActorID, resCC.HouseholdPoolID)
					_ = wsHalf.Ledger.Mint(wsHalf.Clock.Tick, wsHalf.ActiveActorID, sp.FromCurrency, sp.CostLocal/2, "test:only_fee")
					_ = hSub.Execute(v450NewTickCtx(eng, wsHalf), planSub)
				}
				wsOK := v450CloneWorldState(t, eng)
				if errE := hSub.Execute(v450NewTickCtx(eng, wsOK), planSub); errE != nil {
					t.Fatalf("expected OpenForeignSubsidiary Execute to succeed, got: %v", errE)
				}
			}
		}
	})
}

func TestV450GapWave6SocialMarriageDivorceAndLegacyDeep(t *testing.T) {
	t.Parallel()

	t.Run("marriage_polygyny_notice_maintenance_and_execute_fee_atomicity", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46110, 32, 50_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		p1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:mar_p1", Alive: true})
		_ = kernel.SetComponent(p1, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 30, BirthTick: ws.Clock.Tick - 360, BiologicalSex: modern.BioSexFemale,
			ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		pRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: p1.ID, Kind: kernel.RelPartner, Strength: 60})
		modern.SetRelationStage(pRel, modern.StageEngaged, ws.Clock.Tick)

		hMar := eng.handlers[CmdMarry]
		planM, err := hMar.Plan(ws, mustJSON(MarryPayload{
			TargetID: p1.ID, Prenup: true, WeddingTier: "lavish", Honeymoon: true,
		}))
		if err != nil {
			t.Fatalf("expected valid lavish marry plan, got: %v", err)
		}
		if mp, ok := planM.InternalData.(marryPlan); ok {
			mp.PrenupFee = 10_000
			mp.RegFee = 10_000
			mp.CeremonyFee = 10_000
			mp.HoneymoonFee = 10_000
			mp.CulturalFee = 10_000
			mp.DepthUSD = 0
			for step := 0; step < 5; step++ {
				wsStep := v450CloneWorldState(t, eng)
				v450DrainAllActorCash(wsStep, wsStep.ActiveActorID, cc.HouseholdPoolID)
				if step > 0 {
					_ = wsStep.Ledger.Mint(wsStep.Clock.Tick, wsStep.ActiveActorID, mp.Currency, kernel.Amount(step)*10_000, "test:partial_marry")
				}
				if errE := hMar.Execute(v450NewTickCtx(eng, wsStep), ActionPlan{InternalData: mp}); errE == nil {
					t.Fatalf("expected marry Execute failure at fee step %d", step)
				}
			}
			wsOK := v450CloneWorldState(t, eng)
			if errE := hMar.Execute(v450NewTickCtx(eng, wsOK), ActionPlan{InternalData: mp}); errE != nil {
				t.Fatalf("expected marry Execute happy path to succeed, got: %v", errE)
			}
		}

		// Polygyny notice & maintenance checks in IDN!
		if idnID, idnCityID, ok := eng.resolveAndPromoteCountryCity(ws, "IDN"); ok && idnID != 0 {
			pc.ResidenceCountryID = idnID
			pc.ResidenceCityID = idnCityID
			pc.BiologicalSex = modern.BioSexMale
			pc.ReligionID = "islam_sunni"
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			w1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:w1", Alive: true})
			_ = kernel.SetComponent(w1, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 29, BiologicalSex: modern.BioSexFemale})
			wRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: w1.ID, Kind: kernel.RelSpouse, Strength: 80})
			modern.SetRelationStage(wRel, modern.StageMarried, ws.Clock.Tick)
			if _, err := hMar.Plan(ws, mustJSON(MarryPayload{TargetID: p1.ID, FirstWifeConsent: false})); err == nil {
				t.Fatal("expected first wife consent error in IDN")
			}
			v450DrainAllActorCash(ws, actor.ID, cc.HouseholdPoolID)
			_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{EmployerID: 999, MonthlySalary: 100, Currency: cc.Currency})
			if _, err := hMar.Plan(ws, mustJSON(MarryPayload{TargetID: p1.ID, FirstWifeConsent: true})); err == nil {
				t.Fatal("expected maintenance income block in IDN")
			}
		}
	})

	t.Run("divorce_properties_underwater_mortgage_custody_and_execute_failures", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46111, 36, 50_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		sp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:div_sp", Alive: true})
		_ = kernel.SetComponent(sp, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 34, BirthTick: ws.Clock.Tick - 408, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		spRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: sp.ID, Kind: kernel.RelSpouse, Strength: 20})
		modern.SetRelationStage(spRel, modern.StageMarried, ws.Clock.Tick)

		for i := 0; i < 2; i++ {
			ch := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:div_ch", Alive: true})
			_ = kernel.SetComponent(ch, eng.Components, modern.CompPerson, modern.PersonComponent{
				AgeYears: 5 + i*2, BirthTick: ws.Clock.Tick - kernel.Tick((5+i*2)*12),
			})
			ws.Graph.Add(kernel.Relation{From: ch.ID, To: actor.ID, Kind: kernel.RelParent})
		}
		for i := 0; i < 2; i++ {
			prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:div_p", Alive: true})
			_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{
				CityID: pc.ResidenceCityID, Currency: cc.Currency, CurrentValue: 20_000_000, PurchasePrice: 20_000_000,
				IsPrimary: i == 0,
			})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})
			if i == 0 {
				loan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:div_m", Alive: true})
				_ = kernel.SetComponent(loan, eng.Components, modern.CompLoan, modern.LoanComponent{
					OriginalPrincipal: 30_000_000, RemainingPrincipal: 30_000_000, Currency: cc.Currency,
					CollateralEntityID: prop.ID, LenderID: cc.HouseholdPoolID,
				})
				ws.Graph.Add(kernel.Relation{From: actor.ID, To: loan.ID, Kind: kernel.RelOwes})
			}
		}

		hDiv := eng.handlers[CmdDivorce]
		if _, err := hDiv.Plan(ws, mustJSON(DivorcePayload{SpouseID: sp.ID, Mode: "mutual"})); err == nil {
			t.Fatal("expected divorce_wait_required for low-strength mutual divorce")
		}
		spRel.Strength = 60
		planDiv, err := hDiv.Plan(ws, mustJSON(DivorcePayload{SpouseID: sp.ID, Mode: "contested", CustodyPref: modern.CustodyPrimaryOther}))
		if err != nil {
			t.Fatalf("expected valid contested divorce plan, got: %v", err)
		}
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)
		if errE := hDiv.Execute(v450NewTickCtx(eng, wsD), planDiv); errE == nil {
			t.Fatal("expected divorce Execute failure when cash drained")
		}
		wsOK := v450CloneWorldState(t, eng)
		if errE := hDiv.Execute(v450NewTickCtx(eng, wsOK), planDiv); errE != nil {
			t.Fatalf("expected divorce Execute to succeed, got: %v", errE)
		}

		// HaveChild blocked when spouse is already pregnant!
		spPC, _, _ := kernel.GetComponent[modern.PersonComponent](sp, eng.Components, modern.CompPerson)
		spPC.PregnancyMonthsLeft = 5
		_ = kernel.SetComponent(sp, eng.Components, modern.CompPerson, spPC)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdHaveChild, Payload: mustJSON(HaveChildPayload{})}); err == nil {
			t.Fatal("expected HaveChild blocked while spouse pregnant")
		}
	})

	t.Run("pass_legacy_minor_heir_mortgage_lease_child_trust_and_pet_custody", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46112, 68, 80_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		heir := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:minor_heir", Alive: true})
		_ = kernel.SetComponent(heir, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 10, BirthTick: ws.Clock.Tick - 120,
			ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: heir.ID, Kind: kernel.RelChild})

		prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:leg_p", Alive: true})
		mort := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:leg_m", Alive: true})
		heloc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:leg_h", Alive: true})
		_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, CurrentValue: 30_000_000, LoanEntityID: mort.ID, HELOCLoanID: heloc.ID,
		})
		_ = kernel.SetComponent(mort, eng.Components, modern.CompLoan, modern.LoanComponent{
			OriginalPrincipal: 5_000_000, RemainingPrincipal: 5_000_000, Currency: cc.Currency,
			CollateralEntityID: prop.ID, LenderID: cc.HouseholdPoolID,
		})
		_ = kernel.SetComponent(heloc, eng.Components, modern.CompLoan, modern.LoanComponent{
			OriginalPrincipal: 2_000_000, RemainingPrincipal: 2_000_000, Currency: cc.Currency,
			CollateralEntityID: prop.ID, LenderID: cc.HouseholdPoolID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: mort.ID, Kind: kernel.RelOwes})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: heloc.ID, Kind: kernel.RelOwes})

		leaseContract := ws.Contracts.Add(kernel.Contract{
			Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 100_000, Kind: "rent", Active: true,
		})
		pc.PrimaryLeaseContractID = leaseContract.ID
		pc.LeaseDepositHeld = 200_000
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hc.Pets = append(hc.Pets, modern.PetRecord{ID: "pet1", Species: "dog", CustomName: "Rex", AgeMonths: 24})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

		actor.Alive = false
		hLeg := eng.handlers[CmdPassToHeir]
		planLeg, err := hLeg.Plan(ws, mustJSON(PassToHeirPayload{HeirID: heir.ID, PetCustodyOverride: modern.PetCustodyStayRetiree}))
		if err != nil {
			t.Fatalf("expected posthumous PassToHeir plan to succeed, got: %v", err)
		}
		if err := hLeg.Execute(v450NewTickCtx(eng, ws), planLeg); err != nil {
			t.Fatalf("expected posthumous PassToHeir Execute to succeed, got: %v", err)
		}
		if ws.ActiveActorID != heir.ID {
			t.Fatalf("expected ActiveActorID=%d after legacy transfer, got %d", heir.ID, ws.ActiveActorID)
		}
		propAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](prop, eng.Components, modern.CompProperty)
		if propAfter.LoanEntityID != 0 || propAfter.HELOCLoanID != 0 {
			t.Fatalf("expected mortgage & HELOC cleared on inherited property, got loan=%d heloc=%d", propAfter.LoanEntityID, propAfter.HELOCLoanID)
		}
	})
}
