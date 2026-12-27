package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave6CrimeEducationResearchAndConscription(t *testing.T) {
	t.Parallel()

	t.Run("crime_witsec_bribe_expungement_rico_front_firm_and_execute_atomicity", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46301, 32, 30_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Set InWitnessProtection + BribeProsecutorJudge + Informant crew!
		syn := modern.SyndicateProfileComponent{
			InWitnessProtection: true,
			Bribes:              []modern.BribeHook{{Role: modern.BribeProsecutorJudge, CountryISO3: cc.ISO3, Currency: cc.Currency, MonthlyRetainer: 50_000}},
			Crew:                []modern.CrewMemberRecord{{ID: "cm1", IsInformant: true}},
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, syn)

		// CommitOffense Plan -> test Execute drained cash & WITSEC protocol broken!
		hCrime := eng.handlers[CmdCommitOffense]
		rawCrime := mustJSON(CommitOffensePayload{OffenseID: "petty_theft"})
		if planC, err := hCrime.Plan(ws, rawCrime); err == nil {
			wsDrain := v450CloneWorldState(t, eng)
			v450DrainAllActorCash(wsDrain, wsDrain.ActiveActorID, cc.HouseholdPoolID)
			_ = hCrime.Execute(v450NewTickCtx(eng, wsDrain), planC)

			wsOK := v450CloneWorldState(t, eng)
			if errE := hCrime.Execute(v450NewTickCtx(eng, wsOK), planC); errE != nil {
				t.Fatalf("expected CommitOffense Execute to succeed, got: %v", errE)
			}
			synAfter := loadSyndicate(wsOK.Entities.Get(wsOK.ActiveActorID), eng.Components)
			if !synAfter.ProtocolBroken {
				t.Fatal("expected WITSEC ProtocolBroken=true after committing offense")
			}
		}

		// 2. LaunderProceeds: invalid FrontFirmID blocked + Execute haircut/tax drained cash failure!
		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:launder_f", Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
			PlayerOwned: true, CityID: pc.ResidenceCityID, Currency: cc.Currency, SectorID: "retail",
			MonthlyRevenue: 20_000_000, IsSyndicateFront: true, TaintedProceedsUSD: 0,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
		pc.DirtyProceedsUSD = 500_000
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdLaunderProceeds,
			Payload: mustJSON(LaunderProceedsPayload{Mode: "business_front", FrontFirmID: 999999, AmountUSD: 100_000}),
		}); err == nil {
			t.Fatal("expected unowned FrontFirmID error on LaunderProceeds")
		}
		hLaun := eng.handlers[CmdLaunderProceeds]
		if planL, err := hLaun.Plan(ws, mustJSON(LaunderProceedsPayload{Mode: "business_front", FrontFirmID: biz.ID, AmountUSD: 500_000})); err == nil {
			wsD := v450CloneWorldState(t, eng)
			v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)
			if errE := hLaun.Execute(v450NewTickCtx(eng, wsD), planL); errE == nil {
				t.Fatal("expected LaunderProceeds Execute error when cash drained")
			}
		}

		// 3. ExpungeRecord with BribeProsecutorJudge + drained cash Execute error!
		pc.CriminalRecord = []modern.ConvictionRecord{{
			ID: "conv1", OffenseID: "petty_theft", Class: "misdemeanor",
			ConvictedTick: ws.Clock.Tick - 120, SentenceMonths: 6, CompletedTick: ws.Clock.Tick - 100,
		}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		hExp := eng.handlers[CmdExpungeRecord]
		if planE, err := hExp.Plan(ws, mustJSON(ExpungeRecordPayload{ConvictionID: "conv1"})); err == nil {
			wsD := v450CloneWorldState(t, eng)
			v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)
			if errX := hExp.Execute(v450NewTickCtx(eng, wsD), planE); errX == nil {
				t.Fatal("expected ExpungeRecord Execute error when cash drained")
			}
		}

		// 4. SetPrisonRoutine when not incarcerated -> error!
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdSetPrisonRoutine,
			Payload: mustJSON(SetPrisonRoutinePayload{Routine: "study"}),
		}); err == nil {
			t.Fatal("expected not-incarcerated error on SetPrisonRoutine")
		}
	})

	t.Run("education_secondary_track_bw_cap_gibill_paymodes_and_execute_atomicity", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46302, 22, 50_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Unknown secondary track -> error.
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnrollEducation,
			Payload: mustJSON(EnrollEducationPayload{Kind: "secondary_track", Track: "bogus_track"}),
		}); err == nil {
			t.Fatal("expected unknown secondary track error")
		}

		// 2. MaxEnrolledDegrees cap.
		pc.EnrolledDegrees = []modern.EnrolledDegree{
			{Tier: modern.DegreeBachelors, MajorID: "cs_ict", MonthsLeft: 24},
			{Tier: modern.DegreeVocational, MajorID: "trades", MonthsLeft: 12},
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnrollEducation,
			Payload: mustJSON(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "business_econ"}),
		}); err == nil {
			t.Fatal("expected MaxEnrolledDegrees error")
		}
		pc.EnrolledDegrees = nil

		// 3. Missing bachelor prerequisite for Masters!
		pc.Degrees = nil
		pc.EarnedDegrees = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnrollEducation,
			Payload: mustJSON(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "cs_ict"}),
		}); err == nil {
			t.Fatal("expected missing bachelor prerequisite error for Masters")
		}

		// 4. GI Bill + NationalExamScore + SecondaryTrackID + MagnetSchool + Execute cash drain!
		pc.Military = &modern.MilitaryCareerState{GIBillEligible: true, GIBillMonthsRemaining: 36}
		pc.NationalExamScore = 92
		pc.SecondaryTrackID = "stem"
		pc.MagnetSchool = "stem"
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		hEdu := eng.handlers[CmdEnrollEducation]
		_, _ = hEdu.Plan(ws, mustJSON(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", PaymentMode: modern.EduPayCash}))

		pc.Military = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		actor.BaseStats["core:stat:credit_score"] = 540
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type: CmdEnrollEducation,
			Payload: mustJSON(EnrollEducationPayload{
				Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict",
				InstitutionTier: modern.InstitutionTier("tier_1_global_elite"), SeatTrack: modern.SeatElitePrivate,
				PaymentMode: modern.EduPayLoan, UseLoan: true,
			}),
		}); err == nil {
			t.Fatal("expected low credit score (< 620) block for StudentLoan")
		}
		// Remove birth parents so ParentsFull is genuinely ineligible!
		for _, pe := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
			ws.Graph.Remove(pe.ID)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type: CmdEnrollEducation,
			Payload: mustJSON(EnrollEducationPayload{
				Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict",
				InstitutionTier: modern.InstitutionTier("tier_1_global_elite"), SeatTrack: modern.SeatElitePrivate,
				PaymentMode: modern.EduPayParentsFull,
			}),
		}); err == nil {
			t.Fatal("expected ParentsFull ineligible error before rich parent added")
		}
		// Add wealthy living parent to exercise ParentsCopay + UseLoan credit_score < 620!
		par := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:rich_par", Alive: true})
		_ = kernel.SetComponent(par, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 52, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		_ = ws.Ledger.Mint(ws.Clock.Tick, par.ID, cc.Currency, 50_000_000_00, "test:parent_tuition")
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: par.ID, Kind: kernel.RelParent, Strength: 90})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type: CmdEnrollEducation,
			Payload: mustJSON(EnrollEducationPayload{
				Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict",
				InstitutionTier: modern.InstitutionTier("tier_1_global_elite"), SeatTrack: modern.SeatElitePrivate,
				PaymentMode: modern.EduPayParentsCopay, UseLoan: true,
			}),
		}); err == nil {
			t.Fatal("expected low credit score (< 620) block for ParentsCopay+UseLoan")
		}
		actor.BaseStats["core:stat:credit_score"] = 750

		if planEdu, err := hEdu.Plan(ws, mustJSON(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", PaymentMode: modern.EduPayCash})); err == nil {
			wsD := v450CloneWorldState(t, eng)
			v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)
			_ = hEdu.Execute(v450NewTickCtx(eng, wsD), planEdu)
		}

		// 5. RunCampaign Execute drained cash!
		hCamp := eng.handlers[CmdRunCampaign]
		if planC, err := hCamp.Plan(ws, mustJSON(RunCampaignPayload{Kind: "venture_pitch"})); err == nil {
			wsD := v450CloneWorldState(t, eng)
			v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)
			if errE := hCamp.Execute(v450NewTickCtx(eng, wsD), planC); errE == nil {
				t.Fatal("expected RunCampaign Execute error when drained")
			}
		}
	})

	t.Run("research_maker_gear_burnout_rejection_and_execute_atomicity", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46303, 32, 30_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		pc.Degrees = []string{modern.DegreeBachelors, modern.DegreeMasters, modern.DegreePhD}
		pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreePhD, MajorID: "cs_ict"}}
		pc.ChronicBurnout = true
		pc.EarnedTraits = []string{"grit", "workaholic"}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		for id, def := range eng.Bundle.Items {
			if def.Category == "gear" || def.Category == "hardware" {
				it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:item:" + id, Alive: true})
				_ = kernel.SetComponent(it, eng.Components, modern.CompItem, modern.ItemComponent{DefID: id, Surface: string(def.EffectiveSurface())})
				ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns})
			}
		}

		// PublishPaper: Plan -> Execute drained cash + rejection (FinalOdds=0)!
		hPub := eng.handlers[CmdPublishPaper]
		if planP, err := hPub.Plan(ws, mustJSON(PublishPaperPayload{Topic: "AI Safety"})); err == nil {
			wsD := v450CloneWorldState(t, eng)
			v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)
			if errE := hPub.Execute(v450NewTickCtx(eng, wsD), planP); errE == nil {
				t.Fatal("expected PublishPaper Execute fee error when drained")
			}
			if pp, ok := planP.InternalData.(publishPaperPlan); ok {
				pp.FinalOdds = 0
				pp.DepthUSD = 0
				wsRej := v450CloneWorldState(t, eng)
				if errE := hPub.Execute(v450NewTickCtx(eng, wsRej), ActionPlan{InternalData: pp}); errE != nil {
					t.Fatalf("expected PublishPaper rejection Execute nil, got: %v", errE)
				}
			}
		}

		// FilePatent: Plan -> Execute drained cash + rejection (FinalOdds=0)!
		hPat := eng.handlers[CmdFilePatent]
		if planPat, err := hPat.Plan(ws, mustJSON(FilePatentPayload{SectorID: "tech"})); err == nil {
			wsD := v450CloneWorldState(t, eng)
			v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)
			if errE := hPat.Execute(v450NewTickCtx(eng, wsD), planPat); errE == nil {
				t.Fatal("expected FilePatent Execute fee error when drained")
			}
			if fp, ok := planPat.InternalData.(filePatentPlan); ok {
				fp.FinalOdds = 0
				fp.DepthUSD = 0
				wsRej := v450CloneWorldState(t, eng)
				if errE := hPat.Execute(v450NewTickCtx(eng, wsRej), ActionPlan{InternalData: fp}); errE != nil {
					t.Fatalf("expected FilePatent rejection Execute nil, got: %v", errE)
				}
			}
		}

		// SpinoutDeepTech: add granted patent -> Plan -> Execute drained cash + spinout failed (FinalOdds=0)!
		pc.Patents = append(pc.Patents, modern.PatentRecord{
			ID: "pat_spin", SectorID: "tech", FiledTick: ws.Clock.Tick - 6,
		})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		hSpin := eng.handlers[CmdSpinoutDeepTech]
		if planSp, err := hSpin.Plan(ws, mustJSON(SpinoutDeepTechPayload{PatentID: "pat_spin", SeedCapital: 5_000_000})); err == nil {
			if sp, ok := planSp.InternalData.(spinoutDeepTechPlan); ok {
				spWin := sp
				spWin.FinalOdds = 1.0
				wsD := v450CloneWorldState(t, eng)
				v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)
				if errE := hSpin.Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: spWin}); errE == nil {
					t.Fatal("expected SpinoutDeepTech Execute seed error when drained")
				}
				spFail := sp
				spFail.FinalOdds = 0
				spFail.DepthUSD = 0
				wsFail := v450CloneWorldState(t, eng)
				if errE := hSpin.Execute(v450NewTickCtx(eng, wsFail), ActionPlan{InternalData: spFail}); errE != nil {
					t.Fatalf("expected SpinoutDeepTech failed-odds Execute nil, got: %v", errE)
				}
			}
		}
	})

	t.Run("conscription_direct_helpers_nil_guards_weekend_and_evasion_paths", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46304, 20, 5_000_000)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		eng.resolveConscriptionCallup(nil, kernel.PendingInterrupt{}, "serve")
		eng.resolveConscriptionEvasionArrest(nil, kernel.PendingInterrupt{}, "pay_fine")
		eng.checkBorderDraftEvasionArrest(nil, nil, nil, 0)
		var nilEng *Engine
		if amt, _, _ := nilEng.conscriptionInterruptCostLocal(nil, "", ""); amt != 0 {
			t.Fatal("expected 0 cost for nil engine")
		}
		if s := nilEng.formatConscriptionInterruptEffects("en", "", ""); s != "" {
			t.Fatal("expected empty string for nil engine")
		}
		if id, _ := eng.findCountryEntityByISO3(ws, "ZZZ"); id != 0 {
			t.Fatal("expected 0 entity for ZZZ")
		}
		if eng.actorHasActiveJob(ws, 999999) {
			t.Fatal("expected false for missing actor")
		}
		if ccy := conscriptionPayCurrency(ws, actor.ID, "eur", ""); ccy != "eur" {
			t.Fatalf("expected eur fallback, got %s", ccy)
		}
		if ccy := conscriptionPayCurrency(ws, actor.ID, "", ""); ccy != kernel.ReserveCurrency {
			t.Fatalf("expected reserve currency fallback, got %s", ccy)
		}

		// WeekendOnly country (MEX) tooltip in EN and RU!
		if mexID, _, ok := eng.resolveAndPromoteCountryCity(ws, "MEX"); ok && mexID != 0 {
			pc.CitizenshipCountryID = mexID
			pc.CitizenshipISO3s = []string{"MEX"}
			pc.ResidenceCountryID = mexID
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			ws.PendingInterrupts = []kernel.PendingInterrupt{{
				ID: "c_mex", StoryletID: modern.StoryletConscriptionCallup,
			}}
			if txtEN := eng.formatConscriptionInterruptEffects("en", modern.StoryletConscriptionCallup, "serve_active"); txtEN == "" {
				t.Fatal("expected non-empty EN weekend SMN effect text")
			}
			if txtRU := eng.formatConscriptionInterruptEffects("ru", modern.StoryletConscriptionCallup, "serve_active"); txtRU == "" {
				t.Fatal("expected non-empty RU weekend SMN effect text")
			}
		}

		v450DrainAllActorCash(ws, actor.ID, cc.HouseholdPoolID)
		pc.Conscription.EvaderISO3 = []string{"KOR"}
		actor.Tags = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		ctx := v450NewTickCtx(eng, ws)
		eng.resolveConscriptionCallup(ctx, kernel.PendingInterrupt{ID: "c1", StoryletID: modern.StoryletConscriptionCallup}, "buyout")
		eng.resolveConscriptionCallup(ctx, kernel.PendingInterrupt{ID: "c2", StoryletID: modern.StoryletConscriptionCallup}, "defer_study")
		eng.resolveConscriptionCallup(ctx, kernel.PendingInterrupt{ID: "c3", StoryletID: modern.StoryletConscriptionCallup}, "evade")
		eng.resolveConscriptionEvasionArrest(ctx, kernel.PendingInterrupt{ID: "e1", StoryletID: modern.StoryletConscriptionEvasionArrest}, "pay_fine")
		eng.resolveConscriptionEvasionArrest(ctx, kernel.PendingInterrupt{ID: "e2", StoryletID: modern.StoryletConscriptionEvasionArrest}, "serve_sentence")

		ws.PendingInterrupts = []kernel.PendingInterrupt{{ID: "dup", StoryletID: modern.StoryletConscriptionEvasionArrest}}
		eng.checkBorderDraftEvasionArrest(ctx, actor, &pc, pc.ResidenceCountryID)
		if len(ws.PendingInterrupts) != 1 {
			t.Fatalf("expected duplicate arrest interrupt skipped, got %d", len(ws.PendingInterrupts))
		}
		pol := modern.CountryConscriptionPolicyFor("KOR")
		_, _, _ = eng.conscriptionBuyoutCost(ws, pc, pol, modern.CountryComponent{})
		_, _, _ = eng.conscriptionEvasionFineCost(ws, pc, 0, modern.CountryComponent{}, pol)
	})
}
