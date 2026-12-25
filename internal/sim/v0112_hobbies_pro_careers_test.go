package sim_test

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func v0112CheckPreviewParityAndApply(t *testing.T, eng *sim.Engine, cmdType string, payload any) sim.ActionPlan {
	t.Helper()
	var raw []byte
	if payload != nil {
		var err error
		raw, err = sim.MarshalPayload(payload)
		if err != nil {
			t.Fatalf("MarshalPayload(%s): %v", cmdType, err)
		}
	}
	env := kernel.CommandEnvelope{Type: cmdType, Payload: raw}
	snapBefore, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot before %s: %v", cmdType, err)
	}
	prev := eng.Preview("en", env)
	snapAfter, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot after %s: %v", cmdType, err)
	}
	if !bytes.Equal(snapBefore, snapAfter) {
		t.Fatalf("Preview(%s) mutated world state or RNG", cmdType)
	}
	if !prev.Valid {
		t.Fatalf("Preview(%s) invalid: %s", cmdType, prev.ErrorText)
	}
	plan, err := eng.Apply(env)
	if err != nil {
		t.Fatalf("Apply(%s): %v", cmdType, err)
	}
	return plan
}

func v0112StepTicks(t *testing.T, eng *sim.Engine, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			rawCh, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
				InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID,
			})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawCh})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			rawCh, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
				InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID,
			})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawCh})
		}
	}
}

func TestV0112HobbyCommandsPlanParityCooldownsAndGates(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(11201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       20,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000,
		StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Negative / edge gates before owning hobbies.
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdUpgradeHobbyTier}); prev.Valid {
		t.Fatal("expected upgrade without active hobby rejected")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDropHobby}); prev.Valid {
		t.Fatal("expected drop without active hobby rejected")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPublishWork}); prev.Valid {
		t.Fatal("expected publish without arts hobby rejected")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCompetition}); prev.Valid {
		t.Fatal("expected compete without skilled hobby rejected")
	}
	rawUnknown, _ := sim.MarshalPayload(sim.StartHobbyPayload{Discipline: "curling"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartHobby, Payload: rawUnknown}); prev.Valid {
		t.Fatal("expected unknown hobby discipline rejected")
	}

	// 1. Adult Coding blocked without laptop; allowed after buying used_laptop.
	rawCode, _ := sim.MarshalPayload(sim.StartHobbyPayload{Discipline: modern.HobbyCoding})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartHobby, Payload: rawCode}); prev.Valid {
		t.Fatal("expected adult coding without laptop to fail preview")
	}
	v0112CheckPreviewParityAndApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "used_laptop"})

	// 2. Start basketball (respecting 3m hobby cooldown afterward even on tick 0).
	v0112CheckPreviewParityAndApply(t, eng, sim.CmdStartHobby, sim.StartHobbyPayload{Discipline: modern.HobbyBasketball})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartHobby, Payload: rawCode}); err == nil {
		t.Fatal("expected 3m hobby cooldown to block immediate second start_hobby")
	}

	// Step 3 months to clear cooldown; test already-active guard and start Coding (2nd active slot).
	v0112StepTicks(t, eng, 3)
	rawBball, _ := sim.MarshalPayload(sim.StartHobbyPayload{Discipline: modern.HobbyBasketball})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartHobby, Payload: rawBball}); prev.Valid {
		t.Fatal("expected already-active hobby rejected")
	}
	v0112CheckPreviewParityAndApply(t, eng, sim.CmdStartHobby, sim.StartHobbyPayload{Discipline: modern.HobbyCoding})

	// Step 3 months: v2.11.0 N1 soft-cap allows starting 3rd hobby (Writing) with rank-indexed BW + skill DR.
	v0112StepTicks(t, eng, 3)
	rawWrite, _ := sim.MarshalPayload(sim.StartHobbyPayload{Discipline: modern.HobbyWriting})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartHobby, Payload: rawWrite}); !prev.Valid {
		t.Fatalf("expected 3rd active hobby allowed under v2.11.0 soft-caps, got %+v", prev)
	}

	// 3. CmdDropHobby (0m cooldown) with explicit and empty discipline; preserve archived skill/peak.
	v0112CheckPreviewParityAndApply(t, eng, sim.CmdDropHobby, sim.DropHobbyPayload{Discipline: modern.HobbyBasketball})
	v0112CheckPreviewParityAndApply(t, eng, sim.CmdStartHobby, sim.StartHobbyPayload{Discipline: modern.HobbyWriting})

	// Test upgrade blocked by cooldown first, then advance 3 ticks and test skill gate & auto-select.
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdUpgradeHobbyTier}); prev.Valid {
		t.Fatal("expected upgrade blocked immediately after start_hobby cooldown")
	}
	v0112StepTicks(t, eng, 3)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdUpgradeHobbyTier, Payload: rawWrite}); prev.Valid {
		t.Fatal("expected upgrade blocked below skill 25")
	}

	// Seed high Writing skill -> auto-select upgrade casual -> competitive -> elite + hit max tier block.
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, eng.Components, modern.CompHobbies)
	for i := range hob.Hobbies {
		if hob.Hobbies[i].Discipline == modern.HobbyWriting {
			hob.Hobbies[i].Skill = 82
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, hob)

	v0112CheckPreviewParityAndApply(t, eng, sim.CmdUpgradeHobbyTier, nil)
	v0112StepTicks(t, eng, 3)
	v0112CheckPreviewParityAndApply(t, eng, sim.CmdUpgradeHobbyTier, sim.UpgradeHobbyTierPayload{Discipline: modern.HobbyWriting})
	v0112StepTicks(t, eng, 3)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdUpgradeHobbyTier, Payload: rawWrite}); prev.Valid {
		t.Fatal("expected already-elite hobby rejected")
	}

	// Publish & Compete (auto-select & explicit + cooldown + multiple outcome rolls across ticks).
	v0112CheckPreviewParityAndApply(t, eng, sim.CmdPublishWork, nil)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPublishWork}); prev.Valid {
		t.Fatal("expected publish_work 6m cooldown to reject immediate second attempt")
	}
	v0112CheckPreviewParityAndApply(t, eng, sim.CmdEnterCompetition, nil)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCompetition}); prev.Valid {
		t.Fatal("expected enter_competition 6m cooldown to reject immediate second attempt")
	}

	// Drop without discipline (auto-select first active hobby) then resume Writing after 6m and re-publish/compete.
	v0112StepTicks(t, eng, 6)
	v0112CheckPreviewParityAndApply(t, eng, sim.CmdPublishWork, sim.PublishWorkPayload{Discipline: modern.HobbyWriting})
	v0112CheckPreviewParityAndApply(t, eng, sim.CmdEnterCompetition, sim.EnterCompetitionPayload{Discipline: modern.HobbyWriting})
	v0112CheckPreviewParityAndApply(t, eng, sim.CmdDropHobby, nil)

	// 4. Verify age-locked and incarcerated guards on start/upgrade/publish/compete.
	pcAct, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcAct.AgeYears = 5
	pcAct.CommandCooldowns = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAct)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartHobby, Payload: rawBball}); prev.Valid {
		t.Fatal("expected age 5 start_hobby rejected")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPublishWork}); prev.Valid {
		t.Fatal("expected age < 16 publish_work rejected")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCompetition}); prev.Valid {
		t.Fatal("expected age < 10 enter_competition rejected")
	}
	pcAct.AgeYears = 21
	pcAct.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAct)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartHobby, Payload: rawBball}); prev.Valid {
		t.Fatal("expected incarcerated start_hobby rejected")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPublishWork}); prev.Valid {
		t.Fatal("expected incarcerated publish_work rejected")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCompetition}); prev.Valid {
		t.Fatal("expected incarcerated enter_competition rejected")
	}
	pcAct.LegalStatus = modern.LegalStatusClean
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAct)

	// 5. Verify QueryDesk, QueryCharacter, QueryActionsHub in EN & RU.
	for _, lang := range []string{"en", "ru"} {
		desk := eng.QueryDesk(lang, 0)
		ch := eng.QueryCharacter(lang)
		if len(desk.Hobbies.Active) != 1 || len(desk.Hobbies.Archived) != 2 {
			t.Fatalf("[%s] expected 1 active / 2 archived hobbies, got %d / %d", lang, len(desk.Hobbies.Active), len(desk.Hobbies.Archived))
		}
		if ch.Hobbies.PublishedWorks != 2 {
			t.Fatalf("[%s] expected PublishedWorks=2, got %d", lang, ch.Hobbies.PublishedWorks)
		}
		if desk.Hobbies.Active[0].DisciplineText == "" || strings.Contains(desk.Hobbies.Active[0].DisciplineText, "modern.") {
			t.Fatalf("[%s] untranslated discipline text: %q", lang, desk.Hobbies.Active[0].DisciplineText)
		}
		hub := eng.QueryActionsHub(lang, sim.ActionHubContext{})
		var foundPublish bool
		for _, cat := range hub.Categories {
			if cat.ID == sim.ActionCatWellness {
				for _, act := range cat.Actions {
					if act.ID == "wellness:hobby_publish" {
						foundPublish = true
						if act.Status != wire.ActionStatusCooldown {
							t.Fatalf("[%s] expected publish action cooldown status, got %v", lang, act.Status)
						}
					}
				}
			}
		}
		if !foundPublish {
			t.Fatalf("[%s] expected wellness:hobby_publish in Wellness Hub", lang)
		}
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV0112ScholarshipsProAthleteSenescenceCreativeAndChess(t *testing.T) {
	t.Parallel()

	// 1. Athletic Scholarships & Age-17 Pro Athlete Entry + Age-34 Senescence & Mobility Retirement -> Coach.
	eng, err := sim.NewPlayableModernEngine(11202, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       17,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   8_000_000,
		StartingEducation: 70,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{
				Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports,
				Tier: modern.HobbyTierCompetitive, PeakTier: modern.HobbyTierCompetitive,
				Skill: 80, Active: true, BandwidthCost: 12,
			},
			{
				Discipline: modern.HobbySwimming, Domain: modern.HobbyDomainSports,
				Tier: modern.HobbyTierCasual, PeakTier: modern.HobbyTierCasual,
				Skill: 60, Active: false, BandwidthCost: 6,
			},
		},
	})
	opts := eng.QueryDomesticUniOptions("en", modern.DegreeBachelors, "cs_ict", "")
	if len(opts) == 0 || opts[0].TuitionTotalLocal > 0 {
		t.Fatalf("expected 100%% athletic scholarship on Bachelor's from basketball 65+ comp, got %+v", opts)
	}
	if got := modern.HobbyRecordScholarshipFrac(modern.HobbyRecord{Discipline: modern.HobbySwimming, Domain: modern.HobbyDomainSports, Skill: 60}); got != 0.50 {
		t.Fatalf("expected 50%% equivalency scholarship for swimming 60, got %v", got)
	}

	// Age-17 Pro Athlete Rookie application must be valid!
	rawPro, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "pro_athlete_rookie"})
	prevPro := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawPro})
	if !prevPro.Valid {
		t.Fatalf("expected Age-17 athlete with skill 80 to qualify for pro_athlete_rookie, got %q", prevPro.ErrorText)
	}
	// Regular adult office job remains Age-18 locked at Age 17.
	rawOffice, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "it_support_tech"})
	if prevOffice := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawOffice}); prevOffice.Valid {
		t.Fatal("expected non-athlete job at Age 17 to remain blocked")
	}

	// Simulate active Pro Athlete at Age 37 -> physical senescence retirement + Youth Coach unlock.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 37
	pc.BirthTick = ws.Clock.Tick - 37*12
	pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "education_pedagogy", CountryISO3: "USA"}}
	pc.Degrees = []string{modern.DegreeBachelors}
	pc.JobBoardDefIDs = []string{"pro_athlete_rookie", "junior_developer", "world_chess_contender", "youth_coach"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, eng.Components, modern.CompHobbies)
	hob.ProAthletePeakRung = 2
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, hob)

	var healthFirmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm); okF && fc.SectorID == "healthcare" {
			healthFirmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: healthFirmID, CareerDefID: "pro_athlete_starter", SectorID: "healthcare",
		TrackID: "sports", Rung: 2, MonthlySalary: 800_000, Currency: "usd", Performance: 75,
	})
	pcAth, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcAth.AgeYears = 44
	pcAth.BirthTick = ws.Clock.Tick - 44*12
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAth)
	var carAfter modern.CareerComponent
	for step := 0; step < 36; step++ {
		v0112StepTicks(t, eng, 1)
		carAfter, _, _ = kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
		if carAfter.EmployerID == 0 {
			break
		}
	}
	if carAfter.EmployerID != 0 {
		t.Fatalf("expected Age 44+ pro athlete to retire organically via senescence curve, got employer=%d", carAfter.EmployerID)
	}
	rawCoach, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "youth_coach"})
	if prevCoach := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawCoach}); !prevCoach.Valid {
		t.Fatalf("expected retired Pro Starter to qualify for youth_coach, got %q", prevCoach.ErrorText)
	}

	// Verify QueryCharacter displays hobby gate reasons cleanly in both EN and RU.
	for _, lang := range []string{"en", "ru"} {
		chGate := eng.QueryCharacter(lang)
		sawGate := false
		for _, crow := range chGate.Careers {
			if crow.DefID == "world_chess_contender" && crow.GateReason != "" {
				sawGate = true
			}
		}
		if !sawGate {
			t.Fatalf("[%s] expected non-empty GateReason for blocked world_chess_contender", lang)
		}
	}

	// 2. Tech Waiver (it_support_tech + junior_developer), Startup Productivity 1.15, FX Creative Royalty & Chess GM.
	eng2, err := sim.NewPlayableModernEngine(11203, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       24,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   30_000_000,
		StartingEducation: 78,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine 2: %v", err)
	}
	ws2 := eng2.State
	actor2 := ws2.Entities.Get(ws2.ActiveActorID)
	_ = kernel.SetComponent(actor2, eng2.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyCoding, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierCompetitive, Skill: 72, Active: true, BandwidthCost: 12},
			{Discipline: modern.HobbyChess, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierElite, Skill: 88, Active: true, BandwidthCost: 18},
		},
		PublishedWorks:      1,
		CompetitionMedals:   1,
		STEMScholarshipFrac: 1.0,
	})

	for _, jobID := range []string{"it_support_tech", "junior_developer"} {
		rawJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: jobID})
		if prevJob := eng2.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob}); !prevJob.Valid {
			t.Fatalf("expected Tech hobby synergy to waive degree on %s, got %q", jobID, prevJob.ErrorText)
		}
	}
	rawGM, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "chess_grandmaster"})
	if prevGM := eng2.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawGM}); !prevGM.Valid {
		t.Fatalf("expected Chess skill 88 to unlock chess_grandmaster, got %q", prevGM.ErrorText)
	}
	rawWC, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "world_chess_contender"})
	if prevWC := eng2.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawWC}); prevWC.Valid {
		t.Fatal("expected Chess skill 88 to stay blocked from world_chess_contender")
	}

	// Startup odds factors show tech_hobby & chess_master, and successful tech startup gets Productivity == 1.15.
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 2_000_000})
	prevBiz := eng2.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	if !prevBiz.Valid || prevBiz.Odds == nil {
		t.Fatalf("expected valid StartBusiness preview, got %+v", prevBiz)
	}
	hasTechOdds, hasChessOdds := false, false
	for _, f := range prevBiz.Odds.Factors {
		if f.Source.Key == "modern.odds.tech_hobby" && math.Abs(f.Delta-0.12) < 1e-6 {
			hasTechOdds = true
		}
		if f.Source.Key == "modern.odds.chess_master" && math.Abs(f.Delta-0.05) < 1e-6 {
			hasChessOdds = true
		}
	}
	if !hasTechOdds || !hasChessOdds {
		t.Fatalf("expected tech_hobby (+0.12) & chess_master (+0.05) startup odds factors, got %+v", prevBiz.Odds.Factors)
	}
	ws2.RNG = kernel.NewRNG(999991, 999991)
	launchedTechBiz := false
	for attempt := 0; attempt < 6; attempt++ {
		ws2.Clock.Tick += kernel.Tick(attempt)
		planBiz := v0112CheckPreviewParityAndApply(t, eng2, sim.CmdStartBusiness, sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 2_000_000})
		_ = planBiz
		for _, eid := range ws2.Entities.ByKind(kernel.KindBusiness) {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ws2.Entities.Get(eid), eng2.Components, modern.CompFirm); okF && fc.PlayerOwned {
				if math.Abs(fc.Productivity-1.15) > 1e-6 {
					t.Fatalf("expected Tech hobby startup Productivity=1.15, got %v", fc.Productivity)
				}
				launchedTechBiz = true
				break
			}
		}
		if launchedTechBiz {
			break
		}
	}
	if !launchedTechBiz {
		t.Fatal("expected tech startup to launch within 6 attempts with boosted odds")
	}

	// Creative Royalty isolation from IP MonthlyRoyaltyLocal, foreign-currency FX sum, and quarterly 5% decay.
	var hhPool kernel.EntityID
	for _, cid := range ws2.Entities.ByKind(kernel.KindCountry) {
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ws2.Entities.Get(cid), eng2.Components, modern.CompCountry)
		if ok && cc.ISO3 == "USA" {
			hhPool = cc.HouseholdPoolID
			break
		}
	}
	ws2.Contracts.Add(kernel.Contract{
		Kind: "creative_royalty", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential,
		Payer: hhPool, Payee: actor2.ID, Resource: "usd", Amount: 10_000,
		CreatedAt: ws2.Clock.Tick, ExpiresAt: ws2.Clock.Tick + 24, Active: true,
	})
	ws2.Contracts.Add(kernel.Contract{
		Kind: "creative_royalty", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential,
		Payer: hhPool, Payee: actor2.ID, Resource: "eur", Amount: 1_000,
		CreatedAt: ws2.Clock.Tick, ExpiresAt: ws2.Clock.Tick + 24, Active: true,
	})
	ch2 := eng2.QueryCharacter("en")
	if ch2.MonthlyRoyaltyLocal != 0 || ch2.Hobbies.MonthlyCreativeRoyaltyLocal <= 10_000 {
		t.Fatalf("expected multi-currency creative royalty (>10000) isolated from IP MonthlyRoyaltyLocal (%d)", ch2.MonthlyRoyaltyLocal)
	}
	v0112StepTicks(t, eng2, 4)
	ch2After := eng2.QueryCharacter("en")
	if ch2After.Hobbies.MonthlyCreativeRoyaltyLocal >= ch2.Hobbies.MonthlyCreativeRoyaltyLocal {
		t.Fatalf("expected ~5%% quarterly creative royalty decay from %d, got %d", ch2.Hobbies.MonthlyCreativeRoyaltyLocal, ch2After.Hobbies.MonthlyCreativeRoyaltyLocal)
	}
	if err := ws2.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation eng2: %v", err)
	}
}

func TestV0112AutopilotHobbiesDeterminismAndStressBuffer(t *testing.T) {
	t.Parallel()

	runAuto := func() ([]byte, sim.HobbiesSummaryView) {
		eng, err := sim.NewPlayableModernEngine(11299, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:              modern.LaunchModeCustomBirth,
			StartingAge:       14,
			CountryISO3:       "USA",
			CityDefID:         "modern:city:nyc",
			StartingCashUSD:   1_000_000,
			StartingEducation: 72,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		enabled := true
		ms := modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff)
		v0112CheckPreviewParityAndApply(t, eng, sim.CmdToggleAutopilot, sim.ToggleAutopilotPayload{
			Enabled:    &enabled,
			Preset:     modern.AutopilotPresetPersonality,
			Milestones: &ms,
		})
		for i := 0; i < 24; i++ {
			if _, err := eng.Advance(1); err != nil {
				t.Fatalf("Advance %d: %v", i, err)
			}
			for len(eng.State.PendingInterrupts) > 0 {
				intr := eng.State.PendingInterrupts[0]
				if len(intr.Choices) == 0 {
					break
				}
				rawCh, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
					InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID,
				})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawCh})
			}
		}
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("VerifyConservation autopilot: %v", err)
		}
		snap, _ := eng.EncodeSnapshot()
		return snap, eng.QueryDesk("en", 0).Hobbies
	}

	s1, h1 := runAuto()
	s2, h2 := runAuto()
	if !bytes.Equal(s1, s2) {
		t.Fatal("expected deterministic Autopilot hobby progression across identical seeds")
	}
	if len(h1.Active)+len(h1.Archived) == 0 || len(h2.Active)+len(h2.Archived) == 0 {
		t.Fatalf("expected youth Autopilot to engage a hobby within 24m, got %+v", h1)
	}

	// Verify overloaded adult under Autopilot sheds active hobby cleanly while preserving earned skill & awards.
	engAdult, err := sim.NewPlayableModernEngine(11300, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       25,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   1_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult: %v", err)
	}
	wsAdult := engAdult.State
	actorAdult := wsAdult.Entities.Get(wsAdult.ActiveActorID)
	_ = kernel.SetComponent(actorAdult, engAdult.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{
				Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports,
				Tier: modern.HobbyTierElite, PeakTier: modern.HobbyTierElite,
				Skill: 77, Active: true, BandwidthCost: 18, AwardsCount: 2,
			},
		},
	})
	pcAdult, _, _ := kernel.GetComponent[modern.PersonComponent](actorAdult, engAdult.Components, modern.CompPerson)
	pcAdult.ChronicBurnout = true
	pcAdult.BandwidthUsed = pcAdult.BandwidthCap + 10
	_ = kernel.SetComponent(actorAdult, engAdult.Components, modern.CompPerson, pcAdult)
	enabledAdult := true
	msOff := modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff)
	v0112CheckPreviewParityAndApply(t, engAdult, sim.CmdToggleAutopilot, sim.ToggleAutopilotPayload{
		Enabled:    &enabledAdult,
		Preset:     modern.AutopilotPresetPersonality,
		Milestones: &msOff,
	})
	if _, err := engAdult.Advance(1); err != nil {
		t.Fatalf("Advance adult shed: %v", err)
	}
	hobShed := engAdult.QueryDesk("en", 0).Hobbies
	if len(hobShed.Active) != 0 || len(hobShed.Archived) != 1 || hobShed.Archived[0].Skill < 77 || hobShed.Archived[0].AwardsCount != 2 {
		t.Fatalf("expected overloaded adult Autopilot to pause active hobby while preserving skill/awards, got %+v", hobShed)
	}
}
