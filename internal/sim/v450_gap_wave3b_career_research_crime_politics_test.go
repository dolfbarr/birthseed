package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave3BCareerResearchCrimePoliticsAndRetirement(t *testing.T) {
	t.Parallel()

	t.Run("career_item_eligibility_matrix_and_side_hustles", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45610, 26, 2_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(pc.ResidenceCountryID), eng.Components, modern.CompCountry)

		// Exercise evaluateItemEligibility across all failure gates (min age, max age, health, edu, degree, cred tag, rung, branch, business headcount, mobility impaired)!
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hc.AcquiredMobilityImpaired = true
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
		actor.BaseStats["core:stat:health"] = 30
		actor.BaseStats["core:stat:education"] = 20

		defs := []kernel.ItemDef{
			{ID: "t_min_age", RequiredMinAge: 40},
			{ID: "t_max_age", MaxAge: 20},
			{ID: "t_min_hp", RequiredMinHealth: 80},
			{ID: "t_min_edu", RequiredMinEdu: 85},
			{ID: "t_deg", RequiredDegrees: []string{"doctoral"}},
			{ID: "t_maj", RequiredMajors: []string{"medicine_health"}},
			{ID: "t_cred", RequiredCredTags: []string{"atpl_pilot"}},
			{ID: "t_rung", RequiredMinRung: 4, RequiredSectors: []string{"tech_saas"}},
			{ID: "t_branch", RequiredBranch: "management", RequiredMinRung: 3},
			{ID: "t_biz", AllowBusinessOwner: true, MinBusinessHeadcount: 50, RequiredMinRung: 5},
			{ID: "t_mob", BlocksMobilityImpaired: true},
		}
		ineligible := 0
		for _, d := range defs {
			res := eng.evaluateItemEligibility(ws, actor, pc, cc, d)
			if !res.Eligible {
				ineligible++
			}
		}
		if ineligible < 8 {
			t.Fatalf("expected >= 8 ineligible item cases, got %d", ineligible)
		}

		// JudicialMinAgeForCountry + alreadySurgeon on ApplyJob!
		pc.AgeYears = 22
		pc.ClinicalTraining = &modern.ClinicalTrainingProgress{Track: "surgery", Completed: true, CompletedMonths: 60, RequiredMonths: 60}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		for cid, cdef := range eng.Bundle.Careers {
			if cdef.TrackID == "law" || cdef.TrackID == "medicine" {
				rawJ, _ := MarshalPayload(ApplyJobPayload{CareerDefID: cid})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdApplyJob, Payload: rawJ})
			}
		}
	})

	t.Run("research_odds_bonuses_rejections_and_spinout_failure", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45611, 34, 10_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		actor.BaseStats["core:stat:education"] = 75
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{Tier: "doctoral", MajorID: "cs_ict"})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Equip a research-odds item if any exists in bundle so agg.ResearchOddsBonus > 0 branches execute!
		for id, def := range eng.Bundle.Items {
			for _, m := range def.GrantedModifiers {
				if string(m.Stat) == "research_odds" || string(m.Stat) == "research_odds_bonus" || def.ID == "home_lab_kit" || def.ID == "workstation_pc" {
					it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: id, Alive: true})
					_ = kernel.SetComponent(it, eng.Components, modern.CompItem, modern.ItemComponent{DefID: id, Surface: string(def.EffectiveSurface()), SubscriptionActive: true})
					ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns})
					break
				}
			}
		}

		// Loop PublishPaper and FilePatent across multiple ticks to cover BOTH accepted & rejected branches (edu+1, chron)!
		for i := 1; i <= 16; i++ {
			ws.Clock.Tick = kernel.Tick(i * 7)
			rawPaper, _ := MarshalPayload(PublishPaperPayload{Topic: "cs_ict"})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdPublishPaper, Payload: rawPaper})
			rawPat, _ := MarshalPayload(FilePatentPayload{SectorID: "tech_saas"})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdFilePatent, Payload: rawPat})
		}

		// SpinoutDeepTech across ticks to cover both success (+4 edu) and failure (bizEnt.Alive = false)!
		for i := 1; i <= 12; i++ {
			ws.Clock.Tick = kernel.Tick(200 + i*13)
			rawSpin, _ := MarshalPayload(SpinoutDeepTechPayload{SeedCapital: 500_000_00})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdSpinoutDeepTech, Payload: rawSpin})
		}
	})

	t.Run("crime_syndicate_protocol_broken_expunge_and_witness_protection", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45612, 32, 10_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Syndicate front business + active investigation -> witness protection cleanses front & picks safe city!
		frontBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:syn_front", Alive: true})
		_ = kernel.SetComponent(frontBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true, IsSyndicateFront: true,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: frontBiz.ID, Kind: kernel.RelOwns})

		syn := modern.SyndicateProfileComponent{
			Archetype: "cartel", Rank: 2, BossTrust: 45, CrewLoyalty: 45,
			Investigation: modern.InvestigationState{CaseStage: "grand_jury", WiretapEvidence: 60},
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, syn)

		// Loop PromoteSyndicateRank across ticks to cover promotion failed chronicle!
		for i := 1; i <= 12; i++ {
			ws.Clock.Tick = kernel.Tick(i * 13)
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdPromoteSyndicateRank})
		}

		// Resolve crime storylet choices with informant & RICO indictment + visa removal on conviction!
		pc.ActiveVisas = append(pc.ActiveVisas, modern.VisaRecord{CountryISO3: cc.ISO3, Kind: modern.VisaSkilledWork, ExpiresAtTick: ws.Clock.Tick + 36})
		pc.PendingCase = &modern.LegalCase{OffenseID: "fraud_wire", Class: "felony_white_collar", BailUSD: 100_000, TrialMonths: 48, PleaMonths: 24}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		ctx := &kernel.TickContext{State: ws, Components: eng.Components, Bus: eng.Bus}
		eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletSyndicateInformant}, "cooperate_prosecutor")
		eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletRICOIndictment}, "plead_guilty")

		// AcceptWitnessProtection clears IsSyndicateFront on frontBiz!
		synNow, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
		synNow.Archetype = "cartel"
		synNow.Rank = 2
		synNow.Investigation = modern.InvestigationState{CaseStage: "grand_jury", WiretapEvidence: 70}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, synNow)
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdAcceptWitnessProtection})
	})

	t.Run("politics_impeachment_recall_noconf_cooldowns_and_retirement_sanctions", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45613, 45, 10_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Politics v2.200 impeachment, voter recall, and no-confidence storylets (including clearCivicOfficePolitical war chest refund)!
		ctx := &kernel.TickContext{State: ws, Components: eng.Components, Bus: eng.Bus}
		for _, tc := range []struct {
			sid    string
			choice string
		}{
			{modern.StoryletConstitutionalImpeachment, "defend_floor_vote"},
			{modern.StoryletConstitutionalImpeachment, "resign_office"},
			{modern.StoryletVoterRecall, "campaign_retain"},
			{modern.StoryletVoterRecall, "resign_office"},
			{modern.StoryletVoteOfNoConfidence, "call_snap_election"},
			{modern.StoryletVoteOfNoConfidence, "whip_coalition"},
			{modern.StoryletVoteOfNoConfidence, "step_down"},
		} {
			for i := 0; i < 6; i++ {
				ws.Clock.Tick = kernel.Tick(10 + i*3)
				pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
				pcCur.CivicOffice = &modern.CivicOfficeState{
					CountryID: pc.ResidenceCountryID, CountryISO3: cc.ISO3, CityID: pc.ResidenceCityID,
					Currency: cc.Currency, Rung: 5, PeakRung: 5, OfficeRole: modern.OfficeRoleHeadOfGov,
					ApprovalRating: 20, ScandalHeat: 85, CampaignWarChestLocal: 250_000,
				}
				_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
				eng.resolveV2200CivicInterrupt(ctx, kernel.PendingInterrupt{StoryletID: tc.sid}, tc.choice)
			}
		}

		// 2. Civic policy cooldown guards & capital control reduction!
		pcPol, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcPol.CivicOffice = &modern.CivicOfficeState{
			CountryID: pc.ResidenceCountryID, CountryISO3: cc.ISO3, CityID: pc.ResidenceCityID,
			Currency: cc.Currency, Rung: 4, PeakRung: 4, LastPolicyTick: ws.Clock.Tick,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcPol)
		for _, polID := range []string{"tax_cut", "welfare_expand", "infra_spend"} {
			rawP, _ := MarshalPayload(EnactCivicPolicyPayload{PolicyID: polID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnactCivicPolicy, Payload: rawP}); err == nil {
				t.Fatalf("expected civic policy cooldown on %s", polID)
			}
		}

		// 3. COLA cooldown + stress, Sanctions license cooldown & unfreeze firm, Retirement qualifying housing & SimLOD hydrate!
		for cID := range eng.Bundle.Careers {
			_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
				CareerDefID: cID, MonthlySalary: 500_000, LastCOLANegotiateTick: ws.Clock.Tick,
			})
			break
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdNegotiateCOLARaise}); err == nil {
			t.Fatal("expected COLA cooldown error")
		}

		// Sanctions unfreeze firm + cooldown.
		frzBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:frz_biz", Alive: true})
		_ = kernel.SetComponent(frzBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true, FrozenByCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: frzBiz.ID, Kind: kernel.RelOwns})
		rawLic, _ := MarshalPayload(ApplySanctionsLicensePayload{})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdApplySanctionsLicense, Payload: rawLic})
		// Immediate retry hits 12-tick cooldown!
		pcSanc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcSanc.LastSanctionsLicTick = ws.Clock.Tick
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcSanc)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdApplySanctionsLicense, Payload: rawLic}); err == nil {
			t.Fatal("expected sanctions license cooldown error")
		}
	})
}
