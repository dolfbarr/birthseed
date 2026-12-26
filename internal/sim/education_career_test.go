package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV06EducationCommandsScholarshipsChildSchoolAndCampaigns(t *testing.T) {
	t.Parallel()

	// 1. Night school & secondary track for an out-of-school teen.
	youthOpts := sim.DefaultLaunchOptions()
	youthOpts.Mode = modern.LaunchModeCustomBirth
	youthOpts.CountryISO3 = "NGA"
	youthOpts.CityDefID = "modern:city:lagos"
	youthOpts.StartingAge = 14
	engY, err := sim.NewPlayableModernEngine(601, kernel.CadenceMonthly, youthOpts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine youth: %v", err)
	}
	yActor := engY.State.Entities.Get(engY.State.ActiveActorID)
	ypc, _, _ := kernel.GetComponent[modern.PersonComponent](yActor, engY.Components, modern.CompPerson)
	ypc.SchoolStatus = modern.SchoolStatusNotEnrolled
	_ = kernel.SetComponent(yActor, engY.Components, modern.CompPerson, ypc)

	// Selecting a secondary track while not enrolled must fail cleanly.
	rawTrack, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "secondary_track", Track: modern.TrackSTEM})
	if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawTrack}); prev.Valid {
		t.Fatal("expected secondary_track rejected while out of school")
	}

	// Enroll in free Night School, then choose STEM track.
	rawNight, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "night_school"})
	if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawNight}); err != nil {
		t.Fatalf("enroll night_school: %v", err)
	}
	if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawTrack}); err != nil {
		t.Fatalf("select secondary_track stem: %v", err)
	}
	chY := engY.QueryCharacter("en")
	if chY.SchoolStatus != modern.SchoolStatusNightSchool || chY.SecondaryTrackText != "STEM" {
		t.Fatalf("unexpected youth education view: status=%q track=%q", chY.SchoolStatus, chY.SecondaryTrackText)
	}

	// 2. Adult degree enrollment with full prodigy scholarship -> graduation -> Scientist Track PhD odds match!
	adultOpts := sim.DefaultLaunchOptions()
	adultOpts.Mode = modern.LaunchModeCustomBirth
	adultOpts.CountryISO3 = "USA"
	adultOpts.CityDefID = "modern:city:nyc"
	adultOpts.StartingAge = 24
	adultOpts.StartingEducation = 82
	adultOpts.StartingCashUSD = 25_000_000
	eng, err := sim.NewPlayableModernEngine(602, kernel.CadenceMonthly, adultOpts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Innate = modern.InnateAttributes{Intellect: 17, Physique: 10, Charisma: 12, Willpower: 12, Luck: 16}
	pc.CongenitalTraits = []string{modern.CongProdigy}
	pc.RevealedCongenital = []string{modern.CongProdigy}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Vocational enrollment with high odds + full scholarship ($0 tuition).
	rawVoc, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeVocational})
	vocCmd := kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawVoc}
	prevVoc := eng.Preview("en", vocCmd)
	if !prevVoc.Valid || prevVoc.Odds == nil || prevVoc.Odds.FinalOdds < 0.85 {
		t.Fatalf("expected high-odds vocational preview for prodigy, got valid=%v err=%q odds=%+v", prevVoc.Valid, prevVoc.ErrorText, prevVoc.Odds)
	}
	balBefore := eng.State.Ledger.Balance(actor.ID, "usd")
	if _, err := eng.Apply(vocCmd); err != nil {
		t.Fatalf("apply vocational: %v", err)
	}
	if eng.State.Ledger.Balance(actor.ID, "usd") != balBefore {
		t.Fatal("expected full prodigy scholarship ($0 tuition)")
	}
	// Check over-cap degree duration helper with low INT.
	pcCheck, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcCheck.EnrolledDegree == modern.DegreeVocational {
		// Step remaining months (22m for applied_trades in USA) to graduate cleanly.
		monthsToGrad := pcCheck.DegreeMonthsLeft
		for m := 0; m < monthsToGrad; m++ {
			for len(eng.State.PendingInterrupts) > 0 {
				intr := eng.State.PendingInterrupts[0]
				r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
			}
			_, _ = eng.Advance(1)
		}
		chGrad := eng.QueryCharacter("en")
		if !modern.HasDegree(chGrad.Degrees, modern.DegreeVocational) {
			t.Fatalf("expected Vocational diploma after %d months, got degrees=%v enrolled=%q left=%d",
				monthsToGrad, chGrad.Degrees, chGrad.EnrolledDegree, chGrad.DegreeMonthsLeft)
		}
	}

	// Verify HARD PhD degree prerequisite on Scientist Track (lab_director): rejected without PhD, valid with PhD,
	// plus DegreeBlocked on CareerOptionRow and EarnedTraits odds factor on job/degree/business previews.
	rawLab, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "lab_director", TargetCityID: pc.ResidenceCityID})
	prevNoPhDEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawLab})
	prevNoPhDRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawLab})
	if prevNoPhDEN.Valid || !strings.Contains(prevNoPhDEN.ErrorText, "Requires") || !strings.Contains(prevNoPhDRU.ErrorText, "Требуется диплом") {
		t.Fatalf("expected lab_director hard-rejected without PhD with localized EN/RU error: valid=%v EN=%q RU=%q",
			prevNoPhDEN.Valid, prevNoPhDEN.ErrorText, prevNoPhDRU.ErrorText)
	}
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.JobBoardDefIDs = []string{"lab_director"}
	pcNow.EarnedTraits = []string{modern.EarnedScholar, modern.EarnedDisciplined, modern.EarnedInvestor}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	chBlocked := eng.QueryCharacter("en")
	if len(chBlocked.Careers) != 1 || !chBlocked.Careers[0].DegreeBlocked || len(chBlocked.EarnedTraitsText) != 3 {
		t.Fatalf("expected lab_director DegreeBlocked=true and 3 EarnedTraitsText, got careers=%+v earned=%v", chBlocked.Careers, chBlocked.EarnedTraitsText)
	}
	pcNow.Degrees = append(pcNow.Degrees, modern.DegreePhD)
	pcNow.EarnedDegrees = append(pcNow.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreePhD, MajorID: "natural_sciences", CountryISO3: "USA"})
	pcNow.Innate.Intellect = 5 // also check EstimateCommandExtraMonths for PhD degree
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	prevWithPhD := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawLab})
	if !prevWithPhD.Valid || prevWithPhD.Odds == nil || prevWithPhD.Odds.FinalOdds <= 0 {
		t.Fatalf("expected lab_director valid with PhD, got %+v", prevWithPhD)
	}
	hasEarnedFactor := false
	for _, f := range prevWithPhD.Odds.Factors {
		if f.Source.Key == "modern.odds.earned_traits" && f.Delta > 0 {
			hasEarnedFactor = true
		}
	}
	if !hasEarnedFactor {
		t.Fatalf("expected modern.odds.earned_traits positive factor in job preview, got %+v", prevWithPhD.Odds.Factors)
	}
	rawMBA, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeMBA})
	prevMBA := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawMBA})
	if !prevMBA.Valid || prevMBA.Odds == nil {
		t.Fatalf("expected MBA preview valid, got %+v", prevMBA)
	}
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 2_000_000})
	prevBiz := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	if !prevBiz.Valid || prevBiz.Odds == nil {
		t.Fatalf("expected business preview valid with earned traits, got %+v", prevBiz)
	}
	rawPhD, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreePhD})
	if extra := eng.EstimateCommandExtraMonths(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawPhD}); extra < 1 {
		t.Fatalf("expected >=1 over-cap extra months for INT=5 applying to PhD, got %d", extra)
	}

	// 3. Single actors cannot call CmdHaveChild; after marriage TTC activates & after birth SetChildSchool creates tuition contract.
	pcEdu, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcEdu.BiologicalSex = modern.BioSexFemale
	pcEdu.GenderIdentity = modern.GenderWoman
	pcEdu.RomanticOrientation = modern.OrientHetero
	pcEdu.TransitionState = modern.TransitionNone
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcEdu)
	childRaw, _ := sim.MarshalPayload(sim.HaveChildPayload{})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHaveChild, Payload: childRaw}); prev.Valid {
		t.Fatal("expected single actor CmdHaveChild to be rejected")
	}
	_ = marryEligiblePartnerForTest(t, eng)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdHaveChild, Payload: childRaw}); err != nil {
		t.Fatalf("have_child: %v", err)
	}
	childID := deliverChildForTest(t, eng)
	planRaw, _ := sim.MarshalPayload(sim.SetChildSchoolPayload{ChildID: childID, Plan: modern.ChildSchoolPrivate})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetChildSchool, Payload: planRaw}); err != nil {
		t.Fatalf("set_child_school private: %v", err)
	}
	soc := eng.QuerySocial("en")
	foundChild := false
	for _, c := range soc.Contacts {
		if c.PersonID == childID {
			foundChild = true
			if c.ChildSchoolPlan != modern.ChildSchoolPrivate {
				t.Fatalf("expected child school plan private, got %q", c.ChildSchoolPlan)
			}
		}
	}
	if !foundChild {
		t.Fatal("expected child in QuerySocial")
	}

	// 4. RunCampaign (job_hunt & venture_pitch) produces 3 tiered Likely/Stretch/Dream leads with 6m cooldown enforced!
	for campIdx, campKind := range []string{"job_hunt", "venture_pitch"} {
		if campIdx > 0 {
			// Verify immediate re-run fails cooldown check, then advance 6 months cleanly.
			campRawImm, _ := sim.MarshalPayload(sim.RunCampaignPayload{Kind: campKind})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRunCampaign, Payload: campRawImm}); err == nil {
				t.Fatalf("expected CampaignCooldownTicks (6m) to block immediate %s campaign", campKind)
			}
			for m := 0; m < 6; m++ {
				for len(eng.State.PendingInterrupts) > 0 {
					intr := eng.State.PendingInterrupts[0]
					r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
					_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
				}
				if _, err := eng.StepOneTick(); err != nil {
					t.Fatalf("cooldown step %d: %v", m, err)
				}
			}
			for len(eng.State.PendingInterrupts) > 0 {
				intr := eng.State.PendingInterrupts[0]
				r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
			}
		}
		campRaw, _ := sim.MarshalPayload(sim.RunCampaignPayload{Kind: campKind})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRunCampaign, Payload: campRaw}); err != nil {
			t.Fatalf("run_campaign %s: %v", campKind, err)
		}
		desk := eng.QueryDesk("en", 10)
		if len(desk.Opportunities) < 3 {
			t.Fatalf("expected 3 tiered opportunities after %s campaign, got %d", campKind, len(desk.Opportunities))
		}
		tiers := map[string]bool{}
		for _, o := range desk.Opportunities {
			tiers[o.Tier] = true
			if len(o.Choices) != 3 {
				t.Fatalf("expected 3 choices on %q, got %d", o.Kind, len(o.Choices))
			}
		}
		if !tiers[modern.OppTierLikely] || !tiers[modern.OppTierStretch] || !tiers[modern.OppTierDream] {
			t.Fatalf("expected likely/stretch/dream tiers from %s, got %v", campKind, tiers)
		}
		// Accept all 3 leads (full on stretch/dream, light on likely) to cover all execution branches with exact ledger conservation!
		for idx, o := range desk.Opportunities {
			choice := "full"
			if idx == 0 {
				choice = "light"
			}
			accRaw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: o.ID, ChoiceID: choice})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: accRaw}); err != nil {
				t.Fatalf("accept %s (%s): %v", o.Kind, choice, err)
			}
		}
	}

	// Also exercise uni_scholarship, lab_exchange, and expat_posting resolution paths directly.
	params := map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}
	for _, extraKind := range []string{"uni_scholarship", "lab_exchange", "expat_posting"} {
		id := "extra_" + extraKind
		eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
			ID:        id,
			Kind:      extraKind,
			Category:  modern.OpportunityCategory(extraKind),
			Tier:      modern.OppTierDream,
			Title:     kernel.NewTextRef("modern.opp."+extraKind+".title", params),
			Detail:    kernel.NewTextRef("modern.opp."+extraKind+".detail", params),
			TargetID:  pc.ResidenceCityID,
			Resource:  "usd",
			Price:     10_000,
			CreatedAt: eng.State.Clock.Tick,
			ExpiresAt: eng.State.Clock.Tick + 4,
		})
		accRaw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: id, ChoiceID: "full"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: accRaw}); err != nil {
			t.Fatalf("accept extra %s: %v", extraKind, err)
		}
	}
	// Verify uni_scholarship awarded a full-tuition voucher (never silent faculty-less enrollment!).
	pcAfterSchol, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfterSchol.EnrolledDegree == "" && pcAfterSchol.ScholarshipVoucherPct < 1.0 {
		t.Fatalf("expected uni_scholarship to grant 100%% voucher when not enrolled, got pct=%v", pcAfterSchol.ScholarshipVoucherPct)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check after v0.6 commands: %v", err)
	}

	// 5. Verify localized RU Lifestyle Action Preview (no raw "modest" / "comfortable") and Active Job Search board!
	lifeRaw, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: modern.LifestyleComfortable})
	prevLifeRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSetLifestyle, Payload: lifeRaw})
	if !prevLifeRU.Valid || len(prevLifeRU.GuaranteedDeltas) == 0 ||
		prevLifeRU.GuaranteedDeltas[0].Before != "Умеренный" || prevLifeRU.GuaranteedDeltas[0].After != "Комфортный" {
		t.Fatalf("expected localized RU lifestyle preview, got %+v", prevLifeRU.GuaranteedDeltas)
	}
	// Activate Job Search explicitly after earlier job-offer hire cleared stale vacancies (SA-67).
	huntRaw, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{Active: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: huntRaw}); err != nil {
		t.Fatalf("activate job search: %v", err)
	}
	chBoard := eng.QueryCharacter("en")
	if len(chBoard.Careers) == 0 || len(chBoard.Careers) > 6 {
		t.Fatalf("expected active Job Search board to show 1..6 discovered vacancies (not all 24), got %d", len(chBoard.Careers))
	}
}
