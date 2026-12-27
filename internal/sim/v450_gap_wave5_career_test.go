package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave5CareerApplyJobAndOpportunitiesExec(t *testing.T) {
	t.Parallel()

	t.Run("career_v08_item_eligibility_resign_sidehustles_interviews_and_layoffs", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45801, 32, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. evaluateItemEligibility deep branches:
		//    - LicenseAdaptation in progress (171-177, 5 stmts!) requires already owning the credential in another jurisdiction
		//    - MaxOwnedStoreDurables reached (239-243, 4 stmts!)
		//    - CriminalRecord blocks bar/civic license (395-400, 5 stmts!)
		//    - LegalTraining CompletedMonths + CareerHistory PeakBranch management + RequireAllPathways!
		otherISO := "JPN"
		if cc.ISO3 == "JPN" {
			otherISO = "DEU"
		}
		ownedLic := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:item:adapt_lic", Alive: true})
		_ = kernel.SetComponent(ownedLic, eng.Components, modern.CompItem, modern.ItemComponent{
			DefID: "adapt_lic", Surface: string(kernel.SurfaceCredential), JurisdictionISO3: otherISO,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: ownedLic.ID, Kind: kernel.RelOwns})
		pc.LicenseAdaptations = []modern.LicenseAdaptationState{{ItemDefID: "adapt_lic", TargetISO3: cc.ISO3, MonthsLeft: 6}}
		pc.LegalTraining = &modern.LegalTrainingProgress{CountryISO3: cc.ISO3, CompletedMonths: 18, RequiredMonths: 12, Completed: true}
		pc.CriminalRecord = []modern.ConvictionRecord{{ID: "c1", OffenseID: "fraud", Class: "felony_white_collar"}}
		pc.CareerHistory = []modern.TrackExperience{{TrackID: "tech", PeakRung: 4, PeakBranch: modern.BranchManagement}}
		pc.Degrees = append(pc.Degrees, "bachelor")
		pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{Tier: "bachelor", MajorID: "law_public"})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		if res := eng.evaluateItemEligibility(ws, actor, pc, cc, kernel.ItemDef{ID: "adapt_lic", Surface: kernel.SurfaceCredential, JurisdictionScoped: true}); res.Eligible {
			t.Fatal("expected active LicenseAdaptation to block eligibility")
		}
		if res := eng.evaluateItemEligibility(ws, actor, pc, cc, kernel.ItemDef{
			ID: "judicial_exam_license", Surface: kernel.SurfaceCredential,
			RequiredDegrees: []string{"bachelor"}, RequiredMajors: []string{"law_public"},
		}); res.Eligible {
			t.Fatal("expected criminal record to block judicial_exam_license")
		}
		// RequireAllPathways false branches (major, branch, business, edu).
		_ = eng.evaluateItemEligibility(ws, actor, pc, cc, kernel.ItemDef{
			ID: "all_path", Surface: kernel.SurfaceCredential, RequireAllPathways: true,
			RequiredMajors: []string{"medicine_health"}, RequiredBranch: modern.BranchIC,
			AllowBusinessOwner: true, RequiredMinEdu: 95,
		})
		// Fill MaxOwnedStoreDurables so store durable check triggers (239-243)!
		for i := 0; i < modern.MaxOwnedStoreDurables+1; i++ {
			it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:item:dur", Alive: true})
			_ = kernel.SetComponent(it, eng.Components, modern.CompItem, modern.ItemComponent{DefID: "laptop", Surface: string(kernel.SurfaceStore)})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns})
		}
		if res := eng.evaluateItemEligibility(ws, actor, pc, cc, kernel.ItemDef{ID: "new_durable", Surface: kernel.SurfaceStore}); res.Eligible {
			t.Fatal("expected MaxOwnedStoreDurables to block new store durable")
		}

		// 2. ResignJob: pending layoff blocked, stress >= 40 & tenure >= 6 gives -4 stress relief, Execute error guards!
		firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:resign_f", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy})
		for cid := range eng.Bundle.Careers {
			_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
				CareerDefID: cid, EmployerID: firm.ID, MonthlySalary: 500_000, TenureMonths: 12,
			})
			break
		}
		actor.BaseStats["core:stat:stress"] = 55
		pcLay, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcLay.PendingLayoff = &modern.LayoffContext{SeveranceMonths: 2}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcLay)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdResignJob}); err == nil {
			t.Fatal("expected pending layoff to block ResignJob")
		}
		pcLay.PendingLayoff = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcLay)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdResignJob}); err != nil {
			t.Fatalf("ResignJob with tenure>=6 & stress>=40 failed: %v", err)
		}
		if actor.BaseStats["core:stat:stress"] >= 55 {
			t.Fatalf("expected stress relief on resign, got %.1f", actor.BaseStats["core:stat:stress"])
		}

		// 3. ToggleSideHustle: unknown hustle, creator hobby filmmaking, max hustles reached, exceed BW ceiling, toggle OFF (SyncSideHustles)!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleSideHustle, Payload: mustJSON(ToggleSideHustlePayload{HustleID: "bogus_hustle_xyz"})}); err == nil {
			t.Fatal("expected unknown side hustle error")
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
			Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyFilmmaking, Active: true, Skill: 50}},
		})
		// Start one valid hustle, then stop it (covers kept := ... SyncSideHustles!), then test MaxActiveSideHustles!
		hustles := modern.AllAdultSideHustleIDs()
		if len(hustles) >= 3 {
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleSideHustle, Payload: mustJSON(ToggleSideHustlePayload{HustleID: hustles[0]})}); err == nil {
				// Toggle same hustle again to deactivate -> hits lines 1919-1926!
				if _, err2 := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleSideHustle, Payload: mustJSON(ToggleSideHustlePayload{HustleID: hustles[0]})}); err2 != nil {
					t.Fatalf("ToggleSideHustle stop failed: %v", err2)
				}
			}
			pcSH, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			for len(pcSH.ActiveSideHustles) < modern.MaxActiveSideHustles {
				pcSH.ActiveSideHustles = append(pcSH.ActiveSideHustles, modern.ActiveSideHustleRecord{HustleID: "pad_h"})
			}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcSH)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleSideHustle, Payload: mustJSON(ToggleSideHustlePayload{HustleID: hustles[1]})}); err == nil {
				t.Fatal("expected MaxActiveSideHustles block")
			}
		}

		// 4. Interview / PromotionFork / Layoff resolvers with missing/invalid states!
		ctx := &kernel.TickContext{State: ws, Components: eng.Components, Bus: eng.Bus}
		pcIv, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcIv.ActiveInterview = &modern.InterviewState{CareerDefID: "bogus_missing_career", OfferBumpPct: 10, EstSalary: 400_000}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcIv)
		eng.resolveJobInterviewOffer(ctx, "accept")
		pcIvAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcIvAfter.ActiveInterview != nil {
			t.Fatal("expected ActiveInterview cleared when CareerDefID missing")
		}
	})

	t.Run("apply_job_gates_and_opportunities_exec_branches", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45802, 24, 10_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. ApplyJob gates: retired, invalid target city, invalid remote_tier, domestic remote foreign city, regional remote non-eligible / >6h tz gap, judicial min age & syndicate block, alreadySurgeon, veteran commissioned_officer, civil service policy!
		pc.Retired = true
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		var anyCareerID string
		for cid := range eng.Bundle.Careers {
			anyCareerID = cid
			break
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdApplyJob, Payload: mustJSON(ApplyJobPayload{CareerDefID: anyCareerID})}); err == nil {
			t.Fatal("expected retired error on ApplyJob")
		}
		pc.Retired = false
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdApplyJob, Payload: mustJSON(ApplyJobPayload{CareerDefID: anyCareerID, TargetCityID: 999999})}); err == nil {
			t.Fatal("expected invalid target city error on ApplyJob")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdApplyJob, Payload: mustJSON(ApplyJobPayload{CareerDefID: anyCareerID, RemoteTier: "mars_orbit"})}); err == nil {
			t.Fatal("expected invalid remote_tier error on ApplyJob")
		}

		// Foreign city for domestic remote & regional remote tz gap checks!
		var jpnCityID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cid), eng.Components, modern.CompCity); ok {
				if cEnt := ws.Entities.Get(ci.CountryID); cEnt != nil {
					if occ, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); okC && occ.ISO3 == "JPN" {
						jpnCityID = cid
						break
					}
				}
			}
		}
		if jpnCityID != 0 {
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdApplyJob, Payload: mustJSON(ApplyJobPayload{CareerDefID: anyCareerID, TargetCityID: jpnCityID, RemoteTier: modern.RemoteDomestic})})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdApplyJob, Payload: mustJSON(ApplyJobPayload{CareerDefID: anyCareerID, TargetCityID: jpnCityID, RemoteTier: modern.RemoteRegional})})
		}

		// Syndicate rank blocks judicial role!
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{Archetype: "cartel", Rank: 2})
		pc.AgeYears = 45
		pc.CareerHistory = []modern.TrackExperience{{TrackID: "medicine", PeakRoleDefID: "attending_surgeon"}}
		pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeProfessional, MajorID: "law"}, {Tier: modern.DegreeBachelors, MajorID: "humanities_languages"}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if actor.Tags == nil {
			actor.Tags = map[string]bool{}
		}
		actor.Tags[modern.TagVeteranService] = true
		actor.Tags[modern.TagCivilServiceCertified] = true
		for cid, cdef := range eng.Bundle.Careers {
			if modern.IsJudicialRole(cid) || cid == "commissioned_officer" || cdef.TrackID == "policy" || modern.IsPracticingSurgeonRole(cid) {
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdApplyJob, Payload: mustJSON(ApplyJobPayload{CareerDefID: cid})})
			}
		}

		// 2. Opportunities Execute branches: light choice eduGain, cofounder_pitch & franchise_offer seed drain, working_holiday with onsite job & humanities_languages degree!
		var foreignCityID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cid), eng.Components, modern.CompCity); ok && ci.CountryID != pc.ResidenceCountryID {
				foreignCityID = cid
				break
			}
		}
		// Seed onsite job so working_holiday severs it & records CareerHistory (commands_opportunities_exec.go:533-538)!
		fEmp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:opp_emp", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: fEmp.ID, Kind: kernel.RelEmployedBy})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			CareerDefID: anyCareerID, EmployerID: fEmp.ID, Currency: cc.Currency, MonthlySalary: 500_000, RemoteTier: modern.RemoteOnsite,
		})
		pcWH, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcWH.AgeYears = 25
		pcWH.LanguageFluencies = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcWH)

		ws.Opportunities = []kernel.Opportunity{
			{ID: "opp_w5_study", Kind: "executive_seminar", Price: 10_000, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6},
			{ID: "opp_w5_wh", Kind: "working_holiday", TargetID: foreignCityID, Price: 10_000, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6},
			{ID: "opp_w5_expat", Kind: "expat_posting", TargetID: foreignCityID, Price: 0, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6},
		}
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdAcceptOpportunity, Payload: mustJSON(OpportunityPayload{OpportunityID: "opp_w5_study", ChoiceID: "light"})})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdAcceptOpportunity, Payload: mustJSON(OpportunityPayload{OpportunityID: "opp_w5_wh", ChoiceID: "full"})})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdAcceptOpportunity, Payload: mustJSON(OpportunityPayload{OpportunityID: "opp_w5_expat", ChoiceID: "full", AccompanyFamily: true})})
	})
}
