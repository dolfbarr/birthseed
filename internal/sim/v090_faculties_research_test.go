package sim_test

import (
	"bytes"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/systems/techwaves"
)

func TestV090All18FacultiesAnd54SpecializationsEnrollment(t *testing.T) {
	t.Parallel()

	if ver, err := kernel.ParseSemVer(sim.SimVersion); err != nil || ver.Major < 1 {
		t.Fatalf("expected valid v1+ SimVersion, got %q (err=%v)", sim.SimVersion, err)
	}

	eng, err := sim.NewPlayableModernEngine(9001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       20,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   50_000_000,
		StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	for _, lang := range []string{"en", "ru"} {
		cat := eng.QueryEducationCatalog(lang)
		if len(cat.Faculties) != 19 {
			t.Fatalf("expected 19 faculties (%s), got %d", lang, len(cat.Faculties))
		}
		totalSpecs := 0
		for _, fac := range cat.Faculties {
			if len(fac.Specializations) != 3 {
				t.Fatalf("faculty %q (%s) expected 3 specializations, got %d", fac.ID, lang, len(fac.Specializations))
			}
			totalSpecs += len(fac.Specializations)
		}
		if totalSpecs != 57 {
			t.Fatalf("expected 57 specializations (%s), got %d", lang, totalSpecs)
		}
	}

	// Verify Preview succeeds cleanly for every one of the 19 faculties and their specializations.
	// Grant a STEM Bachelor's temporarily for post-BA-only faculties (medicine_clinical in USA), then restore.
	cat := eng.QueryEducationCatalog("en")
	actorV90 := eng.State.Entities.Get(eng.State.ActiveActorID)
	for _, fac := range cat.Faculties {
		tier := modern.DegreeBachelors
		grantedTemp := false
		if !containsStr(fac.AllowedTiers, tier) {
			tier = modern.DegreeProfessional
			if !containsStr(fac.AllowedTiers, tier) {
				tier = fac.AllowedTiers[0]
			}
			pcTmp, _, _ := kernel.GetComponent[modern.PersonComponent](actorV90, eng.Components, modern.CompPerson)
			pcTmp.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "natural_sciences", CountryISO3: "USA"}}
			pcTmp.Degrees = []string{modern.DegreeBachelors}
			_ = kernel.SetComponent(actorV90, eng.Components, modern.CompPerson, pcTmp)
			grantedTemp = true
		}
		for _, sp := range fac.Specializations {
			raw, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
				Kind:             "degree",
				DegreeTier:       tier,
				MajorID:          fac.ID,
				SpecializationID: sp.ID,
			})
			prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: raw})
			if !prev.Valid {
				t.Fatalf("expected valid enrollment preview for faculty=%s spec=%s tier=%s, got err=%q", fac.ID, sp.ID, tier, prev.ErrorText)
			}
		}
		if grantedTemp {
			pcTmp, _, _ := kernel.GetComponent[modern.PersonComponent](actorV90, eng.Components, modern.CompPerson)
			pcTmp.EarnedDegrees = nil
			pcTmp.Degrees = nil
			_ = kernel.SetComponent(actorV90, eng.Components, modern.CompPerson, pcTmp)
		}
	}

	// Enroll in an expanded faculty + specialization (architecture_design / urban_planning) and verify Chronicle + CharacterView.
	rawEnr, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind:             "degree",
		DegreeTier:       modern.DegreeBachelors,
		MajorID:          "architecture_design",
		SpecializationID: "urban_planning",
	})
	enrolled := false
	for attempt := 0; attempt < 20; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawEnr}); err != nil {
			t.Fatalf("apply enroll architecture_design: %v", err)
		}
		if eng.QueryCharacter("en").EnrolledDegree == modern.DegreeBachelors {
			enrolled = true
			break
		}
	}
	if !enrolled {
		t.Fatal("expected enrollment into architecture_design / urban_planning to succeed")
	}
	chEN := eng.QueryCharacter("en")
	chRU := eng.QueryCharacter("ru")
	if chEN.EnrolledMajorText == "" || chEN.EnrolledSpecText == "" || chRU.EnrolledMajorText == "" || chRU.EnrolledSpecText == "" {
		t.Fatalf("expected enrolled faculty & specialization labels in EN/RU: en=(%q,%q) ru=(%q,%q)",
			chEN.EnrolledMajorText, chEN.EnrolledSpecText, chRU.EnrolledMajorText, chRU.EnrolledSpecText)
	}
	foundAdmitChron := false
	for _, c := range eng.State.Chronicle {
		if c.Text.Key == "modern.chron.enrolled_university" {
			foundAdmitChron = true
			break
		}
	}
	if !foundAdmitChron {
		t.Fatal("expected modern.chron.enrolled_university chronicle entry upon admission")
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check: %v", err)
	}
}

func TestV090SixExpandedSafetyCriticalLicensesAndJobGating(t *testing.T) {
	t.Parallel()

	cases := []struct {
		licID       string
		credTag     string
		reqDegree   string
		reqMajor    string
		gatedCareer string
	}{
		{"allied_health_license", "allied_health_licensed", modern.DegreeBachelors, "pharmacy_nursing", "licensed_pharmacist"},
		{"architect_license", "licensed_architect", modern.DegreeBachelors, "architecture_design", "licensed_architect"},
		{"clinical_psych_license", "clinical_psych_licensed", modern.DegreeMasters, "psychology_social", "clinical_psychologist"},
		{"teaching_license", "teaching_licensed", modern.DegreeBachelors, "education_pedagogy", "school_teacher"},
		{"vet_board_license", "vet_licensed", modern.DegreeProfessional, "agri_biotech_vet", "veterinarian"},
		{"atpl_pilot_license", "atpl_pilot", modern.DegreeVocational, "aviation_maritime", "commercial_first_officer"},
		{"pe_engineering_license", "licensed_engineer", modern.DegreeBachelors, "civil_mech_eng", "structural_engineer"},
	}

	for idx, tc := range cases {
		eng, err := sim.NewPlayableModernEngine(uint64(9100+idx), kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:              modern.LaunchModeCustomBirth,
			StartingAge:       25,
			CountryISO3:       "USA",
			CityDefID:         "modern:city:nyc",
			StartingCashUSD:   30_000_000,
			StartingEducation: 90,
		})
		if err != nil {
			t.Fatalf("%s: NewPlayableModernEngine: %v", tc.licID, err)
		}
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)

		// 1. Blocked before holding required degree/major.
		rawLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: tc.licID})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic}); prev.Valid {
			t.Fatalf("%s: expected license blocked before degree/major", tc.licID)
		}

		// Grant required degree + major.
		grantDegreeForTest(eng, tc.reqDegree, tc.reqMajor, "USA")

		// Special ATPL medical checks: Health < 65 AND CongLame both block atpl_pilot_license!
		if tc.licID == "atpl_pilot_license" {
			actor.BaseStats["core:stat:health"] = 60
			prevLowHP := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic})
			if prevLowHP.Valid {
				t.Fatal("expected atpl_pilot_license blocked when Health < 65")
			}
			actor.BaseStats["core:stat:health"] = 85

			pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			pc.CongenitalTraits = append(pc.CongenitalTraits, modern.CongLame)
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			if prevLame := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic}); prevLame.Valid {
				t.Fatal("expected atpl_pilot_license blocked when CongLame is set")
			}
			pc.CongenitalTraits = nil
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		}

		// 2. Career role is blocked BEFORE passing license exam.
		rawJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: tc.gatedCareer, RemoteTier: modern.RemoteOnsite})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob}); prev.Valid {
			t.Fatalf("%s: expected career %q blocked before license", tc.licID, tc.gatedCareer)
		}

		// 3. Pass stochastic licensing exam (stepping cooldown if failed).
		passed := false
		for attempt := 0; attempt < 25; attempt++ {
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic}); err != nil {
				t.Fatalf("%s: apply buy_item: %v", tc.licID, err)
			}
			tags := modern.ActiveCredTags(ws, eng.Components, eng.Bundle, actor, "USA")
			if containsStr(tags, tc.credTag) {
				passed = true
				break
			}
			// Advance 3 ticks to clear retake cooldown.
			for k := 0; k < 3; k++ {
				resolveAllInterrupts(eng)
				_, _ = eng.StepOneTick()
			}
		}
		if !passed {
			t.Fatalf("%s: expected licensing exam to pass within 25 attempts", tc.licID)
		}

		// 4. Career role is now UNLOCKED in USA!
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob}); !prev.Valid {
			t.Fatalf("%s: expected career %q unlocked after earning %s, got err=%q", tc.licID, tc.gatedCareer, tc.credTag, prev.ErrorText)
		}

		// 5. Relocate to Berlin (DEU) -> USA license no longer active in DEU until 35% recertification!
		var berlinID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			if ws.Entities.Get(cid).DefID == "modern:city:berlin" {
				berlinID = cid
				break
			}
		}
		grantTestWorkVisas(t, eng, "DEU")
		rawReloc, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: berlinID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawReloc}); err != nil {
			t.Fatalf("%s: relocate to berlin: %v", tc.licID, err)
		}
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob}); prev.Valid {
			t.Fatalf("%s: expected USA license inactive in DEU before recertification", tc.licID)
		}
		recertPassed := false
		for attempt := 0; attempt < 25; attempt++ {
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic}); err != nil {
				t.Fatalf("%s: recertify in DEU: %v", tc.licID, err)
			}
			tags := modern.ActiveCredTags(ws, eng.Components, eng.Bundle, actor, "DEU")
			if containsStr(tags, tc.credTag) {
				recertPassed = true
				break
			}
			for k := 0; k < 3; k++ {
				resolveAllInterrupts(eng)
				_, _ = eng.StepOneTick()
			}
		}
		if !recertPassed {
			t.Fatalf("%s: expected DEU recertification to pass within 25 attempts", tc.licID)
		}
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob}); !prev.Valid {
			t.Fatalf("%s: expected career %q unlocked in DEU after recertification, got err=%q", tc.licID, tc.gatedCareer, prev.ErrorText)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("%s: conservation failed: %v", tc.licID, err)
		}
	}
}

func TestV090FacultySynergiesBusinessPolicyPedagogyHumanities(t *testing.T) {
	t.Parallel()

	// 1. business_management (+10% start_business odds) & public_policy_diplomacy (+15% lobby_policy odds).
	engBase, err := sim.NewPlayableModernEngine(9201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 24, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 30_000_000, StartingEducation: 70,
	})
	if err != nil {
		t.Fatalf("engBase: %v", err)
	}
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "consumer", SeedCapital: 2_500_000})
	rawLobby, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: sim.LobbyTargetTaxRelief})

	prevBizBefore := engBase.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	prevLobbyBefore := engBase.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: rawLobby})
	if !prevBizBefore.Valid || !prevLobbyBefore.Valid {
		t.Fatalf("expected base previews valid: biz=%q lobby=%q", prevBizBefore.ErrorText, prevLobbyBefore.ErrorText)
	}

	grantDegreeForTest(engBase, modern.DegreeBachelors, "business_management", "USA")
	grantDegreeForTest(engBase, modern.DegreeBachelors, "public_policy_diplomacy", "USA")

	prevBizAfter := engBase.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	prevLobbyAfter := engBase.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: rawLobby})
	if prevBizAfter.Odds.FinalOdds <= prevBizBefore.Odds.FinalOdds+0.05 {
		t.Fatalf("expected business_management +10%% start_business synergy: before=%v after=%v", prevBizBefore.Odds.FinalOdds, prevBizAfter.Odds.FinalOdds)
	}
	if prevLobbyAfter.Odds.FinalOdds <= prevLobbyBefore.Odds.FinalOdds+0.10 {
		t.Fatalf("expected public_policy_diplomacy +15%% lobbying synergy: before=%v after=%v", prevLobbyBefore.Odds.FinalOdds, prevLobbyAfter.Odds.FinalOdds)
	}

	// 2. education_pedagogy child tutoring bonus (+10% monthly child edu gain).
	runChildEdu := func(withPedagogy bool) float64 {
		eng, err := sim.NewPlayableModernEngine(9202, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
			StartingCashUSD: 20_000_000, StartingEducation: 75,
		})
		if err != nil {
			t.Fatalf("runChildEdu: %v", err)
		}
		if withPedagogy {
			grantDegreeForTest(eng, modern.DegreeBachelors, "education_pedagogy", "USA")
		}
		_ = marryEligiblePartnerForTest(t, eng)
		childID := deliverChildForTest(t, eng)
		childEnt := eng.State.Entities.Get(childID)
		chPC, _, _ := kernel.GetComponent[modern.PersonComponent](childEnt, eng.Components, modern.CompPerson)
		chPC.AgeYears = 10
		chPC.BirthTick = eng.State.Clock.Tick - 120
		chPC.SchoolStatus = modern.SchoolStatusEnrolled
		_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, chPC)
		childEnt.BaseStats["core:stat:education"] = 20

		for i := 0; i < 6; i++ {
			resolveAllInterrupts(eng)
			if _, err := eng.StepOneTick(); err != nil {
				t.Fatalf("child step %d: %v", i, err)
			}
		}
		return childEnt.BaseStats["core:stat:education"]
	}
	eduNoPed := runChildEdu(false)
	eduWithPed := runChildEdu(true)
	if eduWithPed <= eduNoPed {
		t.Fatalf("expected education_pedagogy parent to boost child edu gain: without=%v with=%v", eduNoPed, eduWithPed)
	}

	// 3. humanities_languages (+12% expat/cultural opportunity payouts & stats).
	runExpat := func(withHumanities bool) (kernel.Amount, float64) {
		eng, err := sim.NewPlayableModernEngine(9203, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, StartingAge: 25, CountryISO3: "USA", CityDefID: "modern:city:nyc",
			StartingCashUSD: 5_000_000, StartingEducation: 65,
		})
		if err != nil {
			t.Fatalf("runExpat: %v", err)
		}
		if withHumanities {
			grantDegreeForTest(eng, modern.DegreeBachelors, "humanities_languages", "USA")
		}
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		balBefore := eng.State.Ledger.Balance(actor.ID, "usd")
		repBefore := actor.BaseStats["core:stat:reputation"]
		eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
			ID: "opp_hum_expat", Kind: "expat_posting", Category: modern.OppCatLife, Tier: modern.OppTierDream,
			Title:    kernel.NewTextRef("modern.opp.expat_posting.title", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
			Detail:   kernel.NewTextRef("modern.opp.expat_posting.detail", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
			TargetID: pc.ResidenceCityID, Resource: "usd", Price: 0, CreatedAt: 0, ExpiresAt: 6,
		})
		mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "opp_hum_expat", ChoiceID: "full"})
		return eng.State.Ledger.Balance(actor.ID, "usd") - balBefore, actor.BaseStats["core:stat:reputation"] - repBefore
	}
	cashBase, repBase := runExpat(false)
	cashHum, repHum := runExpat(true)
	if cashHum <= cashBase || repHum <= repBase {
		t.Fatalf("expected humanities_languages +12%% expat synergy: cash (%d -> %d) rep (%.2f -> %.2f)", cashBase, cashHum, repBase, repHum)
	}
}

func TestV090AcademicPublishingPatentsIPRoyaltiesAndDeepTechSpinout(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(9301, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   40_000_000,
		StartingEducation: 92,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. Validation gates before holding graduate degree / publications.
	rawPub, _ := sim.MarshalPayload(sim.PublishPaperPayload{})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPublishPaper, Payload: rawPub}); prev.Valid {
		t.Fatal("expected publish_paper blocked without Master's/PhD/Science role")
	}
	rawPat, _ := sim.MarshalPayload(sim.FilePatentPayload{SectorID: "tech"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFilePatent, Payload: rawPat}); prev.Valid {
		t.Fatal("expected file_patent blocked without publications/PhD/Rung3+ STEM")
	}
	rawSpin, _ := sim.MarshalPayload(sim.SpinoutDeepTechPayload{})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSpinoutDeepTech, Payload: rawSpin}); prev.Valid {
		t.Fatal("expected spinout_deep_tech blocked without granted patent")
	}

	// Grant PhD in cs_ict / ai_data.
	grantDegreeForTest(eng, modern.DegreePhD, "cs_ict", "USA")

	// Advance 1 tick so clock > 0 and verify read-only Preview parity on publish_paper.
	resolveAllInterrupts(eng)
	_, _ = eng.StepOneTick()
	snapBefore, _ := eng.EncodeSnapshot()
	prevPubEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPublishPaper, Payload: rawPub})
	prevPubRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdPublishPaper, Payload: rawPub})
	snapAfter, _ := eng.EncodeSnapshot()
	if !prevPubEN.Valid || !prevPubRU.Valid || !bytes.Equal(snapBefore, snapAfter) {
		t.Fatalf("publish_paper preview invalid or mutated state: en=%v ru=%v", prevPubEN.Valid, prevPubRU.Valid)
	}

	// Publish a peer-reviewed paper (stepping 12m cooldown if rejected).
	published := false
	for attempt := 0; attempt < 15; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPublishPaper, Payload: rawPub}); err != nil {
			t.Fatalf("apply publish_paper: %v", err)
		}
		if eng.QueryCharacter("en").PublicationsCount >= 1 {
			published = true
			break
		}
		for k := 0; k < 12; k++ {
			resolveAllInterrupts(eng)
			_, _ = eng.StepOneTick()
		}
	}
	if !published {
		t.Fatal("expected at least 1 paper published within 15 attempts")
	}
	// Immediate second publish must be blocked by 12m cooldown.
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPublishPaper, Payload: rawPub}); prev.Valid {
		t.Fatal("expected 12m publish_paper cooldown active immediately after publishing")
	}

	// 2. Activate a booming TechWave in "tech" sector and verify odds boost on file_patent!
	prevPatNoWave := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFilePatent, Payload: rawPat})
	if !prevPatNoWave.Valid || prevPatNoWave.Odds == nil {
		t.Fatalf("expected file_patent preview valid, got err=%q", prevPatNoWave.ErrorText)
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		pEnt := ws.Entities.Get(pid)
		if pEnt != nil && pEnt.DefID == techwaves.PoolDefID {
			tw, ok, _ := kernel.GetComponent[modern.TechWavesComponent](pEnt, eng.Components, modern.CompTechWaves)
			if ok {
				for i := range tw.Waves {
					if tw.Waves[i].BoostSectorID == "tech" {
						tw.Waves[i].Phase = modern.WavePhaseBoom
						tw.Waves[i].Maturity = 0.65
					}
				}
				_ = kernel.SetComponent(pEnt, eng.Components, modern.CompTechWaves, tw)
			}
		}
	}
	prevPatBoom := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFilePatent, Payload: rawPat})
	if prevPatBoom.Odds.FinalOdds <= prevPatNoWave.Odds.FinalOdds {
		t.Fatalf("expected booming TechWave to boost file_patent odds: before=%v boom=%v", prevPatNoWave.Odds.FinalOdds, prevPatBoom.Odds.FinalOdds)
	}

	// File patent until granted (stepping 24m cooldown if rejected).
	granted := false
	for attempt := 0; attempt < 15; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdFilePatent, Payload: rawPat}); err != nil {
			t.Fatalf("apply file_patent: %v", err)
		}
		if eng.QueryCharacter("en").PatentsCount >= 1 {
			granted = true
			break
		}
		for k := 0; k < 24; k++ {
			resolveAllInterrupts(eng)
			_, _ = eng.StepOneTick()
		}
	}
	if !granted {
		t.Fatal("expected patent granted within 15 attempts")
	}
	// Immediate second filing blocked by 24m cooldown.
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFilePatent, Payload: rawPat}); prev.Valid {
		t.Fatal("expected 24m file_patent cooldown active immediately after filing")
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pat := pc.Patents[0]
	if pat.RoyaltyContractID == 0 || pat.TechWaveID == "" {
		t.Fatalf("expected granted patent with RoyaltyContractID & TechWaveID, got %+v", pat)
	}
	cRoy := ws.Contracts.Get(pat.RoyaltyContractID)
	if cRoy == nil || cRoy.Kind != "ip_royalty" || cRoy.Direction != kernel.DirectionInflow || cRoy.Amount <= 0 {
		t.Fatalf("unexpected ip_royalty contract: %+v", cRoy)
	}
	term := cRoy.ExpiresAt - cRoy.CreatedAt
	if term < 60 || term > 120 {
		t.Fatalf("expected ip_royalty term in [60, 120] months, got %d", term)
	}

	// Step 2 months and verify "ip:royalty" ledger entries are recorded & SFC conserved!
	for i := 0; i < 2; i++ {
		resolveAllInterrupts(eng)
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("royalty step %d: %v", i, err)
		}
	}
	foundRoyaltyReason := false
	for _, entry := range ws.Ledger.RecentEntries() {
		if entry.Category == "ip:royalty" && entry.To == actor.ID && entry.Amount == cRoy.Amount {
			foundRoyaltyReason = true
			break
		}
	}
	if !foundRoyaltyReason {
		t.Fatal("expected accounting tick to pay passive ip_royalty with ledger reason 'ip:royalty'")
	}

	// Verify QueryCharacter and ExportDossierMarkdown expose Publications, Patents & IP Royalties in EN & RU.
	chView := eng.QueryCharacter("en")
	if chView.PublicationsCount < 1 || chView.PatentsCount < 1 || chView.MonthlyRoyaltyLocal != cRoy.Amount || chView.UnlaunchedPatentID != pat.ID {
		t.Fatalf("unexpected CharacterView research fields: %+v", chView)
	}
	dosEN, err := eng.ExportDossierMarkdown("en")
	if err != nil || !strings.Contains(dosEN, "Research & IP:") || !strings.Contains(dosEN, "IP royalties") {
		t.Fatalf("expected EN dossier to include Research & IP summary, err=%v", err)
	}
	dosRU, err := eng.ExportDossierMarkdown("ru")
	if err != nil || !strings.Contains(dosRU, "Наука и патенты:") || !strings.Contains(dosRU, "роялти") {
		t.Fatalf("expected RU dossier to include Research & IP summary, err=%v", err)
	}

	// 3. SpinoutDeepTech: verify 0.65x seed discount, +12% odds factor, 1.35 productivity, SpinoutLaunched=true!
	rawSpinPat, _ := sim.MarshalPayload(sim.SpinoutDeepTechPayload{PatentID: pat.ID})
	prevSpin := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSpinoutDeepTech, Payload: rawSpinPat})
	if !prevSpin.Valid || prevSpin.Odds == nil {
		t.Fatalf("expected spinout_deep_tech preview valid, got err=%q", prevSpin.ErrorText)
	}
	hasDeepTechFactor := false
	for _, f := range prevSpin.Odds.Factors {
		if f.Source.Key == "modern.odds.deep_tech_patent" && f.Delta >= 0.119 {
			hasDeepTechFactor = true
			break
		}
	}
	if !hasDeepTechFactor {
		t.Fatalf("expected +12%% modern.odds.deep_tech_patent odds factor, got %+v", prevSpin.Odds.Factors)
	}
	launched := false
	for attempt := 0; attempt < 15; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSpinoutDeepTech, Payload: rawSpinPat}); err != nil {
			t.Fatalf("apply spinout_deep_tech: %v", err)
		}
		bizList := eng.QueryBusinesses("en")
		if len(bizList) > 0 {
			if bizList[0].Productivity < 1.34 {
				t.Fatalf("expected deep-tech spinout Productivity=1.35, got %v", bizList[0].Productivity)
			}
			launched = true
			break
		}
	}
	if !launched {
		t.Fatal("expected deep-tech spinout to succeed within 15 attempts")
	}
	// Second spinout on the same patent must be rejected!
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSpinoutDeepTech, Payload: rawSpinPat}); prev.Valid {
		t.Fatal("expected second spinout on already-commercialized patent to be blocked")
	}

	// Verify bilingual error localization strings for all new v0.9.0 errors.
	for _, rawErr := range []string{
		"requires a living spouse or partner",
		"academic publishing requires a Master's",
		"publish paper cooldown active (5 months left)",
		"patent filing requires at least 1 publication",
		"patent filing cooldown active (12 months left)",
		"no eligible granted patent available",
		"already launched a spinout",
		"requires health >= 65",
	} {
		enMsg := eng.FormatCommandErrorText("en", rawErr)
		ruMsg := eng.FormatCommandErrorText("ru", rawErr)
		if enMsg == "" || ruMsg == "" || strings.Contains(ruMsg, "Действие сейчас недоступно:") {
			t.Fatalf("missing localized translation for %q: en=%q ru=%q", rawErr, enMsg, ruMsg)
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("final conservation check: %v", err)
	}
}

func TestV090PlaytestFixesScholarshipVoucherSpecLabelsAndSpouseGate(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(9401, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       19,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   50_000, // low cash ($500) to prove 100% scholarship voucher works with zero tuition!
		StartingEducation: 78,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// 1. Playtest Fix 1: uni_scholarship awards 100% voucher instead of silent faculty-less enrollment!
	ws.Opportunities = append(ws.Opportunities, kernel.Opportunity{
		ID: "opp_v090_schol", Kind: "uni_scholarship", Category: modern.OppCatUniversity, Tier: modern.OppTierStretch,
		Title:    kernel.NewTextRef("modern.opp.uni_scholarship.title", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
		Detail:   kernel.NewTextRef("modern.opp.uni_scholarship.detail", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
		TargetID: pc.ResidenceCityID, Resource: "usd", Price: 0, CreatedAt: 0, ExpiresAt: 6,
	})
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "opp_v090_schol", ChoiceID: "full"})

	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.EnrolledDegree != "" {
		t.Fatalf("expected uni_scholarship NOT to silently enroll without faculty, got EnrolledDegree=%q", pc.EnrolledDegree)
	}
	if pc.ScholarshipVoucherPct != 1.0 || pc.ScholarshipVoucherExpires != 24 {
		t.Fatalf("expected 100%% scholarship voucher expiring at tick 24, got pct=%v exp=%d", pc.ScholarshipVoucherPct, pc.ScholarshipVoucherExpires)
	}
	catEN := eng.QueryEducationCatalog("en")
	if !catEN.HasScholarshipVoucher {
		t.Fatal("expected EducationCatalog.HasScholarshipVoucher=true")
	}
	for _, d := range catEN.Degrees {
		if d.Tier == modern.DegreeBachelors && d.EstTuitionLocal != 0 {
			t.Fatalf("expected $0 tuition with 100%% voucher, got %d", d.EstTuitionLocal)
		}
	}

	// Enroll via [U] into cs_ict / ai_data with $0 tuition and verify +15% modern.odds.scholarship factor & voucher consumption!
	rawEnr, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", SpecializationID: "ai_data",
	})
	prevEnr := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawEnr})
	if !prevEnr.Valid || prevEnr.Odds == nil {
		t.Fatalf("expected voucher-backed enrollment valid with $500 cash, got err=%q", prevEnr.ErrorText)
	}
	foundScholOdds := false
	for _, f := range prevEnr.Odds.Factors {
		if f.Source.Key == "modern.odds.scholarship" && f.Delta >= 0.149 {
			foundScholOdds = true
			break
		}
	}
	if !foundScholOdds {
		t.Fatalf("expected +15%% modern.odds.scholarship factor, got %+v", prevEnr.Odds.Factors)
	}
	for attempt := 0; attempt < 15; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawEnr}); err != nil {
			t.Fatalf("apply voucher enroll: %v", err)
		}
		if eng.QueryCharacter("en").EnrolledDegree == modern.DegreeBachelors {
			break
		}
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.ScholarshipVoucherPct != 0 {
		t.Fatalf("expected voucher consumed upon admission, got pct=%v", pc.ScholarshipVoucherPct)
	}

	// Accepting a second uni_scholarship while ALREADY enrolled grants a cash stipend instead!
	cashBefore := ws.Ledger.Balance(actor.ID, "usd")
	ws.Opportunities = append(ws.Opportunities, kernel.Opportunity{
		ID: "opp_v090_stipend", Kind: "uni_scholarship", Category: modern.OppCatUniversity, Tier: modern.OppTierStretch,
		Title:    kernel.NewTextRef("modern.opp.uni_scholarship.title", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
		Detail:   kernel.NewTextRef("modern.opp.uni_scholarship.detail", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
		TargetID: pc.ResidenceCityID, Resource: "usd", Price: 0, CreatedAt: 0, ExpiresAt: 6,
	})
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "opp_v090_stipend", ChoiceID: "full"})
	if ws.Ledger.Balance(actor.ID, "usd") <= cashBefore {
		t.Fatal("expected uni_scholarship while already enrolled to grant a cash living/research stipend")
	}

	// 2. Playtest Fix 2: FormatEarnedDegreeLabel includes both Faculty & Specialization in EN and RU!
	deg := modern.EarnedDegree{Tier: modern.DegreeBachelors, MajorID: "cs_ict", SpecializationID: "ai_data", CountryISO3: "USA"}
	lblEN := eng.FormatEarnedDegreeLabel("en", deg, false)
	lblRU := eng.FormatEarnedDegreeLabel("ru", deg, false)
	if !strings.Contains(lblEN, "AI") || !strings.Contains(lblRU, "ИИ") {
		t.Fatalf("expected specialization in FormatEarnedDegreeLabel: en=%q ru=%q", lblEN, lblRU)
	}

	// 3. Playtest Fix 3: Single actor and widowed actor cannot call CmdHaveChild; married fertile actor with living spouse can start TTC!
	pcA, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcA.BiologicalSex = modern.BioSexFemale
	pcA.GenderIdentity = modern.GenderWoman
	pcA.RomanticOrientation = modern.OrientHetero
	pcA.TransitionState = modern.TransitionNone
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcA)
	rawChild, _ := sim.MarshalPayload(sim.HaveChildPayload{})
	prevSingleEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHaveChild, Payload: rawChild})
	prevSingleRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdHaveChild, Payload: rawChild})
	if prevSingleEN.Valid || !strings.Contains(prevSingleEN.ErrorText, "spouse") || !strings.Contains(prevSingleRU.ErrorText, "супруг") {
		t.Fatalf("expected single CmdHaveChild rejected with bilingual error: en=%q ru=%q", prevSingleEN.ErrorText, prevSingleRU.ErrorText)
	}
	_ = marryEligiblePartnerForTest(t, eng)
	if prevMarried := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHaveChild, Payload: rawChild}); !prevMarried.Valid {
		t.Fatalf("expected married CmdHaveChild valid, got err=%q", prevMarried.ErrorText)
	}
	// If spouse dies, CmdHaveChild must be rejected again!
	spEdge := ws.Graph.Outgoing(actor.ID, kernel.RelSpouse)[0]
	spEnt := ws.Entities.Get(spEdge.OtherEnd(actor.ID))
	spEnt.Alive = false
	if prevWidowed := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHaveChild, Payload: rawChild}); prevWidowed.Valid {
		t.Fatal("expected CmdHaveChild rejected when spouse is deceased")
	}
	spEnt.Alive = true
	mustApply(t, eng, sim.CmdHaveChild, sim.HaveChildPayload{})
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check: %v", err)
	}
}

func containsStr(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

func resolveAllInterrupts(eng *sim.Engine) {
	for len(eng.State.PendingInterrupts) > 0 {
		intr := eng.State.PendingInterrupts[0]
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
			InterruptID: intr.ID,
			ChoiceID:    intr.Choices[0].ID,
		})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
	}
}
